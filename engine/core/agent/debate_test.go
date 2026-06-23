package agent

import (
	"context"
	"strings"
	"testing"

	"github.com/aleconstancio/talos/engine/providers/llmiface"
	"github.com/aleconstancio/talos/engine/core/agent/llmutil"
	"github.com/aleconstancio/talos/engine/core/context"
)

// mockLLMCaller is a test double that returns predefined completions.
type mockLLMCaller struct {
	completions []llmiface.Completion
	index       int
}

func (m *mockLLMCaller) Complete(_ context.Context, _ []llmiface.Message, _ []string, _ llmiface.RequestOptions) (llmiface.Completion, error) {
	if m.index >= len(m.completions) {
		return llmiface.Completion{}, nil
	}
	resp := m.completions[m.index]
	m.index++
	return resp, nil
}

func TestDebateGenerator_ConsensusReached(t *testing.T) {
	mock := &mockLLMCaller{
		completions: []llmiface.Completion{
			{Text: `{"act_type":"Réplica","evidence":"Manifeste-se sobre a contestação","context_sufficient":true,"justification":"Art. 350 CPC","confidence":0.9}`},
			{Text: `{"approved":true,"divergences":[],"detailed_critique":"Análise correta","suggestions":""}`},
		},
	}

	gen := NewDebateGenerator(mock, "test-model", &DebateConfig{
		AnalystPrompt:      "You are a legal analyst.",
		CriticPrompt:       "You are a legal critic.",
		MaxRounds:          2,
		ConsensusThreshold: 0.8,
	})

	result, err := gen.RunDebate(context.Background(), "Test publication text")
	if err != nil {
		t.Fatalf("RunDebate() error: %v", err)
	}

	if !result.ConsensusReached {
		t.Error("expected consensus to be reached")
	}
	if result.Rounds != 1 {
		t.Errorf("rounds: got %d, want 1", result.Rounds)
	}
	if result.AnalystOutput.ActType != "Réplica" {
		t.Errorf("act_type: got %q, want Réplica", result.AnalystOutput.ActType)
	}
}

func TestDebateGenerator_CriticRejectsFirstRound(t *testing.T) {
	mock := &mockLLMCaller{
		completions: []llmiface.Completion{
			{Text: `{"act_type":"Emenda à Inicial","evidence":"Corrija a inicial","context_sufficient":true,"justification":"Art. 321 CPC","confidence":0.7}`},
			{Text: `{"approved":false,"divergences":["act_type"],"detailed_critique":"Wrong classification","suggestions":"Consider Réplica"}`},
			{Text: `{"act_type":"Réplica","evidence":"Manifeste-se sobre a contestação","context_sufficient":true,"justification":"Art. 350 CPC","confidence":0.85}`},
			{Text: `{"approved":true,"divergences":[],"detailed_critique":"Corrected","suggestions":""}`},
		},
	}

	gen := NewDebateGenerator(mock, "test-model", &DebateConfig{
		AnalystPrompt:      "You are a legal analyst.",
		CriticPrompt:       "You are a legal critic.",
		MaxRounds:          2,
		ConsensusThreshold: 0.8,
	})

	result, err := gen.RunDebate(context.Background(), "Test publication text")
	if err != nil {
		t.Fatalf("RunDebate() error: %v", err)
	}

	if !result.ConsensusReached {
		t.Error("expected consensus after second round")
	}
	if result.Rounds != 2 {
		t.Errorf("rounds: got %d, want 2", result.Rounds)
	}
	if result.AnalystOutput.ActType != "Réplica" {
		t.Errorf("act_type: got %q, want Réplica", result.AnalystOutput.ActType)
	}
}

func TestDebateGenerator_NoConsensus(t *testing.T) {
	mock := &mockLLMCaller{
		completions: []llmiface.Completion{
			{Text: `{"act_type":"Réplica","evidence":"text","context_sufficient":true,"justification":"reason","confidence":0.6}`},
			{Text: `{"approved":false,"divergences":["act_type"],"detailed_critique":"wrong","suggestions":"fix"}`},
			{Text: `{"act_type":"Réplica","evidence":"text","context_sufficient":true,"justification":"reason","confidence":0.7}`},
			{Text: `{"approved":false,"divergences":["act_type"],"detailed_critique":"still wrong","suggestions":"try again"}`},
		},
	}

	gen := NewDebateGenerator(mock, "test-model", &DebateConfig{
		AnalystPrompt:      "You are a legal analyst.",
		CriticPrompt:       "You are a legal critic.",
		MaxRounds:          2,
		ConsensusThreshold: 0.8,
	})

	result, err := gen.RunDebate(context.Background(), "Test")
	if err != nil {
		t.Fatalf("RunDebate() error: %v", err)
	}

	if result.ConsensusReached {
		t.Error("expected no consensus")
	}
	if result.ConfidenceOverride != 0.5 {
		t.Errorf("confidence override: got %f, want 0.5", result.ConfidenceOverride)
	}
}

func TestDebateGenerator_GeneratorInterface(t *testing.T) {
	mock := &mockLLMCaller{
		completions: []llmiface.Completion{
			{Text: `{"act_type":"Réplica","evidence":"text","context_sufficient":true,"justification":"Art. 350","confidence":0.9}`},
			{Text: `{"approved":true,"divergences":[],"detailed_critique":"ok","suggestions":""}`},
		},
	}

	gen := NewDebateGenerator(mock, "test-model", &DebateConfig{
		AnalystPrompt: "Analyst",
		CriticPrompt:  "Critic",
	})

	result, err := gen.Generate(
		context.Background(),
		&PipelineInput{Content: "Test input"},
		&maat.AssembledContext{Prompt: "Assembled prompt"},
		nil,
		nil,
	)
	if err != nil {
		t.Fatalf("Generate() error: %v", err)
	}
	if result == nil {
		t.Fatal("expected non-nil result")
	}
	if result.ReplyText == "" {
		t.Error("expected non-empty reply text")
	}
}

func TestDebateGenerator_NilInput(t *testing.T) {
	mock := &mockLLMCaller{}
	gen := NewDebateGenerator(mock, "test-model", nil)

	_, err := gen.Generate(context.Background(), nil, nil, nil, nil)
	if err == nil {
		t.Fatal("expected error for nil input")
	}
}

func TestCleanLLMJSON(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "plain json",
			input: `{"key": "value"}`,
			want:  `{"key": "value"}`,
		},
		{
			name:  "markdown wrapped",
			input: "```json\n{\"key\": \"value\"}\n```",
			want:  `{"key": "value"}`,
		},
		{
			name:  "trailing comma",
			input: `{"key": "value",}`,
			want:  `{"key": "value"}`,
		},
		{
			name:  "json in text",
			input: `Here is the result: {"key": "value"} hope this helps`,
			want:  `{"key": "value"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := llmutil.CleanLLMJSON(tt.input)
			if got != tt.want {
				t.Errorf("CleanLLMJSON() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDebateResult_ExportHistory(t *testing.T) {
	result := &DebateResult{
		AnalystOutput: AnalystOutput{
			ActType:           "Réplica",
			Evidence:          "Manifeste-se sobre a contestação",
			ContextSufficient: true,
			Justification:     "Art. 350 CPC",
			Confidence:        0.9,
		},
		CriticOutput: CriticOutput{
			Approved:         true,
			Divergences:      []string{},
			DetailedCritique: "Análise correta",
		},
		Rounds:           1,
		ConsensusReached: true,
		DebateHistory:    []string{"[Analyst - Round 1] Type: Réplica", "[Critic - Round 1] Approved: true"},
	}

	history := result.ExportHistory()
	if history == "" {
		t.Fatal("expected non-empty history")
	}
	if !strings.Contains(history, "Réplica") {
		t.Error("expected history to contain classification")
	}
	if !strings.Contains(history, "Consensus") {
		t.Error("expected history to contain consensus")
	}
}

func TestNewDebateFromPattern(t *testing.T) {
	mock := &mockLLMCaller{
		completions: []llmiface.Completion{
			{Text: `{"act_type":"Test","evidence":"text","context_sufficient":true,"justification":"reason","confidence":0.9}`},
			{Text: `{"approved":true,"divergences":[],"detailed_critique":"ok","suggestions":""}`},
		},
	}

	gen, err := NewDebateFromPattern(mock, "test-model", "analyst-critic")
	if err != nil {
		t.Fatalf("NewDebateFromPattern() error: %v", err)
	}
	if gen.config.AnalystPrompt == "" {
		t.Error("expected analyst prompt from pattern")
	}
	if gen.config.CriticPrompt == "" {
		t.Error("expected critic prompt from pattern")
	}
}

func TestNewDebateFromPattern_Unknown(t *testing.T) {
	mock := &mockLLMCaller{}
	_, err := NewDebateFromPattern(mock, "test-model", "nonexistent")
	if err == nil {
		t.Fatal("expected error for unknown pattern")
	}
}

func TestDebateGenerator_Em(t *testing.T) {
	var events []DebateEvent
	mock := &mockLLMCaller{
		completions: []llmiface.Completion{
			{Text: `{"act_type":"Réplica","evidence":"text","context_sufficient":true,"justification":"Art. 350","confidence":0.9}`},
			{Text: `{"approved":true,"divergences":[],"detailed_critique":"ok","suggestions":""}`},
		},
	}

	gen := NewDebateGenerator(mock, "test-model", &DebateConfig{
		AnalystPrompt: "Analyst",
		CriticPrompt:  "Critic",
		Emitter: DebateEmitterFunc(func(e DebateEvent) {
			events = append(events, e)
		}),
	})

	_, err := gen.RunDebate(context.Background(), "Test")
	if err != nil {
		t.Fatalf("RunDebate() error: %v", err)
	}

	if len(events) < 3 {
		t.Errorf("expected at least 3 events, got %d", len(events))
	}
	// Check event types
	foundAnalyst := false
	for _, e := range events {
		if e.Type == DebateEventAnalystDone {
			foundAnalyst = true
			if e.Analyst == nil {
				t.Error("expected non-nil analyst in analyst_done event")
			}
		}
	}
	if !foundAnalyst {
		t.Error("expected analyst_done event")
	}
}

func TestTypedDebateResult(t *testing.T) {
	type CustomOutput struct {
		ActType   string  `json:"act_type"`
		Confidence float64 `json:"confidence"`
	}

	mock := &mockLLMCaller{
		completions: []llmiface.Completion{
			{Text: `{"act_type":"Réplica","evidence":"text","context_sufficient":true,"justification":"reason","confidence":0.9}`},
			{Text: `{"approved":true,"divergences":[],"detailed_critique":"ok","suggestions":""}`},
		},
	}

	gen := NewDebateGenerator(mock, "test-model", nil)
	result, err := RunDebateTyped[CustomOutput](gen, context.Background(), "Test")
	if err != nil {
		t.Fatalf("RunDebateTyped() error: %v", err)
	}

	if result.TypedOutput.ActType != "Réplica" {
		t.Errorf("typed act_type: got %q, want Réplica", result.TypedOutput.ActType)
	}
	if result.TypedOutput.Confidence != 0.9 {
		t.Errorf("typed confidence: got %f, want 0.9", result.TypedOutput.Confidence)
	}
}

func TestDefaultDebatePatterns(t *testing.T) {
	patterns := DefaultDebatePatterns()
	if len(patterns) < 3 {
		t.Errorf("expected at least 3 patterns, got %d", len(patterns))
	}

	for name, pattern := range patterns {
		if pattern.Name == "" {
			t.Errorf("pattern %q has empty name", name)
		}
		if pattern.Config == nil {
			t.Errorf("pattern %q has nil config", name)
		}
	}
}
