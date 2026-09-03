package legal

import (
	"context"
	"fmt"
	"strings"

	"github.com/aleconstancio/arandu/v2/engine/core/prompt/promptcore"
	"github.com/aleconstancio/arandu/v2/extensions/compliance"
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
	// Get advogado_id from legal context (populated from auth context)
	advogadoID := lc.AdvogadoID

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
// The old heuristic matched "autor" AND "reu" in every document,
// which triggers on every legal document. Replace with a more targeted check.
func (g *ConflictOfInterestGate) checkHeuristics(items map[string][]promptcore.ContextItem) (promptcore.GateResult, error) {
	for _, layerItems := range items {
		for _, item := range layerItems {
			content := strings.ToLower(item.Content)

			// Check for explicit conflict indicators — specific lawyer representation
			// patterns rather than generic party names that appear in every legal document.
			hasAdvogado := strings.Contains(content, "advogado") || strings.Contains(content, "procurador")
			hasDualRepresentation := strings.Contains(content, "mesmo advogado") ||
				strings.Contains(content, "conflito de interesse") ||
				strings.Contains(content, "representação simultânea")

			if hasAdvogado && hasDualRepresentation {
				return promptcore.GateResult{
					Status:   promptcore.GateModify,
					GateName: g.Name(),
					Reason:   "Potential conflict of interest indicators detected — manual review recommended",
				}, nil
			}
		}
	}

	return promptcore.GateResult{
		Status:   promptcore.GatePass,
		GateName: g.Name(),
		Reason:   "Conflict check passed (heuristic mode — database-backed check recommended)",
	}, nil
}

// LGPDConsentChecker is the interface for checking LGPD consent.
type LGPDConsentChecker interface {
	// HasActiveConsent checks if a person has active consent for a specific data type and purpose.
	HasActiveConsent(ctx context.Context, tenantID, pessoaNome, tipoDado, finalidade string) (bool, error)
}

// LGPDConsentGate validates LGPD consent before processing personal data.
type LGPDConsentGate struct {
	checker   LGPDConsentChecker
	anonymizer *compliance.Anonymizer
}

// NewLGPDConsentGate creates a gate with a consent checker.
func NewLGPDConsentGate(checker LGPDConsentChecker) *LGPDConsentGate {
	return &LGPDConsentGate{
		checker:   checker,
		anonymizer: compliance.NewAnonymizer(compliance.VicoProfile()),
	}
}

func (g *LGPDConsentGate) Name() string { return "lgpd_consent" }

func (g *LGPDConsentGate) Check(ctx context.Context, items map[string][]promptcore.ContextItem) (promptcore.GateResult, error) {
	lc, ok := LegalFromContext(ctx)
	if !ok {
		return promptcore.GateResult{Status: promptcore.GatePass, GateName: g.Name()}, nil
	}

	// Use actual PII detection via the compliance Anonymizer instead of
	// hardcoded string matching ("cpf", "cnpj", etc.).
	// The anonymizer is created once and reused across calls.
	anonymizer := g.anonymizer

	for _, layerItems := range items {
		for _, item := range layerItems {
			_, tokenMap := anonymizer.AnonymizePII(item.Content)
			if tokenMap.Len() > 0 {
				// Personal data detected - check for consent in context
				if lc.OrganizationID == "" {
					// No organization ID means we can't verify consent
					return promptcore.GateResult{
						Status:   promptcore.GateModify,
						GateName: g.Name(),
						Reason:   "Personal data detected but consent cannot be verified (no organization context)",
					}, nil
				}

				// If no checker is configured, pass through with warning
				if g.checker == nil {
					return promptcore.GateResult{
						Status:   promptcore.GatePass,
						GateName: g.Name(),
						Reason:   "Personal data detected - consent verification recommended",
					}, nil
				}

				// Check consent records in database
				// Use a generic data type for the check
				pessoaNome := "desconhecido" // Default
				if lc != nil && lc.ProcessNumber != "" {
					pessoaNome = lc.ProcessNumber
				}
				hasConsent, err := g.checker.HasActiveConsent(ctx, lc.TenantID, pessoaNome, "dados_pessoais", "tratamento_processual")
				if err != nil {
					// Log error but don't block - graceful degradation
					return promptcore.GateResult{
						Status:   promptcore.GatePass,
						GateName: g.Name(),
						Reason:   "Consent check failed - proceeding with warning",
					}, nil
				}

				if !hasConsent {
					return promptcore.GateResult{
						Status:   promptcore.GateModify,
						GateName: g.Name(),
						Reason:   "Personal data detected but no active consent found",
					}, nil
				}

				return promptcore.GateResult{
					Status:   promptcore.GatePass,
					GateName: g.Name(),
					Reason:   "Personal data detected - consent verified",
				}, nil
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

	if lc.Jurisdiction == "" {
		return promptcore.GateResult{
			Status:   promptcore.GatePass,
			GateName: g.Name(),
			Reason:   "No jurisdiction specified — passing through",
		}, nil
	}

	// Validate jurisdiction is a known tribunal
	validJurisdictions := map[string]bool{
		"TJSP": true, "TJRJ": true, "TJMG": true, "TJRS": true,
		"TJBA": true, "TJPR": true, "TJSC": true, "TJGO": true,
		"TRT-1G": true, "TRT-2G": true, "TRT-3G": true, "TRT-15G": true,
		"TRF-1G": true, "TRF-2G": true, "TRF-3G": true, "TRF-4G": true, "TRF-5G": true,
		"STJ": true, "STF": true, "TST": true, "TSE": true, "STM": true,
	}

	if !validJurisdictions[lc.Jurisdiction] {
		return promptcore.GateResult{
			Status:   promptcore.GateModify,
			GateName: g.Name(),
			Reason:   fmt.Sprintf("Unknown jurisdiction: %s", lc.Jurisdiction),
		}, nil
	}

	return promptcore.GateResult{
		Status:   promptcore.GatePass,
		GateName: g.Name(),
		Reason:   fmt.Sprintf("Jurisdiction %s validated", lc.Jurisdiction),
	}, nil
}

// LegalGates returns all legal-domain gates for the blueprint.
func LegalGates() []promptcore.Gate {
	return []promptcore.Gate{
		&ConflictOfInterestGate{},
		NewLGPDConsentGate(nil),
		&JurisdictionGate{},
	}
}

// LegalGatesWithConsent returns all legal-domain gates with a consent checker.
func LegalGatesWithConsent(checker LGPDConsentChecker) []promptcore.Gate {
	return []promptcore.Gate{
		&ConflictOfInterestGate{},
		NewLGPDConsentGate(checker),
		&JurisdictionGate{},
	}
}
