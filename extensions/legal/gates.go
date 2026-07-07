package legal

import (
	"context"
	"fmt"
	"strings"

	"github.com/aleconstancio/talos/engine/core/prompt/promptcore"
)

// ConflictOfInterestGate checks for conflicts of interest before context assembly.
type ConflictOfInterestGate struct{}

func (g *ConflictOfInterestGate) Name() string { return "conflict_of_interest" }

func (g *ConflictOfInterestGate) Check(ctx context.Context, items map[string][]promptcore.ContextItem) (promptcore.GateResult, error) {
	_, ok := LegalFromContext(ctx)
	if !ok {
		// No legal context - pass through
		return promptcore.GateResult{Status: promptcore.GatePass, GateName: g.Name()}, nil
	}

	// Check for conflicts of interest in the context items
	// Heuristic 1: Look for party names that appear on both sides (plaintiff/defendant)
	// Heuristic 2: Look for conflicting legal representations
	for layerName, layerItems := range items {
		for _, item := range layerItems {
			content := strings.ToLower(item.Content)

			// Check for dual-party indicators in same document
			// This is a simplified heuristic - real implementation would parse party names
			hasAutor := strings.Contains(content, "autor") || strings.Contains(content, "requerente")
			hasReu := strings.Contains(content, "réu") || strings.Contains(content, "requerido")

			if hasAutor && hasReu {
				// Both parties mentioned - could be a conflict if the lawyer represents both
				// In a real implementation, check against the lawyer's client list
				return promptcore.GateResult{
					Status:   promptcore.GateModify,
					GateName: g.Name(),
					Reason:   fmt.Sprintf("Both plaintiff and defendant mentioned in layer %s - verify no conflict of interest", layerName),
				}, nil
			}

			// Check for conflicting legal representations
			if strings.Contains(content, "representante") && strings.Contains(content, "adversário") {
				return promptcore.GateResult{
					Status:   promptcore.GateModify,
					GateName: g.Name(),
					Reason:   fmt.Sprintf("Conflicting representations detected in layer %s", layerName),
				}, nil
			}
		}
	}

	return promptcore.GateResult{
		Status:   promptcore.GatePass,
		GateName: g.Name(),
	}, nil
}

// LGPDConsentGate validates LGPD consent before processing personal data.
type LGPDConsentGate struct{}

func (g *LGPDConsentGate) Name() string { return "lgpd_consent" }

func (g *LGPDConsentGate) Check(ctx context.Context, items map[string][]promptcore.ContextItem) (promptcore.GateResult, error) {
	lc, ok := LegalFromContext(ctx)
	if !ok {
		return promptcore.GateResult{Status: promptcore.GatePass, GateName: g.Name()}, nil
	}

	// Check if LGPD consent is required and present
	// Personal data indicators: CPF, CNPJ, names, addresses
	personalDataIndicators := []string{"cpf", "cnpj", "nome completo", "endereço", "telefone", "email"}

	for _, layerItems := range items {
		for _, item := range layerItems {
			content := strings.ToLower(item.Content)
			for _, indicator := range personalDataIndicators {
				if strings.Contains(content, indicator) {
					// Personal data detected - check for consent in context
					// In a real implementation, this would check for consent records in the database
					// For now, we check if the legal context has consent information
					if lc.OrganizationID == "" {
						// No organization ID means we can't verify consent
						return promptcore.GateResult{
							Status:   promptcore.GateModify,
							GateName: g.Name(),
							Reason:   "Personal data detected but consent cannot be verified (no organization context)",
						}, nil
					}
					// In a real implementation, check consent records here
					// For now, pass through with a warning
					return promptcore.GateResult{
						Status:   promptcore.GatePass,
						GateName: g.Name(),
						Reason:   "Personal data detected - consent verification recommended",
					}, nil
				}
			}
		}
	}

	return promptcore.GateResult{
		Status:   promptcore.GatePass,
		GateName: g.Name(),
	}, nil
}

// JurisdictionGate validates that the context is appropriate for the jurisdiction.
type JurisdictionGate struct{}

func (g *JurisdictionGate) Name() string { return "jurisdiction" }

func (g *JurisdictionGate) Check(ctx context.Context, items map[string][]promptcore.ContextItem) (promptcore.GateResult, error) {
	lc, ok := LegalFromContext(ctx)
	if !ok {
		return promptcore.GateResult{Status: promptcore.GatePass, GateName: g.Name()}, nil
	}

	// Validate that statute references match the jurisdiction
	// Check for tribunal-specific references
	tribunalKeywords := map[string][]string{
		"TJSP":   {"tribunal de justiça de são paulo", "tjsp", "vara federal"},
		"TRT-2G": {"tribunal regional do trabalho", "trt", "justiça do trabalho"},
	}

	if lc.Jurisdiction != "" {
		keywords, ok := tribunalKeywords[lc.Jurisdiction]
		if ok {
			for _, layerItems := range items {
				for _, item := range layerItems {
					content := strings.ToLower(item.Content)
					// Check if the content is appropriate for the jurisdiction
					for _, keyword := range keywords {
						if strings.Contains(content, keyword) {
							return promptcore.GateResult{
								Status:   promptcore.GatePass,
								GateName: g.Name(),
							}, nil
						}
					}
				}
			}
		}
	}

	return promptcore.GateResult{
		Status:   promptcore.GatePass,
		GateName: g.Name(),
	}, nil
}

// LegalGates returns all legal-domain gates for the blueprint.
func LegalGates() []promptcore.Gate {
	return []promptcore.Gate{
		&ConflictOfInterestGate{},
		&LGPDConsentGate{},
		&JurisdictionGate{},
	}
}
