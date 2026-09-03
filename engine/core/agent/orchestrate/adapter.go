package orchestrate

import (
	"context"
	"fmt"

	"github.com/aleconstancio/arandu/v2/engine/core/agent"
)

type AgentAdapter struct {
	agent     *agent.Agent
	name      string
	inputKey  string
	outputKey string
}

type AgentAdapterOption func(*AgentAdapter)

func WithInputKey(key string) AgentAdapterOption {
	return func(a *AgentAdapter) { a.inputKey = key }
}

func WithOutputKey(key string) AgentAdapterOption {
	return func(a *AgentAdapter) { a.outputKey = key }
}

func WithStageName(name string) AgentAdapterOption {
	return func(a *AgentAdapter) { a.name = name }
}

func NewAgentAdapter(a *agent.Agent, opts ...AgentAdapterOption) *AgentAdapter {
	adapter := &AgentAdapter{
		agent:     a,
		name:      "agent",
		inputKey:  "orchestrate_input",
		outputKey: "orchestrate_output",
	}
	for _, opt := range opts {
		opt(adapter)
	}
	return adapter
}

func (a *AgentAdapter) Name() string { return a.name }

func (a *AgentAdapter) Run(ctx context.Context, state *agent.PipelineState) error {
	raw, ok := state.Metrics[a.inputKey]
	if !ok {
		return fmt.Errorf("agent adapter %q: key %q not found", a.name, a.inputKey)
	}

	result, err := a.agent.Run(ctx, raw)
	if err != nil {
		return fmt.Errorf("agent adapter %q: %w", a.name, err)
	}

	state.Metrics[a.outputKey] = result
	return nil
}

var _ agent.Stage = (*AgentAdapter)(nil)
