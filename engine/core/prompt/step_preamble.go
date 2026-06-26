package prompt

import (
	"context"

	"github.com/google/uuid"
)

// PreambleStep measures preamble tokens and computes the assembly budget.
type PreambleStep struct {
	Renderer  Renderer
	Tokenizer TokenCounter
}

func (s *PreambleStep) Name() string { return "preamble" }

func (s *PreambleStep) Run(_ context.Context, state *AssemblyState) error {
	state.AuditID = uuid.New().String()

	groundingInstr := renderGroundingInstructions(state.Blueprint.Grounding, state.Blueprint.Layers)
	preambleText := s.Renderer.RenderPreamble(state.Blueprint.Preamble, groundingInstr)
	preambleTokens := s.Tokenizer.Count(preambleText)
	state.Preamble = preambleText

	window := ContextWindow{
		ModelLimit:      state.ModelContextWindow,
		ResponseReserve: state.ResponseReserve,
		PreambleTokens:  preambleTokens,
	}
	state.AssemblyBudget = window.AssemblyBudget()
	return nil
}
