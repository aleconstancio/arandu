package steps

import (
	"context"
	"testing"

	"github.com/aleconstancio/arandu/v2/engine/core/prompt/promptcore"
)

func TestStepChain_RunsInOrder(t *testing.T) {
	var order []string
	s1 := &mockStep{name: "first", runFn: func(_ context.Context, _ *AssemblyState) error {
		order = append(order, "first")
		return nil
	}}
	s2 := &mockStep{name: "second", runFn: func(_ context.Context, _ *AssemblyState) error {
		order = append(order, "second")
		return nil
	}}

	chain := NewStepChain(s1, s2)
	err := chain.Run(context.Background(), &AssemblyState{})
	if err != nil {
		t.Fatal(err)
	}

	if len(order) != 2 || order[0] != "first" || order[1] != "second" {
		t.Errorf("expected [first second], got %v", order)
	}
}

func TestStepChain_StopsOnError(t *testing.T) {
	called := false
	s1 := &mockStep{name: "fail", runFn: func(_ context.Context, _ *AssemblyState) error {
		return context.Canceled
	}}
	s2 := &mockStep{name: "never", runFn: func(_ context.Context, _ *AssemblyState) error {
		called = true
		return nil
	}}

	chain := NewStepChain(s1, s2)
	err := chain.Run(context.Background(), &AssemblyState{})
	if err == nil {
		t.Fatal("expected error from first step")
	}
	if called {
		t.Error("second step should not have been called")
	}
}

func TestStepChain_ContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	s := &mockStep{name: "s", runFn: func(ctx context.Context, _ *AssemblyState) error {
		return ctx.Err()
	}}

	chain := NewStepChain(s)
	err := chain.Run(ctx, &AssemblyState{})
	if err == nil {
		t.Fatal("expected error from cancelled context")
	}
}

func TestGateStep_BlocksOnGate(t *testing.T) {
	gate := &mockGate{name: "blocker", result: promptcore.GateResult{
		Status: promptcore.GateBlock,
	}}

	state := &AssemblyState{
		Blueprint: promptcore.Blueprint{
			Gates: []promptcore.Gate{gate},
		},
	}

	step := &GateStep{}
	err := step.Run(context.Background(), state)
	if err != nil {
		t.Fatal(err)
	}
	if !state.Blocked {
		t.Error("expected state.Blocked to be true")
	}
	if len(state.GateResults) != 1 {
		t.Errorf("expected 1 gate result, got %d", len(state.GateResults))
	}
}

func TestGateStep_PassWhenNoGates(t *testing.T) {
	state := &AssemblyState{
		Blueprint: promptcore.Blueprint{},
	}

	step := &GateStep{}
	err := step.Run(context.Background(), state)
	if err != nil {
		t.Fatal(err)
	}
	if state.Blocked {
		t.Error("expected not blocked with no gates")
	}
}

type mockStep struct {
	name  string
	runFn func(ctx context.Context, state *AssemblyState) error
}

func (m *mockStep) Name() string                                        { return m.name }
func (m *mockStep) Run(ctx context.Context, state *AssemblyState) error { return m.runFn(ctx, state) }

type mockGate struct {
	name   string
	result promptcore.GateResult
}

func (m *mockGate) Name() string { return m.name }
func (m *mockGate) Check(_ context.Context, _ map[string][]promptcore.ContextItem) (promptcore.GateResult, error) {
	return m.result, nil
}
