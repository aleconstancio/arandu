// Package worker provides a production-grade event-driven worker pattern
// for agent orchestration. It is the production alternative to the linear
// agent.Agent pipeline — supporting event classification, routing, timeouts,
// backlog retry, and metrics.
package worker

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

// Event is something that happened in the system.
type Event struct {
	Type       string         `json:"type"`
	ChannelID  string         `json:"channel_id"`
	Payload    any            `json:"payload"`
	Metadata   map[string]any `json:"metadata,omitempty"`
	IsReactive bool           `json:"is_reactive"`
	RetryCount int            `json:"-"`
}

// EventHandler processes an event and returns a result.
type EventHandler interface {
	Handle(ctx context.Context, event Event) (*EventResult, error)
}

// EventResult is the outcome of event processing.
type EventResult struct {
	Responded bool
	Deferred  bool
	Error     error
	Metrics   map[string]any
}

// Router classifies events and routes to the correct handler.
type Router interface {
	Classify(ctx context.Context, event Event) string
	Route(routeKey string) (EventHandler, bool)
}

// Worker processes events from a channel using a router and registered handlers.
type Worker struct {
	events   chan Event
	router   Router
	handlers map[string]EventHandler
	mu       sync.RWMutex
	backlog  *BacklogProcessor
	logger   *slog.Logger
	timeout  time.Duration
	metrics  MetricsCollector
}

// WorkerOption configures a Worker.
type WorkerOption func(*Worker)

// WithTimeout sets the per-event processing timeout.
func WithTimeout(d time.Duration) WorkerOption {
	return func(w *Worker) { w.timeout = d }
}

// WithBacklogProcessor attaches a backlog processor for retry.
func WithBacklogProcessor(bp *BacklogProcessor) WorkerOption {
	return func(w *Worker) { w.backlog = bp }
}

// WithMetrics attaches a metrics collector.
func WithMetrics(mc MetricsCollector) WorkerOption {
	return func(w *Worker) { w.metrics = mc }
}

// WithLogger sets the logger.
func WithLogger(l *slog.Logger) WorkerOption {
	return func(w *Worker) { w.logger = l }
}

// NewWorker creates a worker that processes events from the given channel.
func NewWorker(events chan Event, router Router, opts ...WorkerOption) *Worker {
	w := &Worker{
		events:   events,
		router:   router,
		handlers: make(map[string]EventHandler),
		timeout:  90 * time.Second,
		logger:   slog.Default(),
	}
	for _, opt := range opts {
		opt(w)
	}
	return w
}

// Register adds a handler for the given route key.
func (w *Worker) Register(routeKey string, handler EventHandler) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.handlers[routeKey] = handler
}

// Run starts the worker loop, blocking until the context is cancelled.
func (w *Worker) Run(ctx context.Context) {
	if w.logger == nil {
		w.logger = slog.Default()
	}
	w.logger.Info("worker started")
	for {
		select {
		case <-ctx.Done():
			w.logger.Info("worker stopped")
			return
		case ev, ok := <-w.events:
			if !ok {
				w.logger.Info("worker stopped")
				return
			}
			w.processEvent(ctx, ev)
		}
	}
}

// ProcessEvent classifies and handles a single event, returning the result.
func (w *Worker) ProcessEvent(ctx context.Context, event Event) (*EventResult, error) {
	return w.processEventResult(ctx, event)
}

func (w *Worker) processEvent(ctx context.Context, event Event) {
	w.processEventResult(ctx, event)
}

func (w *Worker) processEventResult(ctx context.Context, event Event) (*EventResult, error) {
	ctx, cancel := context.WithTimeout(ctx, w.timeout)
	defer cancel()

	start := time.Now()
	routeKey := w.router.Classify(ctx, event)
	w.logger.Debug("event classified", "type", event.Type, "route", routeKey)

	w.mu.RLock()
	handler, ok := w.handlers[routeKey]
	w.mu.RUnlock()
	if !ok {
		w.logger.Warn("no handler for route", "key", routeKey)
		return nil, nil
	}

	result, err := handler.Handle(ctx, event)
	duration := time.Since(start)

	if err != nil {
		w.logger.Error("event handling failed",
			"error", err,
			"route", routeKey,
			"duration_ms", duration.Milliseconds(),
		)
	}

	if w.backlog != nil && (err != nil || (result != nil && result.Deferred)) {
		w.backlog.Enqueue(event)
	}

	if w.metrics != nil {
		w.metrics.RecordEvent(routeKey, duration, err)
	}

	return result, err
}
