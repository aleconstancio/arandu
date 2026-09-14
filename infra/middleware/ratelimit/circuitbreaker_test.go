package ratelimit

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestCircuitBreakerStartsClosed(t *testing.T) {
	cb := NewCircuitBreaker(3, time.Second)
	if cb.State() != CBStateClosed {
		t.Fatalf("expected closed, got %d", cb.State())
	}
}

func TestCircuitBreakerOpensAfterThreshold(t *testing.T) {
	cb := NewCircuitBreaker(3, time.Minute)
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		cb.Execute(ctx, func() error { return errors.New("fail") })
	}

	if cb.State() != CBStateOpen {
		t.Fatalf("expected open after 3 failures, got %d", cb.State())
	}
}

func TestCircuitBreakerRejectsWhenOpen(t *testing.T) {
	cb := NewCircuitBreaker(1, time.Minute)
	ctx := context.Background()

	cb.Execute(ctx, func() error { return errors.New("fail") })

	err := cb.Execute(ctx, func() error { return nil })
	if !errors.Is(err, ErrCircuitOpen) {
		t.Fatalf("expected ErrCircuitOpen, got %v", err)
	}
}

func TestCircuitBreakerResetsAfterSuccess(t *testing.T) {
	cb := NewCircuitBreaker(2, time.Minute)
	ctx := context.Background()

	cb.Execute(ctx, func() error { return errors.New("fail") })
	cb.Execute(ctx, func() error { return nil })

	if cb.State() != CBStateClosed {
		t.Fatalf("expected closed after success, got %d", cb.State())
	}
}
