package adapters

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/aleconstancio/arandu/v2/domain"
	"github.com/aleconstancio/arandu/v2/engine/core/agent"
	"github.com/aleconstancio/arandu/v2/engine/core/gateway"
	"github.com/aleconstancio/arandu/v2/engine/core/prompt"
)

// GatewayGenerator wraps gateway.Gateway + ToolExecutor as an agent.Generator.
type GatewayGenerator struct {
	Gateway    *gateway.Gateway
	Model      string
	ToolExec   gateway.ToolExecutor
	ToolDefs   []domain.ToolDefinition
	MaxRounds  int
	Logger     *slog.Logger
}

func (g *GatewayGenerator) Generate(
	ctx context.Context,
	input *agent.PipelineInput,
	assembledCtx *prompt.AssembledContext,
	p *domain.ResolvedPersona,
	gateResult *agent.GateResult,
) (*agent.GatewayTurnResult, error) {
	systemPrompt := ""
	if assembledCtx != nil {
		systemPrompt = assembledCtx.Preamble
	}
	if p != nil {
		personaPrompt := p.BuildSystemPrompt()
		if personaPrompt != "" {
			if systemPrompt != "" {
				systemPrompt = systemPrompt + "\n\n" + personaPrompt
			} else {
				systemPrompt = personaPrompt
			}
		}
	}
	if systemPrompt == "" {
		systemPrompt = "You are Talos, a helpful AI assistant."
	}

	userPrompt := input.Content
	if assembledCtx != nil && assembledCtx.Prompt != "" {
		userPrompt = assembledCtx.Prompt
	}

	completion, err := g.Gateway.ExecuteWithTools(
		ctx,
		g.Model,
		systemPrompt,
		userPrompt,
		g.ToolDefs,
		g.ToolExec,
		g.MaxRounds,
	)
	if err != nil {
		return nil, fmt.Errorf("gateway generate: %w", err)
	}

	return &agent.GatewayTurnResult{
		ReplyText:  completion.Text,
		Completion: completion,
	}, nil
}
