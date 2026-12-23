package dream

import (
	"context"
	"errors"
	"log/slog"
	"time"
)

const (
	maxBatchesPerTick = 3
	batchPause        = 70 * time.Second
)

// Scheduler triggers periodic grouped Dynamic Dreaming cycles.
type Scheduler struct {
	svc      *Service
	userID   string
	interval time.Duration
	quiet    time.Duration
	logger   *slog.Logger
}

func NewScheduler(svc *Service, userID string, interval, chatQuiet time.Duration, logger *slog.Logger) *Scheduler {
	if interval <= 0 {
		interval = 30 * time.Minute
	}
	return &Scheduler{
		svc:      svc,
		userID:   userID,
		interval: interval,
		quiet:    chatQuiet,
		logger:   logger,
	}
}

func (sc *Scheduler) Run(ctx context.Context) {
	ticker := time.NewTicker(sc.interval)
	defer ticker.Stop()
	// Finding nothing to do is one cheap query, so finished chats are picked up promptly.
	chatTicker := time.NewTicker(max(sc.quiet/4, time.Second))
	defer chatTicker.Stop()

	sc.logger.Info("dream_scheduler_started", "interval", sc.interval.String())
	for {
		select {
		case <-ctx.Done():
			sc.logger.Info("dream_scheduler_stopped")
			return
		case <-chatTicker.C:
			chatCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
			if err := sc.svc.RememberChats(chatCtx, sc.userID, sc.quiet); err != nil && !errors.Is(err, ErrBusy) {
				sc.logger.Error("chat_memory_failed", "err", err)
			}
			cancel()
		case <-ticker.C:
			sc.tick(ctx)
		}
	}
}

// tick drains a few batches, pausing between them so per-minute token limits can recover.
func (sc *Scheduler) tick(ctx context.Context) {
	for i := 0; i < maxBatchesPerTick; i++ {
		if i > 0 {
			select {
			case <-ctx.Done():
				return
			case <-time.After(batchPause):
			}
		}
		cycleCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
		run, _, err := sc.svc.RunCycle(cycleCtx, sc.userID, false)
		cancel()
		if errors.Is(err, ErrBusy) {
			return
		}
		if err != nil {
			sc.logger.Error("scheduled_dream_cycle_failed", "err", err)
			return
		}
		if run.Status == "noop" {
			break
		}
	}
	briefCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	if err := sc.svc.MaybeDailyBrief(briefCtx, sc.userID); err != nil && !errors.Is(err, ErrBusy) {
		sc.logger.Error("daily_brief_failed", "err", err)
	}
}
