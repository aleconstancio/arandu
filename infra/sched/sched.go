// Package sched provides a simple polling scheduler for background tasks.
package sched

import (
	"context"
	"log/slog"
	"time"
)

// Scheduler runs a function on a fixed interval.
type Scheduler struct {
	interval time.Duration
	fn       func(ctx context.Context)
	logger   *slog.Logger
	ticker   *time.Ticker
}

// New creates a scheduler that runs fn every interval.
func New(interval time.Duration, fn func(ctx context.Context)) *Scheduler {
	return &Scheduler{
		interval: interval,
		fn:       fn,
		logger:   slog.Default().With("component", "scheduler"),
	}
}

// Run starts the scheduler loop, blocking until ctx is cancelled.
func (s *Scheduler) Run(ctx context.Context) {
	s.ticker = time.NewTicker(s.interval)
	defer s.ticker.Stop()

	s.logger.Info("scheduler started", "interval", s.interval)

	for {
		select {
		case <-ctx.Done():
			s.logger.Info("scheduler stopped")
			return
		case <-s.ticker.C:
			s.fn(ctx)
		}
	}
}

// Stop stops the ticker. Safe to call multiple times.
func (s *Scheduler) Stop() {
	if s.ticker != nil {
		s.ticker.Stop()
	}
}
