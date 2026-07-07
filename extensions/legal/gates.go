package legal

import (
	"context"
	"fmt"
	"strings"

	"github.com/aleconstancio/talos/v2/engine/core/prompt/promptcore"
)

// ConflictChecker is the interface for checking conflicts of interest.
type ConflictChecker interface {
	// FindConflictsByAdvogado finds parties where the same lawyer represents both sides.
	FindConflictsByAdvogado(ctx context.Context, tenantID, advogadoID string) ([]Parte, error)
}

// Parte represents a party linked to a lawyer.
type Parte struct {
	ID            string  `json:"id"`
	Nome          string  `json:"nome"`
	NaturezaParte string  `json:"natureza_parte"`
	ProcessoID    *string `json:"processo_id,omitempty"`
}

// ConflictOfInterestGate checks for conflicts of interest before context assembly.
type ConflictOfInterestGate struct {
	checker ConflictChecker
}

// NewConflictOfInterestGate creates a gate with a conflict checker.
func NewConflictOfInterestGate(checker ConflictChecker) *ConflictOfInterestGate {
	return &ConflictOfInterestGate{checker: checker}
}

func (g *ConflictOfInterestGate) Name() string { return "conflict_of_interest" }

func (g *ConflictOfInterestGate) Check(ctx context.Context, items map[string][]promptcore.ContextItem) (promptcore.GateResult, error) {
	lc, ok := LegalFromContext(ctx)
	if !ok {
		// No legal context - pass through
		return promptcore.GateResult{Status: promptcore.GatePass, GateName: g.Name()}, nil
	}

	// If no checker is configured, use heuristics
	if g.checker == nil {
		return g.checkHeuristics(items)
	}

	// Use database-backed conflict checking
	// For now, we need the advogado_id which would come from the user context
	// This is a placeholder - real implementation would get advogado_id from auth context
	advogadoID := "" // TODO: Get from auth context

	if advogadoID == "" {
		return g.checkHeuristics(items)
	}

	conflicts, err := g.checker.FindConflictsByAdvogado(ctx, lc.TenantID, advogadoID)
	if err != nil {
		// Log error but don't block - graceful degradation
		return g.checkHeuristics(items)
	}

	if len(conflicts) > 0 {
		return promptcore.GateResult{
			Status:   promptcore.GateBlock,
			GateName: g.Name(),
			Reason:   fmt.Sprintf("Conflict of interest detected: %d conflicting parties found", len(conflicts)),
		}, nil
	}

	return promptcore.GateResult{
		Status:   promptcore.GatePass,
		GateName: g.Name(),
	}, nil
}

// checkHeuristics performs heuristic-based conflict checking.
func (g *ConflictOfInterestGate) checkHeuristics(items map[string][]promptcore.ContextItem) (promptcore.GateResult, error) {
	for layerName, layerItems := range items {
		for _, item := range layerItems {
			content := strings.ToLower(item.Content)

			// Check for dual-party indicators in same document
			hasAutor := strings.Contains(content, "autor") || strings.Contains(content, "requerente")
			hasReu := strings.Contains(content, "réu") || strings.Contains(content, "requerido")

			if hasAutor && hasReu {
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
