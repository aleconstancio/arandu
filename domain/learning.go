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

// WorkerPool submits work to background goroutines.
type WorkerPool interface {
	Submit(fn func(ctx context.Context) error) bool
}

const defaultLearningTimeout = 30 * time.Second

// LearningDispatcher manages background learning after pipeline completion.
// It delegates to a LearningExecutor — learning is best-effort and never
// blocks the response pipeline.
type LearningDispatcher struct {
	executor LearningExecutor
	pool     WorkerPool
	logger   *slog.Logger
	timeout  time.Duration
}

// NewLearningDispatcher creates a dispatcher that sends learning results
// to the provided executor in a background goroutine.
func NewLearningDispatcher(executor LearningExecutor, pool WorkerPool, logger *slog.Logger) *LearningDispatcher {
	if logger == nil {
		logger = slog.Default()
	}
	return &LearningDispatcher{
		executor: executor,
		pool:     pool,
		logger:   logger,
		timeout:  defaultLearningTimeout,
	}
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
		taskDone := make(chan struct{})
		ok := d.pool.Submit(func(ctx context.Context) error {
			defer close(taskDone)
			d.executor.Execute(ctx, result)
			return nil
		})
		if !ok {
			d.logger.Warn("learning dispatcher failed to submit task to worker pool")
			return
		}
		<-taskDone
	}()
	return done
}
