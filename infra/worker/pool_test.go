package worker

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestPoolSubmitAndExecute(t *testing.T) {
	p := NewPool("test", 2, 10)
	defer p.Shutdown()

	executed := make(chan struct{})
	ok := p.Submit(func(ctx context.Context) error {
		close(executed)
		return nil
	})
	if !ok {
		t.Fatal("Submit returned false")
	}

	select {
	case <-executed:
	case <-time.After(time.Second):
		t.Fatal("task was not executed within 1s")
	}
}

func TestPoolQueueFull(t *testing.T) {
	p := NewPool("test", 1, 1) // queue size 1

	// Block the single worker
	blocker := make(chan struct{})
	p.Submit(func(ctx context.Context) error {
		<-blocker
		return nil
	})

	time.Sleep(10 * time.Millisecond)

	// Fill the queue
	p.Submit(func(ctx context.Context) error { return nil })

	// Next submit should fail (queue full + worker busy)
	ok := p.Submit(func(ctx context.Context) error { return nil })
	if ok {
		t.Fatal("expected Submit to return false when queue is full")
	}
	close(blocker)
}

func TestPoolShutdownRejectsTasks(t *testing.T) {
	p := NewPool("test", 1, 5)
	p.Shutdown()

	ok := p.Submit(func(ctx context.Context) error { return nil })
	if ok {
		t.Fatal("expected Submit to return false after shutdown")
	}
}

func TestPoolPanicRecovery(t *testing.T) {
	p := NewPool("test", 1, 5)
	defer p.Shutdown()

	done := make(chan struct{})
	p.Submit(func(ctx context.Context) error {
		panic("simulated panic")
	})
	p.Submit(func(ctx context.Context) error {
		close(done)
		return nil
	})

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("task after panic was not executed")
	}
}

func TestPoolTimeout(t *testing.T) {
	p := NewPool("test", 1, 5, PoolTimeout(10*time.Millisecond))
	defer p.Shutdown()

	err := errors.New("timeout should not propagate as error from pool")
	p.Submit(func(ctx context.Context) error {
		<-ctx.Done()
		return ctx.Err()
	})
	_ = err
}
