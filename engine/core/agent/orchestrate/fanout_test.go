package orchestrate

import (
	"context"
	"strings"
	"testing"

	"github.com/aleconstancio/arandu/v2/engine/core/agent"
)

func TestFanOutOrchestratorRun(t *testing.T) {
	fo := NewFanOutOrchestrator(nil, nil)
	fo.AddBranch(FanOutStep{Name: "branch1", Agent: testAgent("out-1")})
	fo.AddBranch(FanOutStep{Name: "branch2", Agent: testAgent("out-2")})

	state := NewSharedState("input")
	result, err := fo.Run(context.Background(), state)
	if err != nil {
		t.Fatalf("Run() error: %v", err)
	}
	if result.Primary == nil {
		t.Fatal("expected non-nil primary")
	}
	if len(result.AgentResults) != 2 {
		t.Errorf("expected 2 results, got %d", len(result.AgentResults))
	}
	if result.Metadata["branch_count"] != 2 {
		t.Errorf("expected branch_count=2, got %v", result.Metadata["branch_count"])
	}
}

func TestFanOutOrchestratorCustomMerge(t *testing.T) {
	merge := func(results map[string]*agent.TurnResult) (*agent.TurnResult, error) {
		var texts []string
		for _, r := range results {
			if r.Generated != nil {
				texts = append(texts, r.Generated.ReplyText)
			}
		}
		return &agent.TurnResult{
			Generated: &agent.GatewayTurnResult{ReplyText: strings.Join(texts, "+")},
		}, nil
	}

	fo := NewFanOutOrchestrator(merge, nil)
	fo.AddBranch(FanOutStep{Name: "a", Agent: testAgent("alpha")})
	fo.AddBranch(FanOutStep{Name: "b", Agent: testAgent("beta")})

	state := NewSharedState("input")
	result, err := fo.Run(context.Background(), state)
	if err != nil {
		t.Fatalf("Run() error: %v", err)
	}
	if !strings.Contains(result.Primary.Generated.ReplyText, "+") {
		t.Errorf("expected joined text, got %q", result.Primary.Generated.ReplyText)
	}
}

func TestFanOutOrchestratorCustomInputFunc(t *testing.T) {
	fo := NewFanOutOrchestrator(nil, nil)
	fo.AddBranch(FanOutStep{
		Name:  "branch1",
		Agent: testAgent("result"),
		InputFunc: func(state *SharedState) any {
			return "custom-input"
		},
	})

	state := NewSharedState("default")
	result, err := fo.Run(context.Background(), state)
	if err != nil {
		t.Fatalf("Run() error: %v", err)
	}
	if result.Primary == nil {
		t.Fatal("expected non-nil primary")
	}
}

func TestFanOutOrchestratorAllFail(t *testing.T) {
	fo := NewFanOutOrchestrator(nil, nil)
	fo.AddBranch(FanOutStep{Name: "a", Agent: testAgentErr("fail")})
	fo.AddBranch(FanOutStep{Name: "b", Agent: testAgentErr("fail")})

	state := NewSharedState("input")
	_, err := fo.Run(context.Background(), state)
	if err == nil {
		t.Fatal("expected error when all branches fail")
	}
}

func TestFanOutOrchestratorPartialFailure(t *testing.T) {
	fo := NewFanOutOrchestrator(nil, nil)
	fo.AddBranch(FanOutStep{Name: "ok", Agent: testAgent("fine")})
	fo.AddBranch(FanOutStep{Name: "fail", Agent: testAgentErr("nope")})

	state := NewSharedState("input")
	result, err := fo.Run(context.Background(), state)
	if err != nil {
		t.Fatalf("Run() error: %v", err)
	}
	if len(result.AgentResults) != 1 {
		t.Errorf("expected 1 result, got %d", len(result.AgentResults))
	}
}

func TestFanOutOrchestratorName(t *testing.T) {
	fo := NewFanOutOrchestrator(nil, nil)
	if fo.Name() != "fanout" {
		t.Errorf("Name() = %q, want %q", fo.Name(), "fanout")
	}
}

func TestDefaultFanOutMerge(t *testing.T) {
	_, err := defaultFanOutMerge(map[string]*agent.TurnResult{})
	if err == nil {
		t.Fatal("expected error for empty results")
	}

	results := map[string]*agent.TurnResult{
		"a": {Generated: &agent.GatewayTurnResult{ReplyText: "hello"}},
	}
	merged, err := defaultFanOutMerge(results)
	if err != nil {
		t.Fatalf("defaultFanOutMerge error: %v", err)
	}
	if merged.Generated.ReplyText != "hello" {
		t.Errorf("expected 'hello', got %q", merged.Generated.ReplyText)
	}
}

func TestDefaultFanOutMergeMultiple(t *testing.T) {
	results := map[string]*agent.TurnResult{
		"a": {Generated: &agent.GatewayTurnResult{ReplyText: "a"}},
		"b": {Generated: &agent.GatewayTurnResult{ReplyText: "b"}},
	}
	merged, err := defaultFanOutMerge(results)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if !strings.Contains(merged.Generated.ReplyText, "a") || !strings.Contains(merged.Generated.ReplyText, "b") {
		t.Errorf("expected both 'a' and 'b' in merged text, got %q", merged.Generated.ReplyText)
	}
}

func TestFanOutWithNilInputFunc(t *testing.T) {
	called := false
	fo := NewFanOutOrchestrator(func(results map[string]*agent.TurnResult) (*agent.TurnResult, error) {
		called = true
		return &agent.TurnResult{
			Generated: &agent.GatewayTurnResult{ReplyText: "merged"},
		}, nil
	}, nil)
	fo.AddBranch(FanOutStep{
		Name:  "b1",
		Agent: testAgent("x"),
	})

	state := NewSharedState("input")
	_, err := fo.Run(context.Background(), state)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if !called {
		t.Error("expected custom merge to be called")
	}
}
