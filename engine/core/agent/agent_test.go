package agent

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/aleconstancio/talos/engine/intelligence"
	"github.com/aleconstancio/talos/engine/core/context"
	"github.com/aleconstancio/talos/behavior/persona"
)

// Mock implementations using concrete types
type mockIngester struct {
	input *PipelineInput
	err   error
}

func (m *mockIngester) Ingest(_ context.Context, _ any) (*PipelineInput, error) {
	return m.input, m.err
}

type mockClassifier struct {
	result intelligence.DetailedClassification
	err    error
}

func (m *mockClassifier) Classify(_ context.Context, _ *PipelineInput) (intelligence.DetailedClassification, error) {
	return m.result, m.err
}

type mockAssembler struct {
	result *maat.AssembledContext
	err    error
}

func (m *mockAssembler) Assemble(_ context.Context, _ *PipelineInput) (*maat.AssembledContext, error) {
	return m.result, m.err
}

type mockPersonaSelector struct {
	result *minotaur.ResolvedPersona
	err    error
}

func (m *mockPersonaSelector) Select(_ context.Context, _ *PipelineInput) (*minotaur.ResolvedPersona, error) {
	return m.result, m.err
}

type mockGater struct {
	result *GaterResult
	err    error
}

func (m *mockGater) ShouldProceed(_ context.Context, _ *PipelineInput, _ *maat.AssembledContext, _ *minotaur.ResolvedPersona) (*GaterResult, error) {
	return m.result, m.err
}

type mockGenerator struct {
	result *GatewayTurnResult
	err    error
}

func (m *mockGenerator) Generate(_ context.Context, _ *PipelineInput, _ *maat.AssembledContext, _ *minotaur.ResolvedPersona, _ *GaterResult) (*GatewayTurnResult, error) {
	return m.result, m.err
}

type mockValidator struct {
	result *maat.GroundingResult
	err    error
}

func (m *mockValidator) Validate(_ context.Context, _ *GatewayTurnResult, _ *maat.AssembledContext) (*maat.GroundingResult, error) {
	return m.result, m.err
}

// Tests
func TestAgentRunFullPipeline(t *testing.T) {
	a := &Agent{
		Ingester:         &mockIngester{input: &PipelineInput{TurnID: "t1", Content: "hello"}},
		Classifier:       &mockClassifier{result: intelligence.DetailedClassification{Primary: "greeting"}},
		ContextAssembler: &mockAssembler{result: &maat.AssembledContext{Blocked: false}},
		PersonaSelector:  &mockPersonaSelector{result: &minotaur.ResolvedPersona{}},
		Gater:            &mockGater{result: &GaterResult{ShouldProceed: true}},
		Generator:        &mockGenerator{result: &GatewayTurnResult{ReplyText: "Hello there!"}},
		Validator:        &mockValidator{result: &maat.GroundingResult{Valid: true}},
	}

	result, err := a.Run(context.Background(), "raw message")
	if err != nil {
		t.Fatalf("Run() error: %v", err)
	}
	if result.Input.TurnID != "t1" {
		t.Errorf("input.TurnID = %q, want %q", result.Input.TurnID, "t1")
	}
	if result.Generated.ReplyText != "Hello there!" {
		t.Errorf("generated.ReplyText = %q, want %q", result.Generated.ReplyText, "Hello there!")
	}
}

func TestAgentRunNoGenerator(t *testing.T) {
	a := &Agent{
		Ingester:   &mockIngester{input: &PipelineInput{TurnID: "t1"}},
		Classifier: &mockClassifier{result: intelligence.DetailedClassification{Primary: "test"}},
	}

	_, err := a.Run(context.Background(), "msg")
	if !errors.Is(err, ErrNoGenerator) {
		t.Errorf("expected ErrNoGenerator, got %v", err)
	}
}

func TestAgentRunCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	a := &Agent{}
	_, err := a.Run(ctx, "msg")
	if !errors.Is(err, ErrPipelineCancelled) {
		t.Errorf("expected ErrPipelineCancelled, got %v", err)
	}
}

func TestAgentRunIngestError(t *testing.T) {
	a := &Agent{
		Ingester: &mockIngester{err: errors.New("ingest failed")},
	}

	_, err := a.Run(context.Background(), "msg")
	if err == nil {
		t.Fatal("expected error from ingest")
	}
	if !strings.Contains(err.Error(), "ingest") {
		t.Errorf("error should mention ingest, got: %v", err)
	}
}

func TestAgentRunClassifyError(t *testing.T) {
	a := &Agent{
		Ingester:   &mockIngester{input: &PipelineInput{TurnID: "t1"}},
		Classifier: &mockClassifier{err: errors.New("classify failed")},
	}

	_, err := a.Run(context.Background(), "msg")
	if err == nil {
		t.Fatal("expected error from classify")
	}
	if !strings.Contains(err.Error(), "classify") {
		t.Errorf("error should mention classify, got: %v", err)
	}
}

func TestAgentRunGated(t *testing.T) {
	a := &Agent{
		Ingester:   &mockIngester{input: &PipelineInput{TurnID: "t1"}},
		Classifier: &mockClassifier{result: intelligence.DetailedClassification{Primary: "test"}},
		Gater: &mockGater{result: &GaterResult{
			ShouldProceed: false,
			Reason:        "not appropriate",
		}},
	}

	result, err := a.Run(context.Background(), "msg")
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
	a := &Agent{
		Ingester:         &mockIngester{input: &PipelineInput{TurnID: "t1"}},
		Classifier:       &mockClassifier{result: intelligence.DetailedClassification{Primary: "test"}},
		ContextAssembler: &mockAssembler{result: &maat.AssembledContext{Blocked: true}},
	}

	result, err := a.Run(context.Background(), "msg")
	if err != nil {
		t.Fatalf("Run() error: %v", err)
	}
	if !result.Blocked {
		t.Error("expected result.Blocked to be true")
	}
}

func TestAgentRunNilStepsSkipped(t *testing.T) {
	a := &Agent{
		Generator: &mockGenerator{result: &GatewayTurnResult{ReplyText: "ok"}},
	}

	result, err := a.Run(context.Background(), "msg")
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
	a := &Agent{
		Generator: &mockGenerator{result: &GatewayTurnResult{ReplyText: "ok"}},
	}

	start := time.Now()
	_, err := a.Run(context.Background(), "msg")
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("Run() error: %v", err)
	}
	if elapsed > 5*time.Second {
		t.Errorf("pipeline took too long: %v", elapsed)
	}
}

func TestAgentRunContextAssemblerError(t *testing.T) {
	a := &Agent{
		Ingester:         &mockIngester{input: &PipelineInput{TurnID: "t1"}},
		ContextAssembler: &mockAssembler{err: errors.New("assembly failed")},
	}
	_, err := a.Run(context.Background(), "test")
	if err == nil {
		t.Fatal("expected error for ContextAssembler failure")
	}
	if !strings.Contains(err.Error(), "retrieve") {
		t.Errorf("error should mention retrieve, got: %v", err)
	}
}

func TestAgentRunPersonaSelectorError(t *testing.T) {
	a := &Agent{
		Ingester:         &mockIngester{input: &PipelineInput{TurnID: "t1"}},
		Classifier:       &mockClassifier{result: intelligence.DetailedClassification{Primary: "test"}},
		ContextAssembler: &mockAssembler{result: &maat.AssembledContext{Blocked: false}},
		PersonaSelector:  &mockPersonaSelector{err: errors.New("persona failed")},
	}
	_, err := a.Run(context.Background(), "test")
	if err == nil {
		t.Fatal("expected error for PersonaSelector failure")
	}
	if !strings.Contains(err.Error(), "persona") {
		t.Errorf("error should mention persona, got: %v", err)
	}
}

func TestAgentRunGaterError(t *testing.T) {
	a := &Agent{
		Ingester:         &mockIngester{input: &PipelineInput{TurnID: "t1"}},
		Classifier:       &mockClassifier{result: intelligence.DetailedClassification{Primary: "test"}},
		ContextAssembler: &mockAssembler{result: &maat.AssembledContext{Blocked: false}},
		PersonaSelector:  &mockPersonaSelector{result: &minotaur.ResolvedPersona{}},
		Gater:            &mockGater{err: errors.New("gate failed")},
	}
	_, err := a.Run(context.Background(), "test")
	if err == nil {
		t.Fatal("expected error for Gater failure")
	}
	if !strings.Contains(err.Error(), "gate") {
		t.Errorf("error should mention gate, got: %v", err)
	}
}

func TestAgentRunGeneratorError(t *testing.T) {
	a := &Agent{
		Ingester:         &mockIngester{input: &PipelineInput{TurnID: "t1"}},
		Classifier:       &mockClassifier{result: intelligence.DetailedClassification{Primary: "test"}},
		ContextAssembler: &mockAssembler{result: &maat.AssembledContext{Blocked: false}},
		PersonaSelector:  &mockPersonaSelector{result: &minotaur.ResolvedPersona{}},
		Gater:            &mockGater{result: &GaterResult{ShouldProceed: true}},
		Generator:        &mockGenerator{err: errors.New("generate failed")},
	}
	_, err := a.Run(context.Background(), "test")
	if err == nil {
		t.Fatal("expected error for Generator failure")
	}
	if !strings.Contains(err.Error(), "generate") {
		t.Errorf("error should mention generate, got: %v", err)
	}
}

func TestAgentRunValidatorError(t *testing.T) {
	a := &Agent{
		Ingester:         &mockIngester{input: &PipelineInput{TurnID: "t1"}},
		Classifier:       &mockClassifier{result: intelligence.DetailedClassification{Primary: "test"}},
		ContextAssembler: &mockAssembler{result: &maat.AssembledContext{Blocked: false}},
		PersonaSelector:  &mockPersonaSelector{result: &minotaur.ResolvedPersona{}},
		Gater:            &mockGater{result: &GaterResult{ShouldProceed: true}},
		Generator:        &mockGenerator{result: &GatewayTurnResult{ReplyText: "ok"}},
		Validator:        &mockValidator{err: errors.New("validate failed")},
	}
	_, err := a.Run(context.Background(), "test")
	if err == nil {
		t.Fatal("expected error for Generator failure")
	}
	if !strings.Contains(err.Error(), "validate") {
		t.Errorf("error should mention validate, got: %v", err)
	}
}

func TestModularPipelineStages(t *testing.T) {
	ing := &mockIngester{input: &PipelineInput{TurnID: "m1", Content: "modular test"}}
	cls := &mockClassifier{result: intelligence.DetailedClassification{Primary: "modularCategory"}}
	asm := &mockAssembler{result: &maat.AssembledContext{Blocked: false}}
	sel := &mockPersonaSelector{result: &minotaur.ResolvedPersona{}}
	gat := &mockGater{result: &GaterResult{ShouldProceed: true}}
	gen := &mockGenerator{result: &GatewayTurnResult{ReplyText: "Modular Response"}}
	val := &mockValidator{result: &maat.GroundingResult{Valid: true}}

	pipeline := NewPipeline(
		WithStage(IngestStage(ing)),
		WithStage(ClassifyStage(cls)),
		WithStage(RetrieveStage(asm)),
		WithStage(PersonaStage(sel)),
		WithStage(GateStage(gat)),
		WithStage(GenerateStage(gen)),
		WithStage(ValidateStage(val)),
	)

	result, err := pipeline.Run(context.Background(), "raw payload")
	if err != nil {
		t.Fatalf("Pipeline.Run() failed: %v", err)
	}

	if result.Input.TurnID != "m1" {
		t.Errorf("expected input TurnID m1, got %q", result.Input.TurnID)
	}
	if result.Classification.Primary != "modularCategory" {
		t.Errorf("expected classification modularCategory, got %v", result.Classification.Primary)
	}
	if result.Persona == nil {
		t.Error("expected non-nil persona")
	}
	if result.Generated.ReplyText != "Modular Response" {
		t.Errorf("expected reply 'Modular Response', got %q", result.Generated.ReplyText)
	}
}

func TestNewAgent(t *testing.T) {
	gen := &mockGenerator{result: &GatewayTurnResult{ReplyText: "ok"}}
	a := NewAgent(
		WithGenerator(gen),
	)

	if a.Generator != gen {
		t.Error("expected generator to be set")
	}
}

func TestDefaultIntelligenceClassifierAdapter(t *testing.T) {
	input := &PipelineInput{
		TurnID:  "adapt1",
		Content: "Olá, bom dia! Gostaria de saber mais sobre ética e virtude.",
	}

	adapter := NewDefaultIntelligenceClassifier()
	res, err := adapter.Classify(context.Background(), input)
	if err != nil {
		t.Fatalf("Classify failed: %v", err)
	}

	if res.Primary == "" && len(res.Categories) == 0 {
		t.Errorf("expected scores to be populated for content")
	}
}
