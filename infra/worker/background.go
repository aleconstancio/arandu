package worker

import (
	"context"
	"log/slog"
	"time"
)

// BackgroundWorker runs a handler on a fixed schedule.
// Useful for background tasks like memory compilation, compaction, and maintenance.
type BackgroundWorker struct {
	name    string
	ticker  *time.Ticker
	handler func(ctx context.Context)
	logger  *slog.Logger
}

// NewBackgroundWorker creates a worker that runs the given handler at the specified interval.
func NewBackgroundWorker(name string, interval time.Duration, handler func(ctx context.Context)) *BackgroundWorker {
	return &BackgroundWorker{
		name:    name,
		ticker:  time.NewTicker(interval),
		handler: handler,
		logger:  slog.Default().With("worker", name),
	}
}

// Run starts the background worker loop, blocking until the context is cancelled.
func (bw *BackgroundWorker) Run(ctx context.Context) {
	bw.logger.Info("background worker started", "name", bw.name)
	for {
		select {
		case <-ctx.Done():
			bw.ticker.Stop()
			bw.logger.Info("background worker stopped")
			return
		case <-bw.ticker.C:
			bw.logger.Debug("background worker tick")
			bw.handler(ctx)
		}
	}
}

// Stop stops the ticker. Safe to call multiple times.
func (bw *BackgroundWorker) Stop() {
	bw.ticker.Stop()
}
