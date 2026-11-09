package policy

// DecisionSource identifies the layer that produced a decision. It is
// informational: authorization always follows Decision.Effect.
type DecisionSource string

const (
	// SourceRule means a static policy statement matched.
	SourceRule DecisionSource = "rule"
	// SourceDefault means no statement matched and the policy default applied.
	SourceDefault DecisionSource = "default"
	// SourceClassifier means the optional classifier determined the outcome.
	SourceClassifier DecisionSource = "classifier"
	// SourceHook means the host supplied a persisted decision.
	SourceHook DecisionSource = "hook"
	// SourceFallback means the gate failed closed because a rule, hook or
	// classifier was missing, invalid or unavailable.
	SourceFallback DecisionSource = "fallback"
	// SourceOverride means Decision.Override tightened an earlier decision.
	SourceOverride DecisionSource = "override"
)

// Decision is a gate verdict. A zero Decision is invalid and must never be
// treated as an allow.
type Decision struct {
	Effect  Effect         `json:"effect"`
	Reason  string         `json:"reason,omitempty"`
	Source  DecisionSource `json:"source,omitempty"`
	Matched bool           `json:"matched,omitempty"`
	Default bool           `json:"default,omitempty"`
}

// Valid reports whether the decision carries a known effect.
func (d Decision) Valid() bool {
	return d.Effect.Valid()
}

// Allowed reports whether the action is allowed.
func (d Decision) Allowed() bool {
	return d.Effect == EffectAllow
}

// NeedsApproval reports whether a human must approve the action.
func (d Decision) NeedsApproval() bool {
	return d.Effect == EffectAsk
}

// Denied reports whether the action is blocked.
func (d Decision) Denied() bool {
	return d.Effect == EffectDeny
}

// Terminal reports whether the decision is final. Only deny is terminal: no
// classifier, hook or agent override can relax it.
func (d Decision) Terminal() bool {
	return d.Effect == EffectDeny
}

// Override applies a proposed effect to the decision. The stricter effect wins
// (deny > ask > allow), so a proposal can tighten an outcome but never relax
// it. A deny is terminal and ignores the proposal. Invalid decisions and
// proposed effects fail closed to deny.
//
// Override is side-effect free and is not audited. Gate records every final
// decision through its AuditSink.
func (d Decision) Override(proposed Effect, reason string) Decision {
	if !d.Valid() {
		return Decision{
			Effect: EffectDeny,
			Reason: reasonInvalidDecision,
			Source: SourceFallback,
		}
	}
	if d.Effect == EffectDeny {
		return d
	}
	if !proposed.Valid() {
		if reason == "" {
			reason = reasonInvalidEffect
		}
		return Decision{
			Effect:  EffectDeny,
			Reason:  reason,
			Source:  SourceFallback,
			Matched: d.Matched,
			Default: d.Default,
		}
	}
	if effectRank(proposed) <= effectRank(d.Effect) {
		return d
	}
	return Decision{
		Effect:  proposed,
		Reason:  reason,
		Source:  SourceOverride,
		Matched: d.Matched,
		Default: d.Default,
	}
}

// effectRank orders effects by restrictiveness. Unknown effects rank as deny
// so invalid input always fails closed.
func effectRank(e Effect) int {
	switch e {
	case EffectAllow:
		return 1
	case EffectAsk:
		return 2
	default:
		return 3
	}
}
