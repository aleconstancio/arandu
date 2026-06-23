package copilot

import (
	"context"

	"github.com/aleconstancio/thoth/core/agent"
	"github.com/aleconstancio/thoth/core/gateway"
	maat "github.com/aleconstancio/thoth/core/context"
	minotaur "github.com/aleconstancio/thoth/persona"
)

type ThothAgentRunner struct {
	agent *agent.Agent
}

func NewThothAgentRunner(gw *gateway.Gateway) *ThothAgentRunner {
	a := agent.NewAgent(
		agent.WithGenerator(&defaultGenerator{gateway: gw}),
	)
	return &ThothAgentRunner{agent: a}
}

func (r *ThothAgentRunner) Run(ctx context.Context, orgID string, message string) (string, error) {
	input := &agent.PipelineInput{
		OrganizationID: orgID,
		Content:        message,
	}

	result, err := r.agent.Run(ctx, input)
	if err != nil {
		return "", err
	}

	if result.Generated != nil {
		return result.Generated.ReplyText, nil
	}

	return "", nil
}

type defaultGenerator struct {
	gateway *gateway.Gateway
}

func (g *defaultGenerator) Generate(ctx context.Context, input *agent.PipelineInput, assembledCtx *maat.AssembledContext, persona *minotaur.ResolvedPersona, gateResult *agent.GaterResult) (*agent.GatewayTurnResult, error) {
	completion, err := g.gateway.ExecuteStructured(
		ctx,
		"gemini-2.5-flash",
		"You are a helpful AI assistant for social media management.",
		input.Content,
		nil,
	)
	if err != nil {
		return nil, err
	}

	return &agent.GatewayTurnResult{
		ReplyText:     completion.Text,
		LLMCompletion: completion,
	}, nil
}
