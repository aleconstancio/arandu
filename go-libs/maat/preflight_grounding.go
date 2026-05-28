package maat

import (
	"errors"
)

var (
	ErrPreFlightMissingTrigger  = errors.New("preflight_grounding_failure:missing_trigger")
	ErrPreFlightMissingTaxonomy = errors.New("preflight_grounding_failure:missing_taxonomy")
	ErrPreFlightSecurityBlocked = errors.New("preflight_grounding_failure:security_blocked")
	ErrPreFlightBudgetAdequacy  = errors.New("preflight_grounding_failure:insufficient_budget_headroom")
)

// PreFlightConfig specifies which layers the preflight validator checks.
type PreFlightConfig struct {
	// RequiredLayers are layer names that must have non-zero tokens in the assembled context.
	RequiredLayers []string
}

// PreFlightValidator implements a Go-side deterministic safety gate running prior to LLM dispatch.
type PreFlightValidator struct {
	Config PreFlightConfig
}

// NewPreFlightValidator creates a new PreFlightValidator with the given config.
// If config is empty, no layer-specific checks are performed (only security and budget).
func NewPreFlightValidator(config PreFlightConfig) *PreFlightValidator {
	return &PreFlightValidator{Config: config}
}

// Validate checks the AssembledContext against compliance and completeness rules.
// It fails closed, returning a structured error if any validation constraint is violated.
func (v *PreFlightValidator) Validate(ctx *AssembledContext, bp Blueprint) error {
	if ctx == nil {
		return errors.New("preflight_grounding_failure:nil_context")
	}

	// 1. Security Gate Check (RegexGate block)
	if ctx.Blocked {
		return ErrPreFlightSecurityBlocked
	}

	// 2. Required Layer Checks
	for _, requiredLayer := range v.Config.RequiredLayers {
		// Check if the layer exists in the blueprint
		hasLayer := false
		for _, layer := range bp.Layers {
			if layer.Name == requiredLayer {
				hasLayer = true
				break
			}
		}

		if hasLayer {
			tokens, ok := ctx.TokenUsage[requiredLayer]
			if !ok || tokens <= 0 {
				return ErrPreFlightMissingTrigger
			}

			// Verify it was not truncated out of the context budget
			for _, name := range ctx.Truncated {
				if name == requiredLayer {
					return ErrPreFlightMissingTrigger
				}
			}
		}
	}

	// 3. Reserve Budget Adequacy Check
	if ctx.BudgetReport.Remaining < 0 {
		return ErrPreFlightBudgetAdequacy
	}

	return nil
}
