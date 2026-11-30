package pack

import (
	"github.com/aleconstancio/probat"
	"github.com/aleconstancio/probat/guard"
)

// PolicySpec declares Compliance-as-Code rules in pack.yaml.
type PolicySpec struct {
	Unattended   bool                        `yaml:"unattended,omitempty" json:"unattended,omitempty"`
	PIIProfile   string                      `yaml:"pii_profile,omitempty" json:"pii_profile,omitempty"` // "lgpd", "default", "none"
	MinCitations int                         `yaml:"min_citations,omitempty" json:"min_citations,omitempty"`
	Actions      map[string]guard.RuleAction `yaml:"actions,omitempty" json:"actions,omitempty"`
}

// BuildGate constructs a composite probat.Gate enforcing IFCGate + declarative PolicyGate rules.
func (p *Pack) BuildGate() probat.Gate {
	var gates []probat.Gate
	var unattended bool
	if p != nil && p.Manifest.Policy != nil {
		unattended = p.Manifest.Policy.Unattended
		if len(p.Manifest.Policy.Actions) > 0 {
			gates = append(gates, &guard.PolicyGate{Rules: p.Manifest.Policy.Actions})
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
func (p *Pack) BuildVerifiers(allowedIDs map[string]bool) []probat.Verifier {
	if p == nil || p.Manifest.Policy == nil || p.Manifest.Policy.MinCitations <= 0 {
		return nil
	}
	return []probat.Verifier{
		guard.NewCitationVerifier(guard.CitationConfig{
			AllowedIDs:   allowedIDs,
			MinCitations: p.Manifest.Policy.MinCitations,
		}),
	}
}
