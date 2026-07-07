package domain

import (
	"context"
	"log/slog"
	"sync/atomic"
	"testing"
)

func TestLearningDispatcherDispatchesToExecutor(t *testing.T) {
	var called atomic.Int32
	exec := &mockExecutor{called: &called}

	d := NewLearningDispatcher(exec, &mockWorkerPool{}, slog.Default())
	done := d.Dispatch(context.Background(), LearningResult{BudgetLogged: true})
	<-done

	if called.Load() != 1 {
		t.Errorf("expected executor called once, got %d", called.Load())
	}
}

func TestLearningDispatcherSkipsNilExecutor(t *testing.T) {
	d := NewLearningDispatcher(nil, &mockWorkerPool{}, slog.Default())
	done := d.Dispatch(context.Background(), LearningResult{BudgetLogged: true})
	<-done
	// Should not panic
}

func TestLearningDispatcherUsesDetachedContext(t *testing.T) {
	var capturedCtx context.Context
	exec := &ctxSnifferExecutor{ctx: &capturedCtx}

	d := NewLearningDispatcher(exec, &mockWorkerPool{}, slog.Default())

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel immediately

	done := d.Dispatch(ctx, LearningResult{BudgetLogged: true})
	<-done

	if capturedCtx == nil {
		t.Fatal("expected executor to be called")
	}
	// The captured context should be different from the cancelled parent context.
	// It may be cancelled after Execute returns (due to defer cancel), but
	// during execution it should have been a fresh detached context.
	if capturedCtx == ctx {
		t.Error("expected detached context, got the same cancelled context")
	}
}

func TestLearningDispatcherNilResult(t *testing.T) {
	var called atomic.Int32
	exec := &mockExecutor{called: &called}

	d := NewLearningDispatcher(exec, &mockWorkerPool{}, slog.Default())
	done := d.Dispatch(context.Background(), LearningResult{})
	<-done

	if called.Load() != 1 {
		t.Errorf("expected executor called for empty result, got %d", called.Load())
	}
}

func TestLearningDispatcherDefaultLogger(t *testing.T) {
	exec := &mockExecutor{}
	d := NewLearningDispatcher(exec, &mockWorkerPool{}, nil)
	if d.logger == nil {
		t.Error("expected default logger to be set")
	}
}

// Test helpers

type mockWorkerPool struct{}

func (m *mockWorkerPool) Submit(fn func(ctx context.Context) error) bool {
	_ = fn(context.Background())
	return true
}

type mockExecutor struct {
	called *atomic.Int32
}

func (m *mockExecutor) Execute(_ context.Context, _ LearningResult) {
	if m.called != nil {
		m.called.Add(1)
	}
}

type ctxSnifferExecutor struct {
	ctx *context.Context
}

func (s *ctxSnifferExecutor) Execute(ctx context.Context, _ LearningResult) {
	*s.ctx = ctx
}
