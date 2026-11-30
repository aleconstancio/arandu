package probat

import "fmt"

// TrustLevel encodes epistemic provenance and Control-vs-Data IFC authority.
// Derivations inherit MinTrust(sources...) so untrusted data cannot launder itself.
type TrustLevel uint8

const (
	// TrustUntrustedExternal marks external documents, web fetches, and unverified tool outputs.
	TrustUntrustedExternal TrustLevel = 10
	// TrustAgentInference marks LLM-generated summaries, drafts, or hypotheses.
	TrustAgentInference TrustLevel = 20
	// TrustUserAssertion marks direct statements from an authenticated end user.
	TrustUserAssertion TrustLevel = 30
	// TrustSystemVerified marks system-verified or cryptographically anchored facts.
	TrustSystemVerified TrustLevel = 40
	// TrustHumanArbitrated marks facts explicitly ratified by an authorized human.
	TrustHumanArbitrated TrustLevel = 50
)

// String returns a human-readable label for the trust level.
func (t TrustLevel) String() string {
	switch t {
	case TrustUntrustedExternal:
		return "untrusted_external"
	case TrustAgentInference:
		return "agent_inference"
	case TrustUserAssertion:
		return "user_assertion"
	case TrustSystemVerified:
		return "system_verified"
	case TrustHumanArbitrated:
		return "human_arbitrated"
	default:
		return fmt.Sprintf("trust_%d", t)
	}
}

// MinTrust returns the lower of two trust levels (monotonic taint propagation).
func MinTrust(a, b TrustLevel) TrustLevel {
	if a < b {
		return a
	}
	return b
}

// Privilege declares the side-effect class of an action or tool.
type Privilege uint8

const (
	// PrivilegeReadOnly marks pure reads; safe in tainted sessions.
	PrivilegeReadOnly Privilege = 10
	// PrivilegeMutating marks local/reversible writes; gated by policy.
	PrivilegeMutating Privilege = 20
	// PrivilegePrivileged marks external side effects; blocked or requires HITL if tainted.
	PrivilegePrivileged Privilege = 30
)

// String returns a human-readable label for the privilege level.
func (p Privilege) String() string {
	switch p {
	case PrivilegeReadOnly:
		return "read_only"
	case PrivilegeMutating:
		return "mutating"
	case PrivilegePrivileged:
		return "privileged"
	default:
		return fmt.Sprintf("privilege_%d", p)
	}
}
