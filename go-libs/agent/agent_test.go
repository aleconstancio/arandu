package agent

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/aleconstancio/thoth/go-libs/intelligence"
	"github.com/aleconstancio/thoth/go-libs/maat"
	"github.com/aleconstancio/thoth/go-libs/persona"
)

// Mock implementations
type mockIngester struct {
	input *PipelineInput
	err   error
}

func (m *mockIngester) Ingest(_ context.Context, _ any) (*PipelineInput, error) {
	return m.input, m.err
}

type mockClassifier struct {
	result *intelligence.Classification
	err    error
}

func (m *mockClassifier) Classify(_ context.Context, _ *PipelineInput) (*intelligence.Classification, error) {
	return m.result, m.err
}

type mockAssembler struct {
	result AssembledContext
	err    error
}

func (m *mockAssembler) Assemble(_ context.Context, _ *PipelineInput) (AssembledContext, error) {
	return m.result, m.err
}

type mockPersonaSelector struct {
	result *persona.ResolvedPersona
	err    error
}

func (m *mockPersonaSelector) Select(_ context.Context, _ *PipelineInput) (*persona.ResolvedPersona, error) {
	return m.result, m.err
}

type mockGater struct {
	result *GaterResult
	err    error
}

func (m *mockGater) ShouldProceed(_ context.Context, _ *PipelineInput, _ AssembledContext, _ *persona.ResolvedPersona) (*GaterResult, error) {
	return m.result, m.err
}

type mockGenerator struct {
	result *GatewayTurnResult
	err    error
}

func (m *mockGenerator) Generate(_ context.Context, _ *PipelineInput, _ AssembledContext, _ *persona.ResolvedPersona, _ *GaterResult) (*GatewayTurnResult, error) {
	return m.result, m.err
}

type mockValidator struct {
	result GroundingResult
	err    error
}

func (m *mockValidator) Validate(_ context.Context, _ *GatewayTurnResult, _ AssembledContext) (GroundingResult, error) {
	return m.result, m.err
}

type mockLearner struct {
	result *LearningResult
	err    error
}

func (m *mockLearner) Learn(_ context.Context, _ *PipelineInput, _ *GatewayTurnResult, _ GroundingResult) (*LearningResult, error) {
	return m.result, m.err
}

// Tests
func TestAgentRunFullPipeline(t *testing.T) {
	agent := &Agent{
		Ingester: &mockIngester{input: &PipelineInput{TurnID: "t1", Content: "hello"}},
		Classifier: &mockClassifier{result: &intelligence.Classification{
			Primary: intelligence.Greetings,
		}},
		ContextAssembler: &mockAssembler{result: &maat.AssembledContext{Blocked: false}},
		PersonaSelector: &mockPersonaSelector{result: &persona.ResolvedPersona{
			Identity: persona.CoreIdentityProfile{Name: "Thoth"},
		}},
		Gater: &mockGater{result: &GaterResult{ShouldProceed: true}},
		Generator: &mockGenerator{result: &GatewayTurnResult{
			ReplyText: "Hello there!",
		}},
		Validator: &mockValidator{result: &maat.GroundingResult{Valid: true}},
		Learner:   &mockLearner{result: &LearningResult{BudgetLogged: true}},
	}

	result, err := agent.Run(context.Background(), "raw message")
	if err != nil {
		t.Fatalf("Run() error: %v", err)
	}
	if result.Input.TurnID != "t1" {
		t.Errorf("input.TurnID = %q, want %q", result.Input.TurnID, "t1")
	}
	if result.Generated.ReplyText != "Hello there!" {
		t.Errorf("generated.ReplyText = %q, want %q", result.Generated.ReplyText, "Hello there!")
	}
	if !result.Learning.BudgetLogged {
		t.Error("expected budget to be logged")
	}
}

func TestAgentRunNoGenerator(t *testing.T) {
	agent := &Agent{
		Ingester:   &mockIngester{input: &PipelineInput{TurnID: "t1"}},
		Classifier: &mockClassifier{result: &intelligence.Classification{}},
	}

	_, err := agent.Run(context.Background(), "msg")
	if !errors.Is(err, ErrNoGenerator) {
		t.Errorf("expected ErrNoGenerator, got %v", err)
	}
}

func TestAgentRunCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	agent := &Agent{}
	_, err := agent.Run(ctx, "msg")
	if !errors.Is(err, ErrPipelineCancelled) {
		t.Errorf("expected ErrPipelineCancelled, got %v", err)
	}
}

func TestAgentRunIngestError(t *testing.T) {
	agent := &Agent{
		Ingester: &mockIngester{err: errors.New("ingest failed")},
	}

	_, err := agent.Run(context.Background(), "msg")
	if err == nil {
		t.Fatal("expected error from ingest")
	}
	if !errors.Is(err, agent.Ingester.(*mockIngester).err) {
		if !contains(err.Error(), "ingest") {
			t.Errorf("error should mention ingest, got: %v", err)
		}
	}
}

func TestAgentRunClassifyError(t *testing.T) {
	agent := &Agent{
		Ingester:   &mockIngester{input: &PipelineInput{TurnID: "t1"}},
		Classifier: &mockClassifier{err: errors.New("classify failed")},
	}

	_, err := agent.Run(context.Background(), "msg")
	if err == nil {
		t.Fatal("expected error from classify")
	}
	if !contains(err.Error(), "classify") {
		t.Errorf("error should mention classify, got: %v", err)
	}
}

func TestAgentRunGated(t *testing.T) {
	agent := &Agent{
		Ingester:   &mockIngester{input: &PipelineInput{TurnID: "t1"}},
		Classifier: &mockClassifier{result: &intelligence.Classification{}},
		Gater: &mockGater{result: &GaterResult{
			ShouldProceed: false,
			Reason:        "not appropriate",
		}},
	}

	result, err := agent.Run(context.Background(), "msg")
	if err != nil {
		t.Fatalf("Run() error: %v", err)
	}
	if !result.Gated {
		t.Error("expected result.Gated to be true")
	}
	if result.GateReason != "not appropriate" {
		t.Errorf("gate reason = %q, want %q", result.GateReason, "not appropriate")
	}
	if result.Generated != nil {
		t.Error("should not generate when gated")
	}
}

func TestAgentRunBlocked(t *testing.T) {
	agent := &Agent{
		Ingester:         &mockIngester{input: &PipelineInput{TurnID: "t1"}},
		Classifier:       &mockClassifier{result: &intelligence.Classification{}},
		ContextAssembler: &mockAssembler{result: &maat.AssembledContext{Blocked: true}},
	}

	result, err := agent.Run(context.Background(), "msg")
	if err != nil {
		t.Fatalf("Run() error: %v", err)
	}
	if !result.Blocked {
		t.Error("expected result.Blocked to be true")
	}
}

func TestAgentRunNilStepsSkipped(t *testing.T) {
	agent := &Agent{
		Generator: &mockGenerator{result: &GatewayTurnResult{ReplyText: "ok"}},
	}

	result, err := agent.Run(context.Background(), "msg")
	if err != nil {
		t.Fatalf("Run() error: %v", err)
	}
	if result.Input != nil {
		t.Error("expected nil input when no ingester")
	}
	if result.Generated.ReplyText != "ok" {
		t.Errorf("reply = %q, want %q", result.Generated.ReplyText, "ok")
	}
}

func TestAgentRunTiming(t *testing.T) {
	agent := &Agent{
		Generator: &mockGenerator{result: &GatewayTurnResult{ReplyText: "ok"}},
	}

	start := time.Now()
	_, err := agent.Run(context.Background(), "msg")
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("Run() error: %v", err)
	}
	if elapsed > 5*time.Second {
		t.Errorf("pipeline took too long: %v", elapsed)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsSubstr(s, substr))
}

func containsSubstr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
