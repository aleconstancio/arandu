package worker

import (
	"context"
	"log/slog"
	"time"
)

// BacklogProcessor retries failed events on a schedule.
type BacklogProcessor struct {
	pending    chan Event
	worker     func(ctx context.Context, event Event) error
	interval   time.Duration
	maxRetries int
	logger     *slog.Logger
}

// BacklogOption configures a BacklogProcessor.
type BacklogOption func(*BacklogProcessor)

// WithMaxRetries sets the maximum number of retry attempts before an event is dropped.
func WithMaxRetries(n int) BacklogOption {
	return func(bp *BacklogProcessor) {
		if n > 0 {
			bp.maxRetries = n
		}
	}
}

// NewBacklogProcessor creates a backlog processor that retries events
// using the given worker function at the specified interval.
// The worker should return nil on success or an error to retry.
// Events are dropped after maxRetries failed attempts (default 5).
func NewBacklogProcessor(worker func(ctx context.Context, event Event) error, interval time.Duration, opts ...BacklogOption) *BacklogProcessor {
	bp := &BacklogProcessor{
		pending:    make(chan Event, 100),
		worker:     worker,
		interval:   interval,
		maxRetries: 5,
		logger:     slog.Default().With("component", "backlog"),
	}
	for _, opt := range opts {
		opt(bp)
	}
	return bp
}

// Enqueue adds an event to the backlog for later retry.
// Drops the event if the backlog is full.
func (bp *BacklogProcessor) Enqueue(event Event) {
	select {
	case bp.pending <- event:
		bp.logger.Debug("event enqueued for retry", "type", event.Type)
	default:
		bp.logger.Warn("backlog full, dropping event", "type", event.Type)
	}
}

// Run starts the backlog processor loop, blocking until the context is cancelled.
func (bp *BacklogProcessor) Run(ctx context.Context) {
	ticker := time.NewTicker(bp.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			bp.processPending(ctx)
		}
	}
}

func (bp *BacklogProcessor) processPending(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case event := <-bp.pending:
			if event.RetryCount >= bp.maxRetries {
				bp.logger.Warn("event exceeded max retries, dropping",
					"type", event.Type,
					"retries", event.RetryCount,
				)
				continue
			}
			if err := bp.worker(ctx, event); err != nil {
				bp.logger.Error("backlog retry failed",
					"error", err,
					"type", event.Type,
					"retry", event.RetryCount+1,
				)
				event.RetryCount++
				bp.Enqueue(event)
				continue
			}
			bp.logger.Debug("backlog retry succeeded", "type", event.Type)
		default:
			return
		}
	}
}
