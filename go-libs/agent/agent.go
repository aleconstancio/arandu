// Package agent provides the Thoth agent orchestration pipeline.
// It defines a 7-stage pipeline (Ingest, Classify, Retrieve, PersonaSelect,
// Gate, Generate, Validate) for processing inputs through LLM interactions
// with configurable stages and metrics collection. Learning is handled
// separately via LearningDispatcher as a post-pipeline background process.
package agent

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

var (
	ErrPipelineCancelled = fmt.Errorf("agent: pipeline cancelled")
	ErrNoGenerator       = fmt.Errorf("agent: no generator configured")
)

// Agent orchestrates the full agentic intelligence pipeline.
type Agent struct {
	Ingester         Ingester
	Classifier       Classifier
	ContextAssembler ContextAssembler
	PersonaSelector  PersonaSelector
	Gater            Gater
	Generator        Generator
	Validator        Validator
	Logger           *slog.Logger
	RecallFn         RecallFunc
}

func (a *Agent) log() *slog.Logger {
	if a.Logger != nil {
		return a.Logger
	}
	return slog.Default()
}

// Run executes the full pipeline for a single turn.
func (a *Agent) Run(ctx context.Context, raw any) (*TurnResult, error) {
	startTime := time.Now()
	result := &TurnResult{}
	logger := a.log()

	select { case <-ctx.Done(): return nil, ErrPipelineCancelled; default: }

	// 1. INGEST
	if a.Ingester != nil {
		input, err := a.Ingester.Ingest(ctx, raw)
		if err != nil { return nil, fmt.Errorf("agent: ingest: %w", err) }
		result.Input = input
		logger.InfoContext(ctx, "agent: ingested", "turn_id", input.TurnID, "content_len", len(input.Content))
	}
	select { case <-ctx.Done(): return nil, ErrPipelineCancelled; default: }

	// 2. CLASSIFY
	if a.Classifier != nil {
		classification, err := a.Classifier.Classify(ctx, result.Input)
		if err != nil { return nil, fmt.Errorf("agent: classify: %w", err) }
		result.Classification = classification
		logger.DebugContext(ctx, "agent: classified", "done", true)
	}
	select { case <-ctx.Done(): return nil, ErrPipelineCancelled; default: }

	// 3. RETRIEVE
	if a.ContextAssembler != nil {
		assembled, err := a.ContextAssembler.Assemble(ctx, result.Input)
		if err != nil { return nil, fmt.Errorf("agent: retrieve: %w", err) }
		if assembled != nil && assembled.IsBlocked() {
			result.Blocked = true
			logger.WarnContext(ctx, "agent: assembly blocked")
			return result, nil
		}
		result.Assembled = assembled
	}

	// 3b. RECALL (optional — feeds stored memories into context)
	if a.RecallFn != nil && result.Input != nil {
		channelID := result.Input.ChannelID
		query := result.Input.Content
		if channelID != "" && query != "" {
			memories, err := a.RecallFn(ctx, channelID, query, 5)
			if err != nil {
				logger.WarnContext(ctx, "agent: recall failed", "error", err)
			} else if len(memories) > 0 {
				result.RecalledMemories = memories
				logger.DebugContext(ctx, "agent: recalled memories", "count", len(memories))
			}
		}
	}

	select { case <-ctx.Done(): return nil, ErrPipelineCancelled; default: }

	// 4. SELECT PERSONA
	if a.PersonaSelector != nil {
		p, err := a.PersonaSelector.Select(ctx, result.Input)
		if err != nil { return nil, fmt.Errorf("agent: persona: %w", err) }
		result.Persona = p
		logger.DebugContext(ctx, "agent: persona selected", "done", true)
	}
	select { case <-ctx.Done(): return nil, ErrPipelineCancelled; default: }

	// 5. GATE
	if a.Gater != nil {
		gateResult, err := a.Gater.ShouldProceed(ctx, result.Input, result.Assembled, result.Persona)
		if err != nil { return nil, fmt.Errorf("agent: gate: %w", err) }
		result.Gate = gateResult
		if !gateResult.ShouldProceed {
			result.Gated = true; result.GateReason = gateResult.Reason
			logger.WarnContext(ctx, "agent: gated", "reason", gateResult.Reason)
			return result, nil
		}
	}
	select { case <-ctx.Done(): return nil, ErrPipelineCancelled; default: }

	// 6. GENERATE
	if a.Generator == nil { return nil, ErrNoGenerator }
	generated, err := a.Generator.Generate(ctx, result.Input, result.Assembled, result.Persona, result.Gate)
	if err != nil { return nil, fmt.Errorf("agent: generate: %w", err) }
	result.Generated = generated
	logger.InfoContext(ctx, "agent: generated", "reply_len", len(generated.ReplyText))
	select { case <-ctx.Done(): return nil, ErrPipelineCancelled; default: }

	// 7. VALIDATE
	if a.Validator != nil {
		grounding, err := a.Validator.Validate(ctx, generated, result.Assembled)
		if err != nil { return nil, fmt.Errorf("agent: validate: %w", err) }
		result.Validation = grounding
		logger.DebugContext(ctx, "agent: validated", "valid", grounding.IsValid(), "anchors", len(grounding.Anchors()))
	}
	logger.InfoContext(ctx, "agent: run complete", "elapsed", time.Since(startTime))
	return result, nil
}

// Note on concurrency: Agent fields must not be mutated concurrently with Run.
// Run itself is safe to call from multiple goroutines once the Agent is configured.

// AgentOption configures an Agent.
type AgentOption func(*Agent)

// NewAgent creates an Agent with the given options.
// Fields not set via options default to nil (skipped in pipeline).
func NewAgent(opts ...AgentOption) *Agent {
	a := &Agent{}
	for _, opt := range opts {
		opt(a)
	}
	return a
}

// WithIngester sets the ingestion stage.
func WithIngester(i Ingester) AgentOption {
	return func(a *Agent) { a.Ingester = i }
}

// WithClassifier sets the classification stage.
func WithClassifier(c Classifier) AgentOption {
	return func(a *Agent) { a.Classifier = c }
}

// WithContextAssembler sets the context assembly stage.
func WithContextAssembler(ca ContextAssembler) AgentOption {
	return func(a *Agent) { a.ContextAssembler = ca }
}

// WithPersonaSelector sets the persona selection stage.
func WithPersonaSelector(ps PersonaSelector) AgentOption {
	return func(a *Agent) { a.PersonaSelector = ps }
}

// WithGater sets the gating stage.
func WithGater(g Gater) AgentOption {
	return func(a *Agent) { a.Gater = g }
}

// WithGenerator sets the generation stage.
func WithGenerator(g Generator) AgentOption {
	return func(a *Agent) { a.Generator = g }
}

// WithValidator sets the validation stage.
func WithValidator(v Validator) AgentOption {
	return func(a *Agent) { a.Validator = v }
}

// WithRecallFunc sets a function that retrieves relevant memories for context assembly.
// The function is called after context assembly with the channel ID and input content.
// If not set, recall is skipped.
func WithRecallFunc(fn RecallFunc) AgentOption {
	return func(a *Agent) { a.RecallFn = fn }
}
