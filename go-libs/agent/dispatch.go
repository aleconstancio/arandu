package agent

import (
	"context"
	"log/slog"
)

// LearningDispatcher manages background learning after pipeline completion.
// It delegates to a LearningExecutor — learning is best-effort and never
// blocks the response pipeline.
type LearningDispatcher struct {
	executor LearningExecutor
	logger   *slog.Logger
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
			return
		}
		// Derive a detached context — learning should not be cancelled
		// when the request context is done (e.g., client disconnects).
		bgCtx := context.Background()
		d.executor.Execute(bgCtx, result)
	}()
	return done
}
