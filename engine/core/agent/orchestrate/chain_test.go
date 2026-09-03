package orchestrate

import (
	"context"
	"testing"

	"github.com/aleconstancio/arandu/v2/engine/core/agent"
)

func TestChainOrchestratorRun(t *testing.T) {
	chain := NewChainOrchestrator(nil)
	chain.AddStep(ChainStep{
		Name:  "step1",
		Agent: testAgent("output-1"),
	})
	chain.AddStep(ChainStep{
		Name:  "step2",
		Agent: testAgent("output-2"),
	})

	state := NewSharedState("input")
	result, err := chain.Run(context.Background(), state)
	if err != nil {
		t.Fatalf("Run() error: %v", err)
	}
	if result.Primary == nil {
		t.Fatal("expected non-nil primary")
	}
	if len(result.AgentResults) != 2 {
		t.Errorf("expected 2 results, got %d", len(result.AgentResults))
	}
	if result.Metadata["step_count"] != 2 {
		t.Errorf("expected step_count=2, got %v", result.Metadata["step_count"])
	}
}

func TestChainOrchestratorWithTransform(t *testing.T) {
	chain := NewChainOrchestrator(nil)
	chain.AddStep(ChainStep{
		Name:  "step1",
		Agent: testAgent("first"),
		Transform: func(_ context.Context, prev *agent.TurnResult) (any, error) {
			return "transformed: " + prev.Generated.ReplyText, nil
		},
	})
	chain.AddStep(ChainStep{
		Name:  "step2",
		Agent: testAgent("second"),
	})

	state := NewSharedState("input")
	result, err := chain.Run(context.Background(), state)
	if err != nil {
		t.Fatalf("Run() error: %v", err)
	}
	if result.Primary == nil {
		t.Fatal("expected non-nil primary")
	}
}

func TestChainOrchestratorStepError(t *testing.T) {
	chain := NewChainOrchestrator(nil)
	chain.AddStep(ChainStep{
		Name:  "fail",
		Agent: testAgentErr("boom"),
	})

	state := NewSharedState("input")
	_, err := chain.Run(context.Background(), state)
	if err == nil {
		t.Fatal("expected error from failing step")
	}
}

func TestChainOrchestratorNoSteps(t *testing.T) {
	chain := NewChainOrchestrator(nil)

	state := NewSharedState("input")
	_, err := chain.Run(context.Background(), state)
	if err == nil {
		t.Fatal("expected error for no steps")
	}
}

func TestChainOrchestratorTransformError(t *testing.T) {
	chain := NewChainOrchestrator(nil)
	chain.AddStep(ChainStep{
		Name:  "step1",
		Agent: testAgent("ok"),
		Transform: func(_ context.Context, _ *agent.TurnResult) (any, error) {
			return nil, context.Canceled
		},
	})

	state := NewSharedState("input")
	_, err := chain.Run(context.Background(), state)
	if err == nil {
		t.Fatal("expected error from transform")
	}
}

func TestChainOrchestratorName(t *testing.T) {
	chain := NewChainOrchestrator(nil)
	if chain.Name() != "chain" {
		t.Errorf("Name() = %q, want %q", chain.Name(), "chain")
	}
}
