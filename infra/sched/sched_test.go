package sched

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestSchedulerRuns(t *testing.T) {
	var count atomic.Int32
	s := New(10*time.Millisecond, func(ctx context.Context) {
		count.Add(1)
	})

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	s.Run(ctx)

	if count.Load() < 1 {
		t.Fatalf("expected at least 1 execution, got %d", count.Load())
	}
}

func TestSchedulerStopsOnContext(t *testing.T) {
	var count atomic.Int32
	s := New(10*time.Millisecond, func(ctx context.Context) {
		count.Add(1)
	})

	ctx, cancel := context.WithCancel(context.Background())
	go s.Run(ctx)

	time.Sleep(50 * time.Millisecond)
	cancel()
	before := count.Load()
	time.Sleep(50 * time.Millisecond)
	after := count.Load()

	if after > before+2 {
		t.Errorf("scheduler should have stopped, ran %d more times", after-before)
	}
}
