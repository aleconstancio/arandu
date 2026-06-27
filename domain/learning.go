package domain

import (
	"context"
	"log/slog"
	"time"
)

// LearningExecutor processes learning results in the background.
// Implementations should be non-blocking and idempotent.
// The context passed to Execute is detached from the request —
// learning should never be cancelled when the client disconnects.
type LearningExecutor interface {
	Execute(ctx context.Context, result LearningResult)
}

// LearningMetrics records learning pipeline telemetry.
type LearningMetrics interface {
	RecordEviction(evicted int, duration time.Duration)
	RecordConsolidation(consolidated int, duration time.Duration)
	RecordStanceExtraction(count int)
	RecordPersonaUpdate(count int)
}

const defaultLearningTimeout = 30 * time.Second

// LearningDispatcher manages background learning after pipeline completion.
// It delegates to a LearningExecutor — learning is best-effort and never
// blocks the response pipeline.
type LearningDispatcher struct {
	executor LearningExecutor
	logger   *slog.Logger
	timeout  time.Duration
}

// NewLearningDispatcher creates a dispatcher that sends learning results
// to the provided executor in a background goroutine.
func NewLearningDispatcher(executor LearningExecutor, logger *slog.Logger) *LearningDispatcher {
	if logger == nil {
		logger = slog.Default()
	}
	return &LearningDispatcher{
		executor: executor,
		logger:   logger,
		timeout:  defaultLearningTimeout,
	}
}

// WithLearningTimeout sets the timeout for learning execution goroutines.
func (d *LearningDispatcher) WithLearningTimeout(t time.Duration) *LearningDispatcher {
	d.timeout = t
	return d
}

// Dispatch launches learning in a background goroutine.
// The returned channel closes when execution finishes (useful for testing).
// Callers should NOT block on this channel in production.
func (d *LearningDispatcher) Dispatch(ctx context.Context, result LearningResult) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		defer close(done)
		if d.executor == nil {
			d.logger.Warn("learning executor is nil, skipping learning dispatch")
			return
		}
		// Derive a detached context with timeout — learning should not be
		// cancelled when the request context is done, but should not leak
		// if the executor hangs. The timeout handles cleanup.
		bgCtx, cancel := context.WithTimeout(context.Background(), d.timeout)
		defer cancel()
		d.executor.Execute(bgCtx, result)
	}()
	return done
}
