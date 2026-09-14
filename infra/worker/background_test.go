package worker

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestBackgroundWorker(t *testing.T) {
	var count atomic.Int32
	handler := func(ctx context.Context) {
		count.Add(1)
	}

	bw := NewBackgroundWorker("test", 10*time.Millisecond, handler)

	ctx, cancel := context.WithCancel(context.Background())
	go bw.Run(ctx)

	time.Sleep(25 * time.Millisecond)
	cancel()

	if count.Load() == 0 {
		t.Error("expected handler to be called at least once")
	}
}

func TestBackgroundWorkerStop(t *testing.T) {
	var count atomic.Int32
	handler := func(ctx context.Context) {
		count.Add(1)
	}

	bw := NewBackgroundWorker("test", 5*time.Millisecond, handler)
	bw.Stop()

	// Run should return immediately since the ticker was stopped
	ctx, cancel := context.WithCancel(context.Background())
	go bw.Run(ctx)

	time.Sleep(20 * time.Millisecond)
	cancel()

	// Handler might fire once more (tick already in channel), but shouldn't loop
	if count.Load() > 2 {
		t.Errorf("expected at most 2 calls after stop, got %d", count.Load())
	}
}
