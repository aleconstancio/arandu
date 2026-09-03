package steps

import (
	"context"

	"github.com/aleconstancio/arandu/v2/engine/core/prompt/budget"
)

// AllocateStep allocates token budgets across layers.
type AllocateStep struct{}

func (s *AllocateStep) Name() string { return "allocate" }

func (s *AllocateStep) Run(_ context.Context, state *AssemblyState) error {
	result := budget.Allocate(state.AssemblyBudget, state.Blueprint.Layers, state.Deduped)
	state.Allocated = result.Items
	state.TokenUsage = result.TokenUsage
	state.Truncated = result.Truncated
	return nil
}
