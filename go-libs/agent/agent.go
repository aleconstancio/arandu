// Package agent provides the Thoth agent orchestration pipeline.
// It defines an 8-stage pipeline (Ingest, Classify, Retrieve, PersonaSelect,
// Gate, Generate, Validate, Learn) for processing inputs through LLM interactions
// with configurable stages and metrics collection.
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
	Learner          Learner
	Logger           *slog.Logger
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
	select { case <-ctx.Done(): return nil, ErrPipelineCancelled; default: }

	// 8. LEARN
	if a.Learner != nil {
		learning, err := a.Learner.Learn(ctx, result.Input, generated, result.Validation)
		if err != nil { return nil, fmt.Errorf("agent: learn: %w", err) }
		result.Learning = learning

		// Process any memory ops from the learning result
		if learning != nil && len(learning.MemoryOps) > 0 {
			logger.DebugContext(ctx, "agent: memory ops pending", "count", len(learning.MemoryOps))
		}
	}

	logger.InfoContext(ctx, "agent: run complete", "elapsed", time.Since(startTime))
	return result, nil
}

// Note on concurrency: Agent fields must not be mutated concurrently with Run.
// Run itself is safe to call from multiple goroutines once the Agent is configured.
