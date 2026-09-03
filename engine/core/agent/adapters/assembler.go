package adapters

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/aleconstancio/arandu/v2/domain"
	"github.com/aleconstancio/arandu/v2/engine/core/agent"
	"github.com/aleconstancio/arandu/v2/engine/core/prompt"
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
type SimplePromptAssembler struct {
	SystemPrompt string
}

func (a *SimplePromptAssembler) Assemble(_ context.Context, input *agent.PipelineInput) (*prompt.AssembledContext, error) {
	return &prompt.AssembledContext{
		Preamble: a.SystemPrompt,
		Prompt:   input.Content,
	}, nil
}
