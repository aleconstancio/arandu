package prompt

import (
	"context"
	"sort"
)

// RenderStep renders the context prompt from allocated items.
type RenderStep struct {
	Renderer Renderer
}

func (s *RenderStep) Name() string { return "render" }

func (s *RenderStep) Run(_ context.Context, state *AssemblyState) error {
	renderLayers := make([]Layer, len(state.Blueprint.Layers))
	copy(renderLayers, state.Blueprint.Layers)
	sort.Slice(renderLayers, func(i, j int) bool {
		if renderLayers[i].IsKnowledge != renderLayers[j].IsKnowledge {
			return renderLayers[i].IsKnowledge
		}
		return renderLayers[i].Priority > renderLayers[j].Priority
	})

	usedTokens := 0
	for _, v := range state.TokenUsage {
		usedTokens += v
	}

	state.BudgetReport = BudgetReport{
		Total:     state.AssemblyBudget,
		Used:      usedTokens,
		Remaining: state.AssemblyBudget - usedTokens,
	}

	state.Prompt = s.Renderer.RenderContext(
		state.Allocated, renderLayers, state.TokenUsage, state.Truncated, &state.BudgetReport,
	)
	return nil
}
