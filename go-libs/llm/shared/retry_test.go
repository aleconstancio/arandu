package shared

import (
	"context"
	"errors"
	"testing"
)

func TestDoWithRetry_Success(t *testing.T) {
	count := 0
	err := DoWithRetry(context.Background(), 3, func() error {
		count++
		if count < 2 {
			return errors.New("retry")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("DoWithRetry: %v", err)
	}
	if count != 2 {
		t.Errorf("expected 2 attempts, got %d", count)
	}
}

func TestDoWithRetry_Exhausted(t *testing.T) {
	count := 0
	err := DoWithRetry(context.Background(), 3, func() error {
		count++
		return errors.New("always fails")
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if count != 3 {
		t.Errorf("expected 3 attempts, got %d", count)
	}
}

func TestDoWithRetry_ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := DoWithRetry(ctx, 3, func() error {
		return errors.New("should not be called")
	})
	if err == nil {
		t.Fatal("expected context cancelled error")
	}
}

func TestDoWithRetry_AuthFailure(t *testing.T) {
	count := 0
	err := DoWithRetry(context.Background(), 3, func() error {
		count++
		return ErrAuthFailed
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, ErrAuthFailed) {
		t.Errorf("expected ErrAuthFailed, got %v", err)
	}
	if count != 1 {
		t.Errorf("expected 1 attempt (no retry on auth failure), got %d", count)
	}
}
