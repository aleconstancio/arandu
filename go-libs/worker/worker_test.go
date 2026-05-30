package worker

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

type mockHandler struct {
	responded bool
	deferred  bool
	err       error
}

func (h *mockHandler) Handle(_ context.Context, _ Event) (*EventResult, error) {
	return &EventResult{Responded: h.responded, Deferred: h.deferred}, h.err
}

type mockRouter struct {
	routeKey string
	handler  EventHandler
}

func (r *mockRouter) Classify(_ context.Context, _ Event) string {
	return r.routeKey
}

func (r *mockRouter) Route(routeKey string) (EventHandler, bool) {
	if routeKey == r.routeKey {
		return r.handler, true
	}
	return nil, false
}

func TestWorkerEventRouting(t *testing.T) {
	events := make(chan Event, 1)
	handler := &mockHandler{responded: true}
	router := &mockRouter{routeKey: "message", handler: handler}

	w := NewWorker(events, router)
	w.Register("message", handler)

	ctx, cancel := context.WithCancel(context.Background())
	go w.Run(ctx)

	events <- Event{Type: "message", ChannelID: "ch1", IsReactive: true}
	time.Sleep(50 * time.Millisecond)
	cancel()

	if !handler.responded {
		t.Error("expected handler to be called")
	}
}

func TestWorkerNoHandler(t *testing.T) {
	events := make(chan Event, 1)
	router := &mockRouter{routeKey: "unknown", handler: nil}

	w := NewWorker(events, router)

	ctx, cancel := context.WithCancel(context.Background())
	go w.Run(ctx)

	events <- Event{Type: "message", ChannelID: "ch1"}
	time.Sleep(50 * time.Millisecond)
	cancel()
}

func TestWorkerHandlerErrorDeferred(t *testing.T) {
	events := make(chan Event, 1)
	handler := &mockHandler{deferred: true, err: errors.New("processing failed")}
	router := &mockRouter{routeKey: "message", handler: handler}

	var retried atomic.Bool
	bp := NewBacklogProcessor(func(_ context.Context, _ Event) error {
		retried.Store(true)
		return nil
	}, 10*time.Millisecond)

	w := NewWorker(events, router,
		WithBacklogProcessor(bp),
	)
	w.Register("message", handler)

	ctx, cancel := context.WithCancel(context.Background())
	go w.Run(ctx)
	go bp.Run(ctx)

	events <- Event{Type: "message", ChannelID: "ch1"}
	time.Sleep(100 * time.Millisecond)
	cancel()

	if !retried.Load() {
		t.Error("expected backlog processor to retry the event")
	}
}

func TestWorkerTimeout(t *testing.T) {
	events := make(chan Event, 1)
	handler := &mockHandler{err: errors.New("timeout")}
	router := &mockRouter{routeKey: "message", handler: handler}

	w := NewWorker(events, router,
		WithTimeout(50*time.Millisecond),
	)
	w.Register("message", handler)

	ctx, cancel := context.WithCancel(context.Background())
	go w.Run(ctx)

	events <- Event{Type: "message", ChannelID: "ch1"}
	time.Sleep(100 * time.Millisecond)
	cancel()
}

func TestNewWorkerWithTimeout(t *testing.T) {
	w := NewWorker(make(chan Event, 1), &mockRouter{},
		WithTimeout(30*time.Second),
	)
	if w.timeout != 30*time.Second {
		t.Errorf("expected 30s timeout, got %v", w.timeout)
	}
}
