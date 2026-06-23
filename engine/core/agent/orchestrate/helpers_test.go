package orchestrate

import (
	"context"
	"fmt"

	"github.com/aleconstancio/talos/engine/core/agent"
	"github.com/aleconstancio/talos/engine/core/context"
	"github.com/aleconstancio/talos/behavior/persona"
)

// testAgent creates an agent with a generator that returns the given reply.
func testAgent(reply string) *agent.Agent {
	return agent.NewAgent(
		agent.WithGenerator(&stubGenerator{reply: reply}),
	)
}

// testAgentErr creates an agent that always fails.
func testAgentErr(msg string) *agent.Agent {
	return agent.NewAgent(
		agent.WithGenerator(&stubGenerator{err: fmt.Errorf("%s", msg)}),
	)
}

type stubGenerator struct {
	reply string
	err   error
}

func (g *stubGenerator) Generate(_ context.Context, _ *agent.PipelineInput, _ *maat.AssembledContext, _ *minotaur.ResolvedPersona, _ *agent.GaterResult) (*agent.GatewayTurnResult, error) {
	if g.err != nil {
		return nil, g.err
	}
	return &agent.GatewayTurnResult{ReplyText: g.reply}, nil
}
