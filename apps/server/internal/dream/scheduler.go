package dream

import (
	"context"
	"log/slog"
	"time"
)

// Scheduler triggers periodic grouped Dynamic Dreaming cycles.
type Scheduler struct {
	svc      *Service
	userID   string
	interval time.Duration
	logger   *slog.Logger
}

func NewScheduler(svc *Service, userID string, interval time.Duration, logger *slog.Logger) *Scheduler {
	if interval <= 0 {
		interval = 30 * time.Minute
	}
	return &Scheduler{
		svc:      svc,
		userID:   userID,
		interval: interval,
		logger:   logger,
	}
}

func (sc *Scheduler) Run(ctx context.Context) {
	ticker := time.NewTicker(sc.interval)
	defer ticker.Stop()

	sc.logger.Info("dream_scheduler_started", "interval", sc.interval.String())
	for {
		select {
		case <-ctx.Done():
			sc.logger.Info("dream_scheduler_stopped")
			return
		case <-ticker.C:
			cycleCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
			_, _, err := sc.svc.RunCycle(cycleCtx, sc.userID, false)
			cancel()
			if err != nil {
				sc.logger.Error("scheduled_dream_cycle_failed", "err", err)
			}
		}
	}
}
