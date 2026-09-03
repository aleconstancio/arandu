package orchestrate

import (
	"context"
	"testing"

	"github.com/aleconstancio/arandu/v2/engine/core/agent"
)

func TestVotingMergeMajority(t *testing.T) {
	results := map[string]*agent.TurnResult{
		"a": {Generated: &agent.GatewayTurnResult{ReplyText: "yes"}},
		"b": {Generated: &agent.GatewayTurnResult{ReplyText: "yes"}},
		"c": {Generated: &agent.GatewayTurnResult{ReplyText: "no"}},
	}

	merged, err := VotingMerge().Merge(results)
	if err != nil {
		t.Fatalf("Merge() error: %v", err)
	}
	if merged.Generated.ReplyText != "yes" {
		t.Errorf("expected majority 'yes', got %q", merged.Generated.ReplyText)
	}
}

func TestVotingMergeEmpty(t *testing.T) {
	results := map[string]*agent.TurnResult{}

	_, err := VotingMerge().Merge(results)
	if err == nil {
		t.Fatal("expected error for empty results")
	}
}

func TestConcatMerge(t *testing.T) {
	results := map[string]*agent.TurnResult{
		"a": {Generated: &agent.GatewayTurnResult{ReplyText: "hello"}},
		"b": {Generated: &agent.GatewayTurnResult{ReplyText: "world"}},
	}

	merged, err := ConcatMerge(" | ").Merge(results)
	if err != nil {
		t.Fatalf("Merge() error: %v", err)
	}
	if merged.Generated.ReplyText == "" {
		t.Error("expected non-empty concatenated text")
	}
}

func TestConcatMergeEmpty(t *testing.T) {
	results := map[string]*agent.TurnResult{}

	_, err := ConcatMerge(", ").Merge(results)
	if err == nil {
		t.Fatal("expected error for empty results")
	}
}

func TestSwarmOrchestratorRun(t *testing.T) {
	swarm := NewSwarmOrchestrator(FirstSuccessMerge(), nil)
	swarm.AddAgent("a", testAgent("result-a"))
	swarm.AddAgent("b", testAgent("result-b"))

	state := NewSharedState("test input")
	result, err := swarm.Run(context.Background(), state)
	if err != nil {
		t.Fatalf("Run() error: %v", err)
	}
	if result.Primary == nil {
		t.Fatal("expected non-nil primary result")
	}
	if len(result.AgentResults) != 2 {
		t.Errorf("expected 2 agent results, got %d", len(result.AgentResults))
	}
	if result.Metadata["agent_count"] != 2 {
		t.Errorf("expected agent_count=2, got %v", result.Metadata["agent_count"])
	}
}

func TestSwarmOrchestratorAllFail(t *testing.T) {
	swarm := NewSwarmOrchestrator(FirstSuccessMerge(), nil)
	swarm.AddAgent("a", testAgentErr("fail-a"))
	swarm.AddAgent("b", testAgentErr("fail-b"))

	state := NewSharedState("test input")
	_, err := swarm.Run(context.Background(), state)
	if err == nil {
		t.Fatal("expected error when all agents fail")
	}
}

func TestSwarmOrchestratorPartialFailure(t *testing.T) {
	swarm := NewSwarmOrchestrator(FirstSuccessMerge(), nil)
	swarm.AddAgent("a", testAgent("ok"))
	swarm.AddAgent("b", testAgentErr("fail"))

	state := NewSharedState("test input")
	result, err := swarm.Run(context.Background(), state)
	if err != nil {
		t.Fatalf("Run() error: %v", err)
	}
	if result.Primary == nil {
		t.Fatal("expected non-nil primary")
	}
	if len(result.AgentResults) != 1 {
		t.Errorf("expected 1 successful result, got %d", len(result.AgentResults))
	}
}

func TestSwarmOrchestratorName(t *testing.T) {
	swarm := NewSwarmOrchestrator(FirstSuccessMerge(), nil)
	if swarm.Name() != "swarm" {
		t.Errorf("Name() = %q, want %q", swarm.Name(), "swarm")
	}
}

func TestVotingMergeDeterministic(t *testing.T) {
	results := map[string]*agent.TurnResult{
		"a": {Generated: &agent.GatewayTurnResult{ReplyText: "option_a"}},
		"b": {Generated: &agent.GatewayTurnResult{ReplyText: "option_b"}},
		"c": {Generated: &agent.GatewayTurnResult{ReplyText: "option_c"}},
	}

	seen := make(map[string]bool)
	for i := 0; i < 100; i++ {
		merged, err := VotingMerge().Merge(results)
		if err != nil {
			t.Fatalf("Merge() error: %v", err)
		}
		seen[merged.Generated.ReplyText] = true
	}

	if len(seen) != 1 {
		t.Errorf("expected deterministic result, got %v", seen)
	}
}

func TestMergeStrategyFunc(t *testing.T) {
	called := false
	fn := MergeStrategyFunc(func(results map[string]*agent.TurnResult) (*agent.TurnResult, error) {
		called = true
		return nil, nil
	})
	fn.Merge(nil)
	if !called {
		t.Error("expected MergeStrategyFunc to be called")
	}
}
