package agent

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

// Mock implementations using any (no intelligence/persona deps)
type mockIngester struct {
	input *PipelineInput
	err   error
}

func (m *mockIngester) Ingest(_ context.Context, _ any) (*PipelineInput, error) {
	return m.input, m.err
}

type mockClassifier struct {
	result any
	err    error
}

func (m *mockClassifier) Classify(_ context.Context, _ *PipelineInput) (any, error) {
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
	result any
	err    error
}

func (m *mockPersonaSelector) Select(_ context.Context, _ *PipelineInput) (any, error) {
	return m.result, m.err
}

type mockGater struct {
	result *GaterResult
	err    error
}

func (m *mockGater) ShouldProceed(_ context.Context, _ *PipelineInput, _ AssembledContext, _ any) (*GaterResult, error) {
	return m.result, m.err
}

type mockGenerator struct {
	result *GatewayTurnResult
	err    error
}

func (m *mockGenerator) Generate(_ context.Context, _ *PipelineInput, _ AssembledContext, _ any, _ *GaterResult) (*GatewayTurnResult, error) {
	return m.result, m.err
}

type mockValidator struct {
	result GroundingResult
	err    error
}

func (m *mockValidator) Validate(_ context.Context, _ *GatewayTurnResult, _ AssembledContext) (GroundingResult, error) {
	return m.result, m.err
}

// Mock context types
type mockAssembledContext struct {
	blocked bool
}

func (m *mockAssembledContext) IsBlocked() bool { return m.blocked }

// Tests
func TestAgentRunFullPipeline(t *testing.T) {
	agent := &Agent{
		Ingester:         &mockIngester{input: &PipelineInput{TurnID: "t1", Content: "hello"}},
		Classifier:       &mockClassifier{result: "greeting"},
		ContextAssembler: &mockAssembler{result: &mockAssembledContext{blocked: false}},
		PersonaSelector:  &mockPersonaSelector{result: "thoth"},
		Gater:            &mockGater{result: &GaterResult{ShouldProceed: true}},
		Generator:        &mockGenerator{result: &GatewayTurnResult{ReplyText: "Hello there!"}},
		Validator:        &mockValidator{result: &noOpGroundingResult{}},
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
}

func TestAgentRunNoGenerator(t *testing.T) {
	agent := &Agent{
		Ingester:   &mockIngester{input: &PipelineInput{TurnID: "t1"}},
		Classifier: &mockClassifier{result: "test"},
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
	if !strings.Contains(err.Error(), "ingest") {
		t.Errorf("error should mention ingest, got: %v", err)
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
	if !strings.Contains(err.Error(), "classify") {
		t.Errorf("error should mention classify, got: %v", err)
	}
}

func TestAgentRunGated(t *testing.T) {
	agent := &Agent{
		Ingester:   &mockIngester{input: &PipelineInput{TurnID: "t1"}},
		Classifier: &mockClassifier{result: "test"},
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
		Classifier:       &mockClassifier{result: "test"},
		ContextAssembler: &mockAssembler{result: &mockAssembledContext{blocked: true}},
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
		Classifier:       &mockClassifier{result: "test"},
		ContextAssembler: &mockAssembler{result: &mockAssembledContext{blocked: false}},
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
		Classifier:       &mockClassifier{result: "test"},
		ContextAssembler: &mockAssembler{result: &mockAssembledContext{blocked: false}},
		PersonaSelector:  &mockPersonaSelector{result: "thoth"},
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
		Classifier:       &mockClassifier{result: "test"},
		ContextAssembler: &mockAssembler{result: &mockAssembledContext{blocked: false}},
		PersonaSelector:  &mockPersonaSelector{result: "thoth"},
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
		Classifier:       &mockClassifier{result: "test"},
		ContextAssembler: &mockAssembler{result: &mockAssembledContext{blocked: false}},
		PersonaSelector:  &mockPersonaSelector{result: "thoth"},
		Gater:            &mockGater{result: &GaterResult{ShouldProceed: true}},
		Generator:        &mockGenerator{result: &GatewayTurnResult{ReplyText: "ok"}},
		Validator:        &mockValidator{err: errors.New("validate failed")},
	}
	_, err := a.Run(context.Background(), "test")
	if err == nil {
		t.Fatal("expected error for Validator failure")
	}
	if !strings.Contains(err.Error(), "validate") {
		t.Errorf("error should mention validate, got: %v", err)
	}
}

func TestModularPipelineStages(t *testing.T) {
	ing := &mockIngester{input: &PipelineInput{TurnID: "m1", Content: "modular test"}}
	cls := &mockClassifier{result: "modularCategory"}
	asm := &mockAssembler{result: &mockAssembledContext{blocked: false}}
	sel := &mockPersonaSelector{result: "modularPersona"}
	gat := &mockGater{result: &GaterResult{ShouldProceed: true}}
	gen := &mockGenerator{result: &GatewayTurnResult{ReplyText: "Modular Response"}}
	val := &mockValidator{result: &noOpGroundingResult{}}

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
	if result.Classification != "modularCategory" {
		t.Errorf("expected classification modularCategory, got %v", result.Classification)
	}
	if result.Persona != "modularPersona" {
		t.Errorf("expected persona modularPersona, got %v", result.Persona)
	}
	if result.Generated.ReplyText != "Modular Response" {
		t.Errorf("expected reply 'Modular Response', got %q", result.Generated.ReplyText)
	}
}

func TestAgentRunWithRecall(t *testing.T) {
	var capturedQuery string
	var capturedLimit int
	recallFn := func(_ context.Context, channelID, query string, limit int) ([]string, error) {
		capturedQuery = query
		capturedLimit = limit
		return []string{"memory1", "memory2"}, nil
	}

	agent := &Agent{
		Ingester:         &mockIngester{input: &PipelineInput{TurnID: "t1", Content: "test query", ChannelID: "ch1"}},
		Classifier:       &mockClassifier{result: "test"},
		ContextAssembler: &mockAssembler{result: &mockAssembledContext{blocked: false}},
		PersonaSelector:  &mockPersonaSelector{result: "thoth"},
		Gater:            &mockGater{result: &GaterResult{ShouldProceed: true}},
		Generator:        &mockGenerator{result: &GatewayTurnResult{ReplyText: "ok"}},
		Validator:        &mockValidator{result: &noOpGroundingResult{}},
		RecallFn:         recallFn,
	}

	result, err := agent.Run(context.Background(), "msg")
	if err != nil {
		t.Fatalf("Run() error: %v", err)
	}
	if capturedQuery != "test query" {
		t.Errorf("recall query = %q, want %q", capturedQuery, "test query")
	}
	if capturedLimit != 5 {
		t.Errorf("recall limit = %d, want 5", capturedLimit)
	}
	if len(result.RecalledMemories) != 2 {
		t.Fatalf("expected 2 recalled memories, got %d", len(result.RecalledMemories))
	}
	if result.RecalledMemories[0] != "memory1" {
		t.Errorf("recalled memory[0] = %q, want %q", result.RecalledMemories[0], "memory1")
	}
	if result.RecalledMemories[1] != "memory2" {
		t.Errorf("recalled memory[1] = %q, want %q", result.RecalledMemories[1], "memory2")
	}
}

func TestAgentRunWithRecallError(t *testing.T) {
	recallFn := func(_ context.Context, _, _ string, _ int) ([]string, error) {
		return nil, errors.New("recall failed")
	}

	agent := &Agent{
		Ingester:         &mockIngester{input: &PipelineInput{TurnID: "t1", Content: "q", ChannelID: "ch1"}},
		ContextAssembler: &mockAssembler{result: &mockAssembledContext{blocked: false}},
		Generator:        &mockGenerator{result: &GatewayTurnResult{ReplyText: "ok"}},
		RecallFn:         recallFn,
	}

	result, err := agent.Run(context.Background(), "msg")
	if err != nil {
		t.Fatalf("Run() error: %v", err)
	}
	if result.RecalledMemories != nil {
		t.Error("expected nil recalled memories on error")
	}
}

func TestAgentRunWithoutRecall(t *testing.T) {
	agent := &Agent{
		Ingester:         &mockIngester{input: &PipelineInput{TurnID: "t1", Content: "q"}},
		ContextAssembler: &mockAssembler{result: &mockAssembledContext{blocked: false}},
		Generator:        &mockGenerator{result: &GatewayTurnResult{ReplyText: "ok"}},
	}

	result, err := agent.Run(context.Background(), "msg")
	if err != nil {
		t.Fatalf("Run() error: %v", err)
	}
	if result.RecalledMemories != nil {
		t.Error("expected nil recalled memories when no RecallFn set")
	}
}

func TestAgentRunRecallSkippedForEmptyChannel(t *testing.T) {
	var called bool
	recallFn := func(_ context.Context, _, _ string, _ int) ([]string, error) {
		called = true
		return []string{"mem"}, nil
	}

	agent := &Agent{
		Ingester:         &mockIngester{input: &PipelineInput{TurnID: "t1", Content: "q", ChannelID: ""}},
		ContextAssembler: &mockAssembler{result: &mockAssembledContext{blocked: false}},
		Generator:        &mockGenerator{result: &GatewayTurnResult{ReplyText: "ok"}},
		RecallFn:         recallFn,
	}

	result, err := agent.Run(context.Background(), "msg")
	if err != nil {
		t.Fatalf("Run() error: %v", err)
	}
	if called {
		t.Error("recall should not be called when channelID is empty")
	}
	if result.RecalledMemories != nil {
		t.Error("expected nil recalled memories when channel is empty")
	}
}

func TestAgentRunRecallSkippedForEmptyContent(t *testing.T) {
	var called bool
	recallFn := func(_ context.Context, _, _ string, _ int) ([]string, error) {
		called = true
		return []string{"mem"}, nil
	}

	agent := &Agent{
		Ingester:         &mockIngester{input: &PipelineInput{TurnID: "t1", Content: "", ChannelID: "ch1"}},
		ContextAssembler: &mockAssembler{result: &mockAssembledContext{blocked: false}},
		Generator:        &mockGenerator{result: &GatewayTurnResult{ReplyText: "ok"}},
		RecallFn:         recallFn,
	}

	result, err := agent.Run(context.Background(), "msg")
	if err != nil {
		t.Fatalf("Run() error: %v", err)
	}
	if called {
		t.Error("recall should not be called when content is empty")
	}
	if result.RecalledMemories != nil {
		t.Error("expected nil recalled memories when content is empty")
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

	classification, ok := res.(interface{ ScoreStrings() map[string]int })
	if !ok {
		t.Fatalf("expected classification result to support ScoreStrings(), got %T", res)
	}

	scores := classification.ScoreStrings()
	if len(scores) == 0 {
		t.Errorf("expected scores to be populated for content")
	}
}

