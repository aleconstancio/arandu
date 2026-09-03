package steps

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/aleconstancio/arandu/v2/engine/core/prompt/promptcore"
	"github.com/aleconstancio/arandu/v2/engine/core/prompt/tokenizer"
)

// PreambleStep measures preamble tokens and computes the assembly budget.
type PreambleStep struct {
	Renderer  promptcore.Renderer
	Tokenizer tokenizer.TokenCounter
}

func (s *PreambleStep) Name() string { return "preamble" }

func renderGroundingInstructions(rule *promptcore.GroundingRule, layers []promptcore.Layer) string {
	if rule == nil {
		return ""
	}
	var b []string
	b = append(b, "CITATION REQUIRED: Reference source items using the format "+rule.AnchorFormat)
	if len(rule.RequiredAnchors) > 0 {
		b = append(b, fmt.Sprintf("Required sources: %v", rule.RequiredAnchors))
	}
	if rule.MinAnchors > 0 {
		b = append(b, fmt.Sprintf("Minimum citations: %d", rule.MinAnchors))
	}
	return joinNonEmpty(b, "\n")
}

func (s *PreambleStep) Run(_ context.Context, state *AssemblyState) error {
	state.AuditID = uuid.New().String()

	groundingInstr := renderGroundingInstructions(state.Blueprint.Grounding, state.Blueprint.Layers)
	preambleText := s.Renderer.RenderPreamble(state.Blueprint.Preamble, groundingInstr)
	preambleTokens := s.Tokenizer.Count(preambleText)
	state.Preamble = preambleText

	window := promptcore.ContextWindow{
		ModelLimit:      state.ModelContextWindow,
		ResponseReserve: state.ResponseReserve,
		PreambleTokens:  preambleTokens,
	}
	state.AssemblyBudget = window.AssemblyBudget()
	return nil
}

func joinNonEmpty(parts []string, sep string) string {
	var nonEmpty []string
	for _, p := range parts {
		if p != "" {
			nonEmpty = append(nonEmpty, p)
		}
	}
	return join(nonEmpty, sep)
}

func join(s []string, sep string) string {
	if len(s) == 0 {
		return ""
	}
	result := s[0]
	for _, part := range s[1:] {
		result += sep + part
	}
	return result
}
