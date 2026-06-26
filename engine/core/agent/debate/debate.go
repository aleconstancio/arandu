// Package debate implements the Analyst-Critic debate loop for agent reasoning.
// This package provides a structured debate mechanism where an Analyst proposes
// responses and a Critic evaluates them, iterating until consensus or max rounds.
package debate

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/aleconstancio/talos/engine/providers/llmiface"
)

// DebateConfig configures the Analyst-Critic debate loop.
type DebateConfig struct {
	AnalystPrompt      string
	CriticPrompt       string
	MaxRounds          int
	ConsensusThreshold float64
	OverallTimeout     time.Duration
	PerCallTimeout     time.Duration
	Logger             *slog.Logger
	Emitter            DebateEmitter
}

func (c *DebateConfig) withDefaults() *DebateConfig {
	if c == nil {
		return &DebateConfig{}
	}
	return c
}

// AnalystOutput is the structured output from the Analyst.
type AnalystOutput struct {
	Confidence float64 `json:"confidence"`
	Answer     string  `json:"answer"`
	Reasoning  string  `json:"reasoning"`
}

// CriticOutput is the structured output from the Critic.
type CriticOutput struct {
	Agrees     bool    `json:"agrees"`
	Confidence float64 `json:"confidence"`
	Feedback   string  `json:"feedback"`
}

// DebateResult captures the outcome of a full debate.
type DebateResult struct {
	Rounds      int
	FinalAnswer string
	Analyst     AnalystOutput
	Critic      CriticOutput
	History     []turnRecord
}

// ExportHistory returns the full debate history as a single string.
func (r *DebateResult) ExportHistory() string {
	var sb strings.Builder
	for i, turn := range r.History {
		sb.WriteString(fmt.Sprintf("## Round %d\n", i+1))
		sb.WriteString(fmt.Sprintf("**Analyst** (confidence %.0f%%):\n%s\n\n", turn.analystConfidence*100, turn.analystAnswer))
		sb.WriteString(fmt.Sprintf("**Critic** (agrees=%v, confidence %.0f%%):\n%s\n\n", turn.criticAgrees, turn.criticConfidence*100, turn.criticFeedback))
	}
	sb.WriteString(fmt.Sprintf("## Conclusion\nFinal answer (confidence %.0f%%):\n%s\n", r.Analyst.Confidence*100, r.FinalAnswer))
	return sb.String()
}

type turnRecord struct {
	analystConfidence float64
	analystAnswer     string
	criticAgrees      bool
	criticConfidence  float64
	criticFeedback    string
}

// TypedDebateResult is a generic wrapper that parses AnalystOutput into type T.
type TypedDebateResult[T any] struct {
	Round      int
	Parsed     T
	RawAnswer  string
	Critic     CriticOutput
	Turns      int
	Confidence float64
}

// DebateEventType identifies the kind of debate event.
type DebateEventType string

const (
	DebateEventAnalystTurn  DebateEventType = "analyst_turn"
	DebateEventCriticTurn   DebateEventType = "critic_turn"
	DebateEventConsensus    DebateEventType = "consensus"
	DebateEventMaxRounds    DebateEventType = "max_rounds"
	DebateEventTimeout      DebateEventType = "timeout"
	DebateEventError        DebateEventType = "error"
)

// DebateEvent is emitted during the debate loop for observability.
type DebateEvent struct {
	Type      DebateEventType
	Round     int
	Data      map[string]any
	Timestamp time.Time
}

// DebateEmitter emits debate events for observability.
type DebateEmitter interface {
	Emit(e DebateEvent)
}

// DebateEmitterFunc is a function adapter for DebateEmitter.
type DebateEmitterFunc func(DebateEvent)

// Emit implements DebateEmitter.
func (f DebateEmitterFunc) Emit(e DebateEvent) { f(e) }

// DebatePattern defines a reusable debate configuration.
type DebatePattern struct {
	Name               string
	AnalystPrompt      string
	CriticPrompt       string
	MaxRounds          int
	ConsensusThreshold float64
}

// DefaultDebatePatterns returns the built-in debate patterns.
func DefaultDebatePatterns() map[string]*DebatePattern {
	return map[string]*DebatePattern{
		"legal": {
			Name:               "legal",
			AnalystPrompt:      legalAnalystPrompt,
			CriticPrompt:       legalCriticPrompt,
			MaxRounds:          3,
			ConsensusThreshold: 0.7,
		},
		"technical": {
			Name:               "technical",
			AnalystPrompt:      technicalAnalystPrompt,
			CriticPrompt:       technicalCriticPrompt,
			MaxRounds:          5,
			ConsensusThreshold: 0.8,
		},
		"general": {
			Name:               "general",
			AnalystPrompt:      generalAnalystPrompt,
			CriticPrompt:       generalCriticPrompt,
			MaxRounds:          3,
			ConsensusThreshold: 0.6,
		},
	}
}

const (
	legalAnalystPrompt = `You are a legal analyst. Analyze the following and provide a well-reasoned answer.
Consider legal precedents, regulations, and best practices.
Respond with JSON: {"confidence": 0.0-1.0, "answer": "your answer", "reasoning": "your reasoning"}`

	legalCriticPrompt = `You are a legal critic. Evaluate the analyst's response for accuracy and completeness.
Check for legal errors, missing considerations, and risks.
Respond with JSON: {"agrees": true/false, "confidence": 0.0-1.0, "feedback": "your feedback"}`

	technicalAnalystPrompt = `You are a technical analyst. Analyze the following and provide a technical solution.
Consider architecture, implementation details, and trade-offs.
Respond with JSON: {"confidence": 0.0-1.0, "answer": "your answer", "reasoning": "your reasoning"}`

	technicalCriticPrompt = `You are a technical critic. Evaluate the analyst's technical solution.
Check for correctness, scalability, and potential issues.
Respond with JSON: {"agrees": true/false, "confidence": 0.0-1.0, "feedback": "your feedback"}`

	generalAnalystPrompt = `You are an analyst. Analyze the following and provide a well-reasoned answer.
Consider multiple perspectives and evidence.
Respond with JSON: {"confidence": 0.0-1.0, "answer": "your answer", "reasoning": "your reasoning"}`

	generalCriticPrompt = `You are a critic. Evaluate the analyst's response for accuracy and completeness.
Check for errors, biases, and missing considerations.
Respond with JSON: {"agrees": true/false, "confidence": 0.0-1.0, "feedback": "your feedback"}`
)

// LLMCaller is the interface for making LLM calls in the debate loop.
type LLMCaller interface {
	Complete(ctx context.Context, messages []llmiface.Message, stop []string, opts llmiface.RequestOptions) (llmiface.Completion, error)
}

// DebateGenerator orchestrates the Analyst-Critic debate loop.
type DebateGenerator struct {
	llm    LLMCaller
	model  string
	config *DebateConfig
}

// NewDebateGenerator creates a new DebateGenerator with the given LLM caller and config.
func NewDebateGenerator(llm LLMCaller, model string, config *DebateConfig) *DebateGenerator {
	return &DebateGenerator{
		llm:    llm,
		model:  model,
		config: config.withDefaults(),
	}
}

// NewDebateFromPattern creates a DebateGenerator from a named pattern.
func NewDebateFromPattern(llm LLMCaller, model string, patternName string) (*DebateGenerator, error) {
	patterns := DefaultDebatePatterns()
	pattern, ok := patterns[patternName]
	if !ok {
		return nil, fmt.Errorf("unknown debate pattern: %s", patternName)
	}
	return &DebateGenerator{
		llm:   llm,
		model: model,
		config: &DebateConfig{
			AnalystPrompt:      pattern.AnalystPrompt,
			CriticPrompt:       pattern.CriticPrompt,
			MaxRounds:          pattern.MaxRounds,
			ConsensusThreshold: pattern.ConsensusThreshold,
		},
	}, nil
}

// Generate runs the debate and returns the result.
func (g *DebateGenerator) Generate(
	ctx context.Context,
	input string,
	_ any, // assembledCtx placeholder for interface compatibility
	_ any, // persona placeholder for interface compatibility
	_ any, // gateResult placeholder for interface compatibility
) (*DebateResult, error) {
	return g.RunDebate(ctx, input)
}

// RunDebateTyped executes the debate and parses analyst output into type T.
func RunDebateTyped[T any](g *DebateGenerator, ctx context.Context, prompt string) (*TypedDebateResult[T], error) {
	result, err := g.RunDebate(ctx, prompt)
	if err != nil {
		return nil, err
	}
	var parsed T
	if err := json.Unmarshal([]byte(result.Analyst.Answer), &parsed); err != nil {
		return nil, fmt.Errorf("failed to parse analyst output: %w", err)
	}
	return &TypedDebateResult[T]{
		Round:      result.Rounds,
		Parsed:     parsed,
		RawAnswer:  result.Analyst.Answer,
		Critic:     result.Critic,
		Turns:      result.Rounds,
		Confidence: result.Analyst.Confidence,
	}, nil
}

// RunDebate executes the full debate loop.
func (g *DebateGenerator) RunDebate(ctx context.Context, prompt string) (*DebateResult, error) {
	config := g.config
	if config.MaxRounds <= 0 {
		config.MaxRounds = 3
	}
	if config.ConsensusThreshold <= 0 {
		config.ConsensusThreshold = 0.7
	}

	result := &DebateResult{}
	history := []turnRecord{}

	for round := 0; round < config.MaxRounds; round++ {
		// Analyst turn
		analystResp, err := g.callLLM(ctx, config.AnalystPrompt, prompt, nil)
		if err != nil {
			return nil, fmt.Errorf("analyst call failed: %w", err)
		}

		var analystOutput AnalystOutput
		if err := json.Unmarshal([]byte(analystResp), &analystOutput); err != nil {
			analystOutput = AnalystOutput{
				Confidence: 0.5,
				Answer:     analystResp,
				Reasoning:  "Failed to parse structured output",
			}
		}

		// Critic turn
		criticPrompt := fmt.Sprintf("Analyst response:\n%s\n\nOriginal question:\n%s", analystOutput.Answer, prompt)
		criticResp, err := g.callLLM(ctx, config.CriticPrompt, criticPrompt, nil)
		if err != nil {
			return nil, fmt.Errorf("critic call failed: %w", err)
		}

		var criticOutput CriticOutput
		if err := json.Unmarshal([]byte(criticResp), &criticOutput); err != nil {
			criticOutput = CriticOutput{
				Agrees:     true,
				Confidence: 0.5,
				Feedback:   "Failed to parse structured output",
			}
		}

		// Record turn
		history = append(history, turnRecord{
			analystConfidence: analystOutput.Confidence,
			analystAnswer:     analystOutput.Answer,
			criticAgrees:      criticOutput.Agrees,
			criticConfidence:  criticOutput.Confidence,
			criticFeedback:    criticOutput.Feedback,
		})

		result.Rounds = round + 1
		result.Analyst = analystOutput
		result.Critic = criticOutput
		result.History = history

		// Check for consensus
		if criticOutput.Agrees && analystOutput.Confidence >= config.ConsensusThreshold {
			result.FinalAnswer = analystOutput.Answer
			return result, nil
		}
	}

	// Max rounds reached
	result.FinalAnswer = result.Analyst.Answer
	return result, nil
}

// callLLM makes an LLM call with the given system and user prompts.
func (g *DebateGenerator) callLLM(ctx context.Context, systemPrompt, userPrompt string, history []llmiface.Message) (string, error) {
	messages := []llmiface.Message{
		{Role: "system", Content: systemPrompt},
	}
	messages = append(messages, history...)
	messages = append(messages, llmiface.Message{Role: "user", Content: userPrompt})

	opts := llmiface.RequestOptions{
		Model:            g.model,
		ResponseMimeType: "application/json",
	}

	resp, err := g.llm.Complete(ctx, messages, nil, opts)
	if err != nil {
		return "", err
	}
	return resp.Text, nil
}
