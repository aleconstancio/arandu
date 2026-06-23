package agent

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
)

func TestRetrySucceedsAfterFailures(t *testing.T) {
	var attempts atomic.Int32
	inner := &failableStage{
		name:      "generate",
		failUntil: 2,
		attempts:  &attempts,
	}

	p := NewPipeline(
		WithStage(inner),
		WithRetryStages(RetryStages{
			"generate": &RetryPolicy{MaxAttempts: 3, BaseDelay: 1},
		}),
	)

	result, err := p.Run(context.Background(), "raw")
	if err != nil {
		t.Fatalf("Run() error: %v", err)
	}
	if result == nil {
		t.Fatal("expected non-nil result")
	}
	if attempts.Load() != 3 {
		t.Errorf("attempts = %d, want 3", attempts.Load())
	}
}

func TestRetryExhaustsAttempts(t *testing.T) {
	var attempts atomic.Int32
	inner := &failableStage{
		name:      "generate",
		failUntil: 999,
		attempts:  &attempts,
	}

	p := NewPipeline(
		WithStage(inner),
		WithRetryStages(RetryStages{
			"generate": &RetryPolicy{MaxAttempts: 3, BaseDelay: 1},
		}),
	)

	_, err := p.Run(context.Background(), "raw")
	if err == nil {
		t.Fatal("expected error after retry exhaustion")
	}
	if attempts.Load() != 3 {
		t.Errorf("attempts = %d, want 3", attempts.Load())
	}
}

func TestRetryNotAppliedToUnspecifiedStages(t *testing.T) {
	var attempts atomic.Int32
	inner := &failableStage{
		name:      "classify",
		failUntil: 999,
		attempts:  &attempts,
	}

	p := NewPipeline(
		WithStage(inner),
		WithRetryStages(RetryStages{
			"generate": &RetryPolicy{MaxAttempts: 3, BaseDelay: 1},
		}),
	)

	_, err := p.Run(context.Background(), "raw")
	if err == nil {
		t.Fatal("expected error")
	}
	if attempts.Load() != 1 {
		t.Errorf("classify should not be retried, attempts = %d", attempts.Load())
	}
}

func TestRetryRespectsContextCancellation(t *testing.T) {
	var attempts atomic.Int32
	inner := &failableStage{
		name:      "generate",
		failUntil: 999,
		attempts:  &attempts,
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	p := NewPipeline(
		WithStage(inner),
		WithRetryStages(RetryStages{
			"generate": &RetryPolicy{MaxAttempts: 5, BaseDelay: 1},
		}),
	)

	_, err := p.Run(ctx, "raw")
	if err == nil {
		t.Fatal("expected error from cancelled context")
	}
}

// failableStage fails until failUntil attempts have been made.
type failableStage struct {
	name      string
	failUntil int
	attempts  *atomic.Int32
}

func (f *failableStage) Name() string { return f.name }

func (f *failableStage) Run(_ context.Context, _ *PipelineState) error {
	n := f.attempts.Add(1)
	if int(n) <= f.failUntil {
		return errors.New("transient failure")
	}
	return nil
}
