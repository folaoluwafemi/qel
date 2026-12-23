package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/folabuilds/qel/server/internal/chat"
	"github.com/folabuilds/qel/server/internal/dream"
	"github.com/folabuilds/qel/server/internal/ingest"
	"github.com/folabuilds/qel/server/internal/memory"
	"github.com/folabuilds/qel/server/internal/platform/backup"
	"github.com/folabuilds/qel/server/internal/platform/config"
	"github.com/folabuilds/qel/server/internal/platform/db"
	"github.com/folabuilds/qel/server/internal/platform/httpx"
	"github.com/folabuilds/qel/server/internal/platform/llm"
	"github.com/folabuilds/qel/server/internal/platform/storage"
	"github.com/folabuilds/qel/server/internal/vault"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("config_load_failed", "err", err)
		os.Exit(1)
	}

	rootCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// 1. PostgreSQL + Embedded Migrations
	pool, err := db.Connect(rootCtx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("postgres_connect_failed", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := db.Migrate(rootCtx, pool); err != nil {
		logger.Error("postgres_migrate_failed", "err", err)
		os.Exit(1)
	}
	logger.Info("postgres_ready")

	// 2. S3-Compatible Object Store (Cloudflare R2 now, Oracle OCI later)
	objectStore, err := storage.NewS3Store(rootCtx, storage.S3Config{
		Endpoint:    cfg.S3Endpoint,
		Region:      cfg.S3Region,
		Bucket:      cfg.S3Bucket,
		AccessKeyID: cfg.S3AccessKeyID,
		SecretKey:   cfg.S3SecretKey,
		ForcePath:   cfg.S3ForcePath,
	})
	if err != nil {
		logger.Error("s3_init_failed", "err", err)
		os.Exit(1)
	}

	// 3. Hindsight Memory Bank + Headless LLM Client
	bank := memory.NewHindsightClient(cfg.HindsightURL, cfg.HindsightBankID, cfg.HindsightToken)
	aiClient := llm.NewHTTPClient(llm.Options{
		BaseURL:        cfg.LLMBaseURL,
		APIKey:         cfg.LLMAPIKey,
		ChatModel:      cfg.ChatModel,
		DreamModel:     cfg.DreamModel,
		VisionModel:    cfg.VisionModel,
		FallbackModels: cfg.FallbackModels,
		GroqAPIKey:     cfg.GroqAPIKey,
		WhisperModel:   cfg.WhisperModel,
	})

	// 4. Feature Modules (Vault, Ingest, Dream, Chat)
	vaultRepo := vault.NewPostgresRepo(pool)
	vaultSvc := vault.NewService(vaultRepo, objectStore, bank)
	vaultHandler := vault.NewHandler(vaultSvc, cfg.DefaultUserID)

	extractor := ingest.NewExtractor(objectStore, aiClient)
	ingestWorker := ingest.NewWorker(vaultRepo, extractor, logger, cfg.IngestPollInterval, cfg.IngestConcurrency)
	ingestHandler := ingest.NewHandler(vaultSvc, ingestWorker, cfg.DefaultUserID)

	chatRepo := chat.NewPostgresRepo(pool)
	dreamRepo := dream.NewPostgresRepo(pool)
	dreamSvc := dream.NewService(dreamRepo, vaultRepo, bank, chatRepo, aiClient, cfg.DreamBatchSize, logger)
	dreamScheduler := dream.NewScheduler(dreamSvc, cfg.DefaultUserID, cfg.DreamInterval, cfg.ChatQuietPeriod, logger)
	dreamHandler := dream.NewHandler(dreamSvc, cfg.DefaultUserID)

	chatSvc := chat.NewService(chatRepo, vaultRepo, bank, aiClient, logger)
	chatHandler := chat.NewHandler(chatSvc, cfg.DefaultUserID)

	// 5. HTTP Routes
	mux := http.NewServeMux()
	health := &healthChecker{
		logger: logger,
		probes: map[string]func(context.Context) error{
			"hindsight_online":  bank.Health,
			"models_available":  aiClient.CheckModels,
			"readers_available": aiClient.CheckReaders,
			"storage_ok":        objectStore.Check,
		},
	}
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		body := map[string]any{
			"status":    "healthy",
			"service":   "qel-server",
			"timestamp": time.Now().UTC().Format(time.RFC3339),
		}
		for name, ok := range health.check(r.Context()) {
			body[name] = ok
			if !ok {
				body["status"] = "degraded"
			}
		}
		httpx.WriteJSON(w, http.StatusOK, body)
	})

	// Single-call Dashboard endpoint powering the Serendpt-inspired home view.
	mux.HandleFunc("GET /api/v1/dashboard", func(w http.ResponseWriter, r *http.Request) {
		userID := httpx.UserID(r.Context(), cfg.DefaultUserID)
		convs, _ := chatSvc.ListConversations(r.Context(), userID, 5)
		objs, _ := vaultSvc.List(r.Context(), vault.ListFilter{UserID: userID, Limit: 12})
		briefs, _ := dreamSvc.ListBriefs(r.Context(), userID, 5)
		if convs == nil {
			convs = []chat.Conversation{}
		}
		if objs == nil {
			objs = []vault.Object{}
		}
		if briefs == nil {
			briefs = []dream.Brief{}
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{
			"conversations": convs,
			"objects":       objs,
			"briefs":        briefs,
		})
	})

	// Direct Hindsight recall/reflect pass-through for power tools and debugging.
	mux.HandleFunc("POST /api/v1/memory/recall", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Query     string `json:"query"`
			MaxTokens int    `json:"max_tokens"`
		}
		if err := httpx.DecodeJSON(r, &req, 1<<20); err != nil {
			httpx.WriteError(w, http.StatusBadRequest, "invalid json: "+err.Error())
			return
		}
		items, err := bank.Recall(r.Context(), req.Query, req.MaxTokens)
		if err != nil {
			httpx.WriteError(w, http.StatusBadGateway, err.Error())
			return
		}
		if items == nil {
			items = []memory.RecalledMemory{}
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"memories": items})
	})

	vaultHandler.RegisterRoutes(mux)
	ingestHandler.RegisterRoutes(mux)
	dreamHandler.RegisterRoutes(mux)
	chatHandler.RegisterRoutes(mux)

	// 6. Start Background Workers
	go ingestWorker.Run(rootCtx)
	go dreamScheduler.Run(rootCtx)
	go backup.NewRunner(objectStore, cfg.DatabaseURL, []string{cfg.HindsightDatabase}, cfg.APIKey, cfg.BackupInterval, logger).Run(rootCtx)

	// 7. Start HTTP Server with Graceful Shutdown
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           httpx.Chain(mux, logger, cfg.AllowedOrigins, cfg.APIKey, cfg.DefaultUserID),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		logger.Info("qel_server_listening",
			"port", cfg.Port,
			"hindsight_url", cfg.HindsightURL,
			"s3_configured", objectStore.Enabled(),
		)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("http_server_failed", "err", err)
			stop()
		}
	}()

	<-rootCtx.Done()
	logger.Info("qel_server_shutting_down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}

// healthChecker exercises each dependency for real: "configured" is not the same as "works".
// Results are cached so the public endpoint can't be used to hammer upstreams.
type healthChecker struct {
	probes map[string]func(context.Context) error
	logger *slog.Logger

	mu        sync.Mutex
	checkedAt time.Time
	results   map[string]bool
}

func (h *healthChecker) check(ctx context.Context) map[string]bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	ttl := time.Minute
	for _, ok := range h.results {
		if !ok {
			ttl = 10 * time.Second // notice recovery quickly, e.g. while Hindsight boots
		}
	}
	if time.Since(h.checkedAt) < ttl {
		return h.results
	}
	// Detached: one impatient client must not cache a false failure for everyone.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 8*time.Second)
	defer cancel()

	var wg sync.WaitGroup
	var resMu sync.Mutex
	results := make(map[string]bool, len(h.probes))
	for name, probe := range h.probes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := probe(ctx)
			if err != nil {
				h.logger.Warn("health_probe_failed", "probe", name, "err", err)
			}
			resMu.Lock()
			results[name] = err == nil
			resMu.Unlock()
		}()
	}
	wg.Wait()
	h.results, h.checkedAt = results, time.Now()
	return results
}
