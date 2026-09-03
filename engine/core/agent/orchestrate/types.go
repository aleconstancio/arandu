package orchestrate

import (
	"context"
	"time"

	"github.com/aleconstancio/arandu/v2/engine/core/agent"
)

type Orchestrator interface {
	Run(ctx context.Context, state *SharedState) (*OrchestrationResult, error)
	Name() string
}

type OrchestrationResult struct {
	Primary      *agent.TurnResult
	AgentResults map[string]*agent.TurnResult
	Trace        []TraceEntry
	Metadata     map[string]any
}

type TraceEntry struct {
	AgentName string
	Pattern   string
	StartIdx  int
	Duration  time.Duration
	Error     error
}
