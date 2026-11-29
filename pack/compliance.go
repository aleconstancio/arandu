package pack

import (
	"github.com/aleconstancio/arandu"
	"github.com/aleconstancio/arandu/guard"
)

// PolicySpec declares Compliance-as-Code rules in pack.yaml.
type PolicySpec struct {
	Unattended   bool                        `yaml:"unattended,omitempty" json:"unattended,omitempty"`
	PIIProfile   string                      `yaml:"pii_profile,omitempty" json:"pii_profile,omitempty"` // "lgpd", "default", "none"
	MinCitations int                         `yaml:"min_citations,omitempty" json:"min_citations,omitempty"`
	Tools        map[string]guard.RuleAction `yaml:"tools,omitempty" json:"tools,omitempty"`
}

// BuildGate constructs a composite arandu.Gate enforcing IFCGate + declarative PolicyGate rules.
func (p *Pack) BuildGate() arandu.Gate {
	var gates []arandu.Gate
	var unattended bool
	if p != nil && p.Manifest.Policy != nil {
		unattended = p.Manifest.Policy.Unattended
		if len(p.Manifest.Policy.Tools) > 0 {
			gates = append(gates, &guard.PolicyGate{Rules: p.Manifest.Policy.Tools})
		}
	}
	gates = append(gates, &guard.IFCGate{Unattended: unattended})
	return &guard.Chain{Gates: gates}
}

// BuildAnonymizer constructs the PII Anonymizer declared by the pack's pii_profile.
func (p *Pack) BuildAnonymizer() *guard.Anonymizer {
	if p == nil || p.Manifest.Policy == nil {
		return guard.NewAnonymizer(nil)
	}
	switch p.Manifest.Policy.PIIProfile {
	case "none":
		return nil
	case "lgpd":
		return guard.NewAnonymizer(guard.LGPDProfile())
	default:
		return guard.NewAnonymizer(nil)
	}
}

// BuildVerifiers constructs deterministic post-generation verifiers for the pack.
func (p *Pack) BuildVerifiers(allowedIDs map[string]bool) []arandu.Verifier {
	if p == nil || p.Manifest.Policy == nil || p.Manifest.Policy.MinCitations <= 0 {
		return nil
	}
	return []arandu.Verifier{
		guard.NewCitationVerifier(guard.CitationConfig{
			AllowedIDs:   allowedIDs,
			MinCitations: p.Manifest.Policy.MinCitations,
		}),
	}
}
