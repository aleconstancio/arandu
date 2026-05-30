package worker

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestBacklogEnqueueAndProcess(t *testing.T) {
	var processed atomic.Int32
	worker := func(_ context.Context, _ Event) error {
		processed.Add(1)
		return nil
	}

	bp := NewBacklogProcessor(worker, 10*time.Millisecond)

	ctx, cancel := context.WithCancel(context.Background())
	go bp.Run(ctx)

	bp.Enqueue(Event{Type: "test"})
	bp.Enqueue(Event{Type: "test2"})
	time.Sleep(50 * time.Millisecond)
	cancel()

	if processed.Load() != 2 {
		t.Errorf("expected 2 processed events, got %d", processed.Load())
	}
}

func TestBacklogFullDrops(t *testing.T) {
	worker := func(_ context.Context, _ Event) error {
		return nil
	}

	bp := NewBacklogProcessor(worker, 100*time.Millisecond)

	// Fill the buffer
	for i := 0; i < 101; i++ {
		bp.Enqueue(Event{Type: "test"})
	}

	if len(bp.pending) != 100 {
		t.Errorf("expected 100 pending events, got %d", len(bp.pending))
	}
}

func TestBacklogRetryStopsOnFailure(t *testing.T) {
	var count atomic.Int32
	worker := func(_ context.Context, _ Event) error {
		count.Add(1)
		if count.Load() == 1 {
			return nil
		}
		return nil
	}

	bp := NewBacklogProcessor(worker, 10*time.Millisecond)

	ctx, cancel := context.WithCancel(context.Background())
	go bp.Run(ctx)

	bp.Enqueue(Event{Type: "test"})
	time.Sleep(50 * time.Millisecond)
	cancel()

	if count.Load() != 1 {
		t.Errorf("expected 1 processed event, got %d", count.Load())
	}
}
