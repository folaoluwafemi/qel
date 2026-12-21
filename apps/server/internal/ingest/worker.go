package ingest

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/folabuilds/qel/server/internal/vault"
)

// Worker continuously polls pending Vault objects and runs headless multi-modal extraction.
type Worker struct {
	repo         vault.Repository
	extractor    *Extractor
	logger       *slog.Logger
	pollInterval time.Duration
	concurrency  int
	wakeCh       chan struct{}
}

func NewWorker(repo vault.Repository, extractor *Extractor, logger *slog.Logger, pollInterval time.Duration, concurrency int) *Worker {
	if pollInterval <= 0 {
		pollInterval = 5 * time.Second
	}
	if concurrency <= 0 {
		concurrency = 2
	}
	return &Worker{
		repo:         repo,
		extractor:    extractor,
		logger:       logger,
		pollInterval: pollInterval,
		concurrency:  concurrency,
		wakeCh:       make(chan struct{}, 1),
	}
}

func (w *Worker) Notify() {
	select {
	case w.wakeCh <- struct{}{}:
	default:
	}
}

func (w *Worker) Run(ctx context.Context) {
	ticker := time.NewTicker(w.pollInterval)
	defer ticker.Stop()

	w.logger.Info("ingest_worker_started", "poll_interval", w.pollInterval.String(), "concurrency", w.concurrency)
	for {
		w.processOnce(ctx)
		select {
		case <-ctx.Done():
			w.logger.Info("ingest_worker_stopped")
			return
		case <-w.wakeCh:
		case <-ticker.C:
		}
	}
}

func (w *Worker) processOnce(ctx context.Context) {
	jobs, err := w.repo.ClaimPendingForIngest(ctx, w.concurrency*2)
	if err != nil {
		if ctx.Err() == nil {
			w.logger.Error("ingest_claim_failed", "err", err)
		}
		return
	}
	if len(jobs) == 0 {
		return
	}

	sem := make(chan struct{}, w.concurrency)
	var wg sync.WaitGroup
	for _, obj := range jobs {
		wg.Add(1)
		sem <- struct{}{}
		go func(item vault.Object) {
			defer wg.Done()
			defer func() { <-sem }()

			jobCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
			defer cancel()

			res, err := w.extractor.Extract(jobCtx, item)
			if err != nil {
				w.logger.Warn("ingest_extract_failed", "object_id", item.ID, "modality", item.Modality, "err", err)
				_ = w.repo.MarkFailed(ctx, item.ID, err.Error())
				return
			}
			if err := w.repo.MarkProcessed(ctx, item.ID, res.Title, res.ExtractedText, res.MetadataPatch); err != nil {
				w.logger.Error("ingest_mark_processed_failed", "object_id", item.ID, "err", err)
				return
			}
			w.logger.Info("ingest_object_processed", "object_id", item.ID, "modality", item.Modality)
		}(obj)
	}
	wg.Wait()
}
