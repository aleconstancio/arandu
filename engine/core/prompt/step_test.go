package prompt

import (
	"context"
	"testing"

	"github.com/urupedev/arandu/v2/engine/core/errors"
)

func TestStepChain_Run(t *testing.T) {
	executed := []string{}
	step1 := &testStep{name: "step1", fn: func(ctx context.Context, state *AssemblyState) error {
		executed = append(executed, "step1")
		return nil
	}}
	step2 := &testStep{name: "step2", fn: func(ctx context.Context, state *AssemblyState) error {
		executed = append(executed, "step2")
		return nil
	}}

	chain := NewStepChain(step1, step2)
	state := &AssemblyState{}
	err := chain.Run(context.Background(), state)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(executed) != 2 {
		t.Errorf("expected 2 steps executed, got %d", len(executed))
	}
}

func TestStepChain_Error(t *testing.T) {
	step1 := &testStep{name: "step1", fn: func(ctx context.Context, state *AssemblyState) error {
		return errors.E("test", "failed", nil)
	}}
	step2 := &testStep{name: "step2", fn: func(ctx context.Context, state *AssemblyState) error {
		t.Error("step2 should not execute")
		return nil
	}}

	chain := NewStepChain(step1, step2)
	state := &AssemblyState{}
	err := chain.Run(context.Background(), state)
	if err == nil {
		t.Error("expected error")
	}
}

func TestStepChain_ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	step1 := &testStep{name: "step1", fn: func(ctx context.Context, state *AssemblyState) error {
		return nil
	}}

	chain := NewStepChain(step1)
	state := &AssemblyState{}
	err := chain.Run(ctx, state)
	if err == nil {
		t.Error("expected error from cancelled context")
	}
}

type testStep struct {
	name string
	fn   func(ctx context.Context, state *AssemblyState) error
}

func (s *testStep) Name() string                                        { return s.name }
func (s *testStep) Run(ctx context.Context, state *AssemblyState) error { return s.fn(ctx, state) }
