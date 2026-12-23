package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds typed runtime configuration loaded from environment variables.
type Config struct {
	Port           string
	Env            string
	AllowedOrigins []string
	APIKey         string
	DefaultUserID  string
	DatabaseURL    string

	// S3-compatible object storage (Cloudflare R2 now, Oracle OCI Object Storage later).
	S3Endpoint    string
	S3Region      string
	S3Bucket      string
	S3AccessKeyID string
	S3SecretKey   string
	S3ForcePath   bool

	// Hindsight memory bank server.
	HindsightURL    string
	HindsightBankID string
	HindsightToken  string

	// Headless AI & Chat providers (OpenAI-compatible).
	LLMBaseURL     string
	LLMAPIKey      string
	ChatModel      string
	DreamModel     string
	VisionModel    string
	FallbackModels []string
	GroqAPIKey     string
	WhisperModel   string

	// Worker intervals & batch sizes.
	IngestPollInterval time.Duration
	IngestConcurrency  int
	DreamInterval      time.Duration
	ChatQuietPeriod    time.Duration // how long a chat rests before Qel learns from it
	DreamBatchSize     int

	// Nightly database dumps into object storage.
	BackupInterval    time.Duration
	HindsightDatabase string
}

func Load() (Config, error) {
	cfg := Config{
		Port:           envOr("PORT", "8080"),
		Env:            envOr("QEL_ENV", "development"),
		AllowedOrigins: splitCSV(envOr("CORS_ALLOWED_ORIGINS", "*")),
		APIKey:         strings.TrimSpace(os.Getenv("QEL_API_KEY")),
		DefaultUserID:  envOr("QEL_DEFAULT_USER_ID", "owner"),
		DatabaseURL:    strings.TrimSpace(os.Getenv("DATABASE_URL")),

		S3Endpoint:    strings.TrimSpace(os.Getenv("S3_ENDPOINT")),
		S3Region:      envOr("S3_REGION", "auto"),
		S3Bucket:      envOr("S3_BUCKET", "qel-vault"),
		S3AccessKeyID: strings.TrimSpace(os.Getenv("S3_ACCESS_KEY_ID")),
		S3SecretKey:   strings.TrimSpace(os.Getenv("S3_SECRET_ACCESS_KEY")),
		S3ForcePath:   envBool("S3_FORCE_PATH_STYLE", true),

		HindsightURL:    strings.TrimRight(envOr("HINDSIGHT_URL", "http://localhost:8888"), "/"),
		HindsightBankID: envOr("HINDSIGHT_BANK_ID", "qel"),
		HindsightToken:  strings.TrimSpace(os.Getenv("HINDSIGHT_TOKEN")),

		LLMBaseURL:     strings.TrimRight(envOr("LLM_BASE_URL", "https://api.openai.com/v1"), "/"),
		LLMAPIKey:      strings.TrimSpace(os.Getenv("LLM_API_KEY")),
		ChatModel:      envOr("LLM_CHAT_MODEL", "gpt-4o-mini"),
		DreamModel:     envOr("LLM_DREAM_MODEL", "gpt-4o-mini"),
		FallbackModels: splitList(os.Getenv("LLM_FALLBACK_MODELS")),
		VisionModel:    strings.TrimSpace(os.Getenv("GROQ_VISION_MODEL")),
		GroqAPIKey:     strings.TrimSpace(os.Getenv("GROQ_API_KEY")),
		WhisperModel:   envOr("WHISPER_MODEL", "whisper-large-v3-turbo"),

		IngestPollInterval: envDuration("INGEST_POLL_INTERVAL", 5*time.Second),
		IngestConcurrency:  envInt("INGEST_CONCURRENCY", 3),
		DreamInterval:      envDuration("DREAM_INTERVAL", 30*time.Minute),
		ChatQuietPeriod:    envDuration("CHAT_QUIET_PERIOD", 20*time.Minute),
		DreamBatchSize:     envInt("DREAM_BATCH_SIZE", 20),

		BackupInterval:    envDuration("BACKUP_INTERVAL", 24*time.Hour),
		HindsightDatabase: envOr("HINDSIGHT_DATABASE", "hindsight"),
	}

	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}
	// Fail closed: an empty key would leave the whole vault readable by anyone.
	if cfg.Env == "production" && cfg.APIKey == "" {
		return Config{}, fmt.Errorf("QEL_API_KEY is required when QEL_ENV=production")
	}
	return cfg, nil
}

func (c Config) S3Configured() bool {
	return c.S3Endpoint != "" && c.S3AccessKeyID != "" && c.S3SecretKey != "" && c.S3Bucket != ""
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return fallback
	}
	return n
}

func envBool(key string, fallback bool) bool {
	v := strings.TrimSpace(strings.ToLower(os.Getenv(key)))
	if v == "" {
		return fallback
	}
	return v == "1" || v == "true" || v == "yes"
}

func envDuration(key string, fallback time.Duration) time.Duration {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil || d <= 0 {
		return fallback
	}
	return d
}

func splitList(v string) []string {
	var out []string
	for _, p := range strings.Split(v, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func splitCSV(v string) []string {
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	if len(out) == 0 {
		return []string{"*"}
	}
	return out
}
