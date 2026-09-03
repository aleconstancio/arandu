package orchestrate

import (
	"context"
	"testing"

	"github.com/aleconstancio/arandu/v2/engine/core/agent"
)

type stubPlanner struct {
	tasks []DelegateTask
	err   error
}

func (p *stubPlanner) Plan(_ context.Context, _ any, _ map[string]*agent.Agent) ([]DelegateTask, error) {
	return p.tasks, p.err
}

type stubSynthesizer struct {
	result *agent.TurnResult
	err    error
}

func (s *stubSynthesizer) Synthesize(_ context.Context, _ any, _ map[string]*agent.TurnResult) (*agent.TurnResult, error) {
	return s.result, s.err
}

func TestSupervisorOrchestratorRun(t *testing.T) {
	planner := &stubPlanner{
		tasks: []DelegateTask{
			{AgentName: "researcher", Prompt: "research this"},
			{AgentName: "writer", Prompt: "write about this"},
		},
	}
	synth := &stubSynthesizer{
		result: &agent.TurnResult{
			Generated: &agent.GatewayTurnResult{ReplyText: "synthesized answer"},
		},
	}

	sup := NewSupervisorOrchestrator(nil, planner, synth, nil)
	sup.AddSpecialist("researcher", testAgent("research result"))
	sup.AddSpecialist("writer", testAgent("writing result"))

	state := NewSharedState("test input")
	result, err := sup.Run(context.Background(), state)
	if err != nil {
		t.Fatalf("Run() error: %v", err)
	}
	if result.Primary == nil {
		t.Fatal("expected non-nil primary")
	}
	if result.Primary.Generated.ReplyText != "synthesized answer" {
		t.Errorf("expected synthesized answer, got %q", result.Primary.Generated.ReplyText)
	}
	if len(result.AgentResults) != 2 {
		t.Errorf("expected 2 results, got %d", len(result.AgentResults))
	}
}

func TestSupervisorOrchestratorPlanError(t *testing.T) {
	planner := &stubPlanner{err: context.Canceled}
	synth := &stubSynthesizer{result: &agent.TurnResult{}}

	sup := NewSupervisorOrchestrator(nil, planner, synth, nil)
	sup.AddSpecialist("s1", testAgent("ok"))

	state := NewSharedState("input")
	_, err := sup.Run(context.Background(), state)
	if err == nil {
		t.Fatal("expected error from planner")
	}
}

func TestSupervisorOrchestratorUnknownSpecialist(t *testing.T) {
	planner := &stubPlanner{
		tasks: []DelegateTask{{AgentName: "unknown", Prompt: "do something"}},
	}
	synth := &stubSynthesizer{result: &agent.TurnResult{}}

	sup := NewSupervisorOrchestrator(nil, planner, synth, nil)

	state := NewSharedState("input")
	_, err := sup.Run(context.Background(), state)
	if err == nil {
		t.Fatal("expected error for unknown specialist")
	}
}

func TestSupervisorOrchestratorName(t *testing.T) {
	planner := &stubPlanner{tasks: []DelegateTask{{AgentName: "s", Prompt: "p"}}}
	synth := &stubSynthesizer{result: &agent.TurnResult{}}

	sup := NewSupervisorOrchestrator(nil, planner, synth, nil)
	if sup.Name() != "supervisor" {
		t.Errorf("Name() = %q, want %q", sup.Name(), "supervisor")
	}
}

func TestPlannerFunc(t *testing.T) {
	called := false
	fn := PlannerFunc(func(_ context.Context, _ any, _ map[string]*agent.Agent) ([]DelegateTask, error) {
		called = true
		return nil, nil
	})
	fn.Plan(context.Background(), nil, nil)
	if !called {
		t.Error("expected PlannerFunc to be called")
	}
}

func TestSynthesizerFunc(t *testing.T) {
	called := false
	fn := SynthesizerFunc(func(_ context.Context, _ any, _ map[string]*agent.TurnResult) (*agent.TurnResult, error) {
		called = true
		return nil, nil
	})
	fn.Synthesize(context.Background(), nil, nil)
	if !called {
		t.Error("expected SynthesizerFunc to be called")
	}
}
