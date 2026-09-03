package orchestrate

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/aleconstancio/arandu/v2/engine/core/agent"
)

// ChainTransform optionally transforms the output of one step before
// passing it as input to the next.
type ChainTransform func(ctx context.Context, prev *agent.TurnResult) (any, error)

// ChainStep is a single stage in a sequential chain.
type ChainStep struct {
	Name      string
	Agent     *agent.Agent
	Transform ChainTransform
}

// ChainOrchestrator executes agents sequentially, piping output to input.
type ChainOrchestrator struct {
	steps  []ChainStep
	logger *slog.Logger
}

func NewChainOrchestrator(logger *slog.Logger) *ChainOrchestrator {
	if logger == nil {
		logger = slog.Default()
	}
	return &ChainOrchestrator{
		logger: logger,
	}
}

func (c *ChainOrchestrator) AddStep(step ChainStep) {
	c.steps = append(c.steps, step)
}

func (c *ChainOrchestrator) Name() string { return "chain" }

func (c *ChainOrchestrator) Run(ctx context.Context, state *SharedState) (*OrchestrationResult, error) {
	raw := state.Input()

	results := make(map[string]*agent.TurnResult)
	var trace []TraceEntry
	var current any = raw

	for _, step := range c.steps {
		start := time.Now()
		result, err := step.Agent.Run(ctx, current)
		dur := time.Since(start)

		trace = append(trace, TraceEntry{
			AgentName: step.Name,
			Pattern:   "chain",
			Duration:  dur,
			Error:     err,
		})

		if err != nil {
			return nil, fmt.Errorf("chain step %q: %w", step.Name, err)
		}

		results[step.Name] = result

		if step.Transform != nil {
			current, err = step.Transform(ctx, result)
			if err != nil {
				return nil, fmt.Errorf("chain transform %q: %w", step.Name, err)
			}
		} else {
			current = result
		}
	}

	if len(c.steps) == 0 {
		return nil, fmt.Errorf("chain: no steps configured")
	}

	lastStep := c.steps[len(c.steps)-1]
	primary := results[lastStep.Name]

	return &OrchestrationResult{
		Primary:      primary,
		AgentResults: results,
		Trace:        trace,
		Metadata:     map[string]any{"step_count": len(c.steps)},
	}, nil
}
