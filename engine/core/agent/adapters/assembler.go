package adapters

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/urupedev/arandu/v2/domain"
	"github.com/urupedev/arandu/v2/engine/core/agent"
	"github.com/urupedev/arandu/v2/engine/core/compliance"
	"github.com/urupedev/arandu/v2/engine/core/prompt"
)

// PromptAssembler wraps prompt.Engine to assemble budgeted, grounded context.
type PromptAssembler struct {
	Engine             *prompt.Engine
	Blueprint          prompt.Blueprint
	MemStore           domain.MemoryProvider
	Logger             *slog.Logger
	ModelContextWindow int
	ResponseReserve    int
	ExternalTokens     int
}

func (a *PromptAssembler) Assemble(ctx context.Context, input *agent.PipelineInput) (*prompt.AssembledContext, error) {
	params := input.Metadata
	if params == nil {
		params = make(map[string]string)
	}
	params["query"] = input.Content
	params["text"] = input.Content

	window := a.ModelContextWindow
	if window <= 0 {
		window = 128000
	}
	reserve := a.ResponseReserve
	if reserve <= 0 {
		reserve = 8000
	}

	opts := prompt.AssembleOptions{
		ModelContextWindow: window,
		ResponseReserve:    reserve,
		ExternalTokens:     a.ExternalTokens,
	}

	assembled, err := a.Engine.Assemble(ctx, a.Blueprint, params, opts)
	if err != nil {
		return nil, fmt.Errorf("prompt assemble: %w", err)
	}
	return assembled, nil
}

// SimplePromptAssembler is a minimal assembler that returns the raw input as context.
// When Anonymizer is set, both the system prompt and the user content are
// redacted before they reach the generator.
type SimplePromptAssembler struct {
	SystemPrompt string
	Anonymizer   compliance.Anonymizer
}

func (a *SimplePromptAssembler) Assemble(ctx context.Context, input *agent.PipelineInput) (*prompt.AssembledContext, error) {
	preamble := a.SystemPrompt
	content := input.Content

	if a.Anonymizer != nil {
		var err error
		if preamble, err = a.Anonymizer.Anonymize(ctx, preamble); err != nil {
			return nil, fmt.Errorf("anonymize system prompt: %w", err)
		}
		if content, err = a.Anonymizer.Anonymize(ctx, content); err != nil {
			return nil, fmt.Errorf("anonymize prompt: %w", err)
		}
	}

	return &prompt.AssembledContext{
		Preamble: preamble,
		Prompt:   content,
	}, nil
}
