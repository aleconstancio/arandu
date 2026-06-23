package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"time"

	"github.com/aleconstancio/talos/engine/providers/llmiface"
	"github.com/aleconstancio/talos/engine/core/context"
	"github.com/aleconstancio/talos/behavior/persona"
)

var (
	reTrailingCommaObject = regexp.MustCompile(`,\s*}`)
	reTrailingCommaArray  = regexp.MustCompile(`,\s*]`)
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
		c = &DebateConfig{}
	}
	if c.MaxRounds <= 0 {
		c.MaxRounds = 2
	}
	if c.ConsensusThreshold <= 0 {
		c.ConsensusThreshold = 0.8
	}
	if c.OverallTimeout <= 0 {
		c.OverallTimeout = 90 * time.Second
	}
	if c.PerCallTimeout <= 0 {
		c.PerCallTimeout = 30 * time.Second
	}
	if c.Logger == nil {
		c.Logger = slog.Default()
	}
	return c
}

// AnalystOutput is the structured output from the analyst agent.
type AnalystOutput struct {
	ActType          string  `json:"act_type"`
	Evidence         string  `json:"evidence"`
	ContextSufficient bool   `json:"context_sufficient"`
	Justification    string  `json:"justification"`
	Confidence       float64 `json:"confidence"`
}

// CriticOutput is the structured output from the critic agent.
type CriticOutput struct {
	Approved        bool     `json:"approved"`
	Divergences     []string `json:"divergences"`
	DetailedCritique string  `json:"detailed_critique"`
	Suggestions     string   `json:"suggestions"`
}

// DebateResult is the final output of the debate loop.
type DebateResult struct {
	AnalystOutput      AnalystOutput
	CriticOutput       CriticOutput
	Rounds             int
	ConsensusReached   bool
	ConfidenceOverride float64
	DebateHistory      []string
	Duration           time.Duration
}

// ExportHistory formats the debate as a readable markdown document.
func (r *DebateResult) ExportHistory() string {
	var sb strings.Builder
	sb.WriteString("# Debate Report\n\n")
	sb.WriteString(fmt.Sprintf("**Rounds:** %d\n", r.Rounds))
	sb.WriteString(fmt.Sprintf("**Consensus:** %t\n", r.ConsensusReached))

	confidence := r.AnalystOutput.Confidence
	if r.ConfidenceOverride > 0 {
		confidence = r.ConfidenceOverride
	}
	sb.WriteString(fmt.Sprintf("**Final Confidence:** %.2f\n", confidence))

	if r.Duration > 0 {
		sb.WriteString(fmt.Sprintf("**Duration:** %s\n", r.Duration))
	}
	sb.WriteString("\n---\n\n")

	for _, entry := range r.DebateHistory {
		sb.WriteString("- " + entry + "\n")
	}

	sb.WriteString("\n---\n\n")
	sb.WriteString("## Final Output\n\n")
	sb.WriteString(fmt.Sprintf("- **Classification:** %s\n", r.AnalystOutput.ActType))
	sb.WriteString(fmt.Sprintf("- **Evidence:** %s\n", r.AnalystOutput.Evidence))
	sb.WriteString(fmt.Sprintf("- **Context Sufficient:** %t\n", r.AnalystOutput.ContextSufficient))
	sb.WriteString(fmt.Sprintf("- **Justification:** %s\n", r.AnalystOutput.Justification))
	return sb.String()
}

// TypedDebateResult wraps DebateResult with a typed analyst output.
type TypedDebateResult[T any] struct {
	*DebateResult
	TypedOutput T
}

// --- Streaming Events ---

// DebateEventType identifies the type of debate event.
type DebateEventType string

const (
	DebateEventRoundStarted  DebateEventType = "round_started"
	DebateEventAnalystDone   DebateEventType = "analyst_done"
	DebateEventCriticDone    DebateEventType = "critic_done"
	DebateEventRoundComplete DebateEventType = "round_complete"
	DebateEventConsensus     DebateEventType = "consensus"
)

// DebateEvent is emitted during the debate loop for streaming progress.
type DebateEvent struct {
	Type     DebateEventType
	Round    int
	Analyst  *AnalystOutput
	Critic   *CriticOutput
	Duration time.Duration
}

// DebateEmitter emits debate events for streaming.
type DebateEmitter interface {
	Emit(DebateEvent)
}

// DebateEmitterFunc adapts a function to the DebateEmitter interface.
type DebateEmitterFunc func(DebateEvent)

func (f DebateEmitterFunc) Emit(e DebateEvent) { f(e) }

// --- Debate Patterns ---

// DebatePattern is a named, reusable debate configuration.
type DebatePattern struct {
	Name        string
	Description string
	Config      *DebateConfig
}

// DefaultDebatePatterns returns built-in debate patterns.
func DefaultDebatePatterns() map[string]*DebatePattern {
	return map[string]*DebatePattern{
		"analyst-critic": {
			Name:        "analyst-critic",
			Description: "Analyst produces classification, Critic audits for accuracy",
			Config: &DebateConfig{
		AnalystPrompt: `You are a Legal Analyst. Analyze the input and produce a structured classification:
1. act_type: The exact classification
2. evidence: Literal quote from the text
3. context_sufficient: Whether context is sufficient
4. justification: Legal reasoning with citations
5. confidence: Confidence score 0.0-1.0
Respond in JSON.`,
			CriticPrompt: `You are a Legal Critic. Audit the analyst's output:
1. Verify the classification matches the evidence
2. Check that citations are accurate
3. Validate the justification
Respond in JSON with: approved, divergences, detailed_critique, suggestions.`,
				MaxRounds:          2,
				ConsensusThreshold: 0.8,
			},
		},
		"socratic": {
			Name:        "socratic",
			Description: "Analyst proposes, Critic challenges with questions",
			Config: &DebateConfig{
			AnalystPrompt: `You are a critical thinker. Analyze the input and propose your interpretation.
Respond in JSON with: act_type, evidence, context_sufficient, justification, confidence.`,
			CriticPrompt: `You are a Socratic questioner. Challenge the analyst's reasoning:
1. Ask probing questions about weak points
2. Identify assumptions not supported by evidence
3. Push for deeper justification
Respond in JSON with: approved, divergences, detailed_critique, suggestions.`,
				MaxRounds:          3,
				ConsensusThreshold: 0.7,
			},
		},
		"brainstorm": {
			Name:        "brainstorm",
			Description: "Creative generation reviewed by feasibility check",
			Config: &DebateConfig{
			AnalystPrompt: `You are a creative generator. Analyze the input and produce creative alternatives.
Respond in JSON with: act_type, evidence, context_sufficient, justification, confidence.`,
			CriticPrompt: `You are a feasibility reviewer. Evaluate the analyst's creative output:
1. Check if suggestions are practical
2. Identify risks or issues
3. Suggest refinements
Respond in JSON with: approved, divergences, detailed_critique, suggestions.`,
				MaxRounds:          2,
				ConsensusThreshold: 0.6,
			},
		},
	}
}

// --- LLMCaller Interface ---

// LLMCaller is the interface for making LLM chat calls.
type LLMCaller interface {
	Complete(ctx context.Context, messages []llmiface.Message, stop []string, opts llmiface.RequestOptions) (llmiface.Completion, error)
}

// --- DebateGenerator ---

// DebateGenerator implements the Generator interface using an Analyst-Critic debate loop.
type DebateGenerator struct {
	llm    LLMCaller
	config *DebateConfig
	model  string
}

// NewDebateGenerator creates a new debate generator.
func NewDebateGenerator(llm LLMCaller, model string, config *DebateConfig) *DebateGenerator {
	return &DebateGenerator{
		llm:    llm,
		config: config.withDefaults(),
		model:  model,
	}
}

// NewDebateFromPattern creates a debate generator from a named pattern.
func NewDebateFromPattern(llm LLMCaller, model string, patternName string) (*DebateGenerator, error) {
	patterns := DefaultDebatePatterns()
	pattern, ok := patterns[patternName]
	if !ok {
		return nil, fmt.Errorf("unknown debate pattern: %q", patternName)
	}
	return NewDebateGenerator(llm, model, pattern.Config), nil
}

// Generate implements the Generator interface.
func (g *DebateGenerator) Generate(
	ctx context.Context,
	input *PipelineInput,
	assembledCtx *maat.AssembledContext,
	p *minotaur.ResolvedPersona,
	gateResult *GaterResult,
) (*GatewayTurnResult, error) {
	if input == nil {
		return nil, fmt.Errorf("debate generator: input is required")
	}

	prompt := input.Content
	if assembledCtx != nil && assembledCtx.Prompt != "" {
		prompt = assembledCtx.Prompt
	}

	result, err := g.RunDebate(ctx, prompt)
	if err != nil {
		return nil, fmt.Errorf("debate generator: %w", err)
	}

	replyText := result.ExportHistory()

	return &GatewayTurnResult{
		ReplyText: replyText,
		LLMCompletion: llmiface.Completion{
			Text: replyText,
		},
	}, nil
}

// RunDebateTyped executes the debate and parses analyst output into type T.
func RunDebateTyped[T any](g *DebateGenerator, ctx context.Context, prompt string) (*TypedDebateResult[T], error) {
	result, err := g.RunDebate(ctx, prompt)
	if err != nil {
		return nil, err
	}

	// Re-parse analyst output as raw JSON, then into T
	analystJSON, _ := json.Marshal(result.AnalystOutput)
	var typedOutput T
	if err := json.Unmarshal(analystJSON, &typedOutput); err != nil {
		return nil, fmt.Errorf("typed debate: failed to unmarshal analyst output: %w", err)
	}

	return &TypedDebateResult[T]{
		DebateResult: result,
		TypedOutput:  typedOutput,
	}, nil
}

// RunDebate executes the Analyst-Critic debate loop.
func (g *DebateGenerator) RunDebate(ctx context.Context, prompt string) (*DebateResult, error) {
	cfg := g.config
	startTime := time.Now()

	debateCtx, debateCancel := context.WithTimeout(ctx, cfg.OverallTimeout)
	defer debateCancel()

	if cfg.Emitter != nil {
		cfg.Emitter.Emit(DebateEvent{Type: DebateEventRoundStarted, Round: 1})
	}

	var analystHistory []llmiface.Message
	analystHistory = append(analystHistory, llmiface.Message{
		Role:    "system",
		Content: cfg.AnalystPrompt,
	})
	analystHistory = append(analystHistory, llmiface.Message{
		Role:    "user",
		Content: prompt,
	})

	var finalAnalyst AnalystOutput
	var finalCritic CriticOutput
	debateHistory := []string{}

	for round := 1; round <= cfg.MaxRounds; round++ {
		// 1. Run Analyst
		analystStart := time.Now()
		analystCtx, analystCancel := context.WithTimeout(debateCtx, cfg.PerCallTimeout)
		analystResp, err := g.llm.Complete(analystCtx, analystHistory, nil, llmiface.RequestOptions{
			Model:            g.model,
			Temperature:      float64Ptr(0.1),
			ResponseMimeType: "application/json",
		})
		analystCancel()
		if err != nil {
			return nil, fmt.Errorf("debate round %d: analyst failure: %w", round, err)
		}

		analystText := analystResp.Text
		if err := parseJSON(analystText, &finalAnalyst); err != nil {
			return nil, fmt.Errorf("debate round %d: analyst unmarshal failed: %w (raw: %s)", round, err, analystText)
		}

		analystHistory = append(analystHistory, llmiface.Message{
			Role:    "assistant",
			Content: analystText,
		})
		debateHistory = append(debateHistory, fmt.Sprintf("[Analyst - Round %d] Type: %s, Evidence: %q, Confidence: %.2f",
			round, finalAnalyst.ActType, finalAnalyst.Evidence, finalAnalyst.Confidence))

		if cfg.Emitter != nil {
			a := finalAnalyst
			cfg.Emitter.Emit(DebateEvent{Type: DebateEventAnalystDone, Round: round, Analyst: &a, Duration: time.Since(analystStart)})
		}

		// 2. Run Critic
		criticStart := time.Now()
		criticPrompt := fmt.Sprintf("Context:\n%s\n\nAnalyst Output:\n%s", prompt, analystText)
		criticMessages := []llmiface.Message{
			{Role: "system", Content: cfg.CriticPrompt},
			{Role: "user", Content: criticPrompt},
		}

		criticCtx, criticCancel := context.WithTimeout(debateCtx, cfg.PerCallTimeout)
		criticResp, err := g.llm.Complete(criticCtx, criticMessages, nil, llmiface.RequestOptions{
			Model:            g.model,
			Temperature:      float64Ptr(0.1),
			ResponseMimeType: "application/json",
		})
		criticCancel()
		if err != nil {
			return nil, fmt.Errorf("debate round %d: critic failure: %w", round, err)
		}

		criticText := criticResp.Text
		if err := parseJSON(criticText, &finalCritic); err != nil {
			return nil, fmt.Errorf("debate round %d: critic unmarshal failed: %w (raw: %s)", round, err, criticText)
		}

		debateHistory = append(debateHistory, fmt.Sprintf("[Critic - Round %d] Approved: %t, Divergences: %v",
			round, finalCritic.Approved, finalCritic.Divergences))

		if cfg.Emitter != nil {
			c := finalCritic
			cfg.Emitter.Emit(DebateEvent{Type: DebateEventCriticDone, Round: round, Critic: &c, Duration: time.Since(criticStart)})
		}

		// Check consensus
		if finalCritic.Approved && finalAnalyst.Confidence >= cfg.ConsensusThreshold {
			if cfg.Emitter != nil {
				cfg.Emitter.Emit(DebateEvent{Type: DebateEventConsensus, Round: round})
			}
			return &DebateResult{
				AnalystOutput:  finalAnalyst,
				CriticOutput:   finalCritic,
				Rounds:         round,
				ConsensusReached: true,
				DebateHistory:  debateHistory,
				Duration:       time.Since(startTime),
			}, nil
		}

		if cfg.Emitter != nil {
			cfg.Emitter.Emit(DebateEvent{Type: DebateEventRoundComplete, Round: round})
		}

		// Prepare feedback for next round
		if round < cfg.MaxRounds {
			var feedback string
			if finalCritic.Approved {
				feedback = fmt.Sprintf("The critic APPROVED your analysis, but confidence was low (%.2f). Please revise to justify confidence >= %.2f.",
					finalAnalyst.Confidence, cfg.ConsensusThreshold)
			} else {
				feedback = fmt.Sprintf("The critic REJECTED your analysis. Revise these divergences:\n%s\n\nDetailed criticism:\n%s\n\nSuggestions:\n%s",
					strings.Join(finalCritic.Divergences, ", "),
					finalCritic.DetailedCritique,
					finalCritic.Suggestions)
			}
			analystHistory = append(analystHistory, llmiface.Message{
				Role:    "user",
				Content: feedback,
			})
		}
	}

	// No consensus
	confidence := finalAnalyst.Confidence
	if !finalCritic.Approved || confidence < cfg.ConsensusThreshold {
		confidence = 0.5
		debateHistory = append(debateHistory, "DEBATE DIVERGENT: Consensus not reached. Routed to human triage.")
	}

	return &DebateResult{
		AnalystOutput:      finalAnalyst,
		CriticOutput:       finalCritic,
		Rounds:             cfg.MaxRounds,
		ConsensusReached:   false,
		ConfidenceOverride: confidence,
		DebateHistory:      debateHistory,
		Duration:           time.Since(startTime),
	}, nil
}

// parseJSON attempts to parse JSON from LLM output.
func parseJSON(s string, v any) error {
	cleaned := cleanLLMJSON(s)
	if err := json.Unmarshal([]byte(cleaned), v); err != nil {
		return fmt.Errorf("json parse failed: %w", err)
	}
	return nil
}

// cleanLLMJSON cleans LLM JSON output.
func cleanLLMJSON(s string) string {
	cleaned := strings.TrimSpace(s)

	if strings.HasPrefix(cleaned, "```json") {
		cleaned = strings.TrimPrefix(cleaned, "```json")
		cleaned = strings.TrimSuffix(cleaned, "```")
	} else if strings.HasPrefix(cleaned, "```") {
		cleaned = strings.TrimPrefix(cleaned, "```")
		cleaned = strings.TrimSuffix(cleaned, "```")
	}
	cleaned = strings.TrimSpace(cleaned)

	if leftBrace := strings.Index(cleaned, "{"); leftBrace != -1 {
		if rightBrace := strings.LastIndex(cleaned, "}"); rightBrace > leftBrace {
			cleaned = cleaned[leftBrace : rightBrace+1]
		}
	} else if leftBracket := strings.Index(cleaned, "["); leftBracket != -1 {
		if rightBracket := strings.LastIndex(cleaned, "]"); rightBracket > leftBracket {
			cleaned = cleaned[leftBracket : rightBracket+1]
		}
	}

	cleaned = reTrailingCommaObject.ReplaceAllString(cleaned, "}")
	cleaned = reTrailingCommaArray.ReplaceAllString(cleaned, "]")

	return strings.TrimSpace(cleaned)
}

func float64Ptr(f float64) *float64 { return &f }

var _ Generator = (*DebateGenerator)(nil)
