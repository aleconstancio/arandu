package retry

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestDo_Success(t *testing.T) {
	count := 0
	err := Do(context.Background(), Config{MaxAttempts: 3, BaseDelay: time.Millisecond}, func() error {
		count++
		if count < 2 {
			return errors.New("retry")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("Do: %v", err)
	}
	if count != 2 {
		t.Errorf("expected 2 attempts, got %d", count)
	}
}

func TestDo_Exhausted(t *testing.T) {
	count := 0
	err := Do(context.Background(), Config{MaxAttempts: 3, BaseDelay: time.Millisecond}, func() error {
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

func TestDo_ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := Do(ctx, Config{MaxAttempts: 3, BaseDelay: time.Millisecond}, func() error {
		return errors.New("should not be called")
	})
	if err == nil {
		t.Fatal("expected context cancelled error")
	}
}

func TestDo_NoRetry(t *testing.T) {
	count := 0
	err := Do(context.Background(), Config{MaxAttempts: 1, BaseDelay: time.Millisecond}, func() error {
		count++
		return errors.New("fail")
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if count != 1 {
		t.Errorf("expected 1 attempt, got %d", count)
	}
}

func TestDo_Defaults(t *testing.T) {
	count := 0
	err := Do(context.Background(), Config{}, func() error {
		count++
		if count < 3 {
			return errors.New("retry")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("Do: %v", err)
	}
	if count != 3 {
		t.Errorf("expected 3 attempts with defaults, got %d", count)
	}
}
