package resilience

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestCircuitBreaker_ClosedToOpen(t *testing.T) {
	cb := NewCircuitBreaker(3, time.Second)

	for i := 0; i < 3; i++ {
		err := cb.Execute(context.Background(), func() error {
			return errors.New("fail")
		})
		if err == nil {
			t.Fatal("expected error")
		}
	}

	if cb.State() != StateOpen {
		t.Fatalf("expected StateOpen, got %d", cb.State())
	}
}

func TestCircuitBreaker_OpenRejects(t *testing.T) {
	cb := NewCircuitBreaker(2, 10*time.Second)

	for i := 0; i < 2; i++ {
		cb.Execute(context.Background(), func() error {
			return errors.New("fail")
		})
	}

	err := cb.Execute(context.Background(), func() error {
		t.Fatal("should not execute")
		return nil
	})
	if !errors.Is(err, ErrCircuitOpen) {
		t.Fatalf("expected ErrCircuitOpen, got %v", err)
	}
}

func TestCircuitBreaker_HalfOpenToClosed(t *testing.T) {
	cb := NewCircuitBreaker(2, 50*time.Millisecond)

	for i := 0; i < 2; i++ {
		cb.Execute(context.Background(), func() error {
			return errors.New("fail")
		})
	}

	time.Sleep(100 * time.Millisecond)

	err := cb.Execute(context.Background(), func() error {
		return nil
	})
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}

	if cb.State() != StateClosed {
		t.Fatalf("expected StateClosed, got %d", cb.State())
	}
}

func TestCircuitBreaker_HalfOpenToOpen(t *testing.T) {
	cb := NewCircuitBreaker(2, 50*time.Millisecond)

	for i := 0; i < 2; i++ {
		cb.Execute(context.Background(), func() error {
			return errors.New("fail")
		})
	}

	time.Sleep(100 * time.Millisecond)

	err := cb.Execute(context.Background(), func() error {
		return errors.New("fail again")
	})
	if err == nil {
		t.Fatal("expected error")
	}

	if cb.State() != StateOpen {
		t.Fatalf("expected StateOpen, got %d", cb.State())
	}
}

func TestCircuitBreaker_SuccessResetsCount(t *testing.T) {
	cb := NewCircuitBreaker(3, time.Second)

	cb.Execute(context.Background(), func() error {
		return errors.New("fail")
	})
	cb.Execute(context.Background(), func() error {
		return nil
	})
	cb.Execute(context.Background(), func() error {
		return errors.New("fail")
	})

	if cb.State() != StateClosed {
		t.Fatalf("expected StateClosed, got %d", cb.State())
	}
}

func TestCircuitBreaker_Reset(t *testing.T) {
	cb := NewCircuitBreaker(2, time.Second)

	for i := 0; i < 2; i++ {
		cb.Execute(context.Background(), func() error {
			return errors.New("fail")
		})
	}

	cb.Reset()

	if cb.State() != StateClosed {
		t.Fatalf("expected StateClosed after reset, got %d", cb.State())
	}

	err := cb.Execute(context.Background(), func() error {
		return nil
	})
	if err != nil {
		t.Fatalf("expected nil after reset, got %v", err)
	}
}
