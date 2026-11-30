package probat

import (
	"context"
	"encoding/json"
	"time"
)

// DecisionKind classifies the outcome of a deterministic Gate or PolicyEngine evaluation.
type DecisionKind string

// Gate decision outcomes.
const (
	DecisionAllow        DecisionKind = "allow"
	DecisionModify       DecisionKind = "modify"
	DecisionBlock        DecisionKind = "block"
	DecisionRequireHuman DecisionKind = "require_human"
	DecisionAbstain      DecisionKind = "abstain"
)

// GateRequest describes an action or deliverable subject to deterministic policy,
// IFC, or human-confirmation gating.
type GateRequest struct {
	Scope        Scope           `json:"scope"`
	WorkID       string          `json:"work_id,omitempty"`
	RunID        string          `json:"run_id,omitempty"`
	SessionTrust TrustLevel      `json:"session_trust"`
	Action       string          `json:"action"`
	Privilege    Privilege       `json:"privilege,omitempty"`
	Arguments    json.RawMessage `json:"arguments,omitempty"`
	Artifact     *ArtifactRef    `json:"artifact,omitempty"`
	EvidenceIDs  []string        `json:"evidence_ids,omitempty"`
	ClaimIDs     []string        `json:"claim_ids,omitempty"`
	Content      string          `json:"content,omitempty"`
	Metadata     map[string]any  `json:"metadata,omitempty"`
}

// GateDecision reports whether an evaluated action or deliverable may proceed.
type GateDecision struct {
	Kind       DecisionKind   `json:"kind"`
	GateName   string         `json:"gate_name"`
	Reason     string         `json:"reason,omitempty"`
	ApprovalID string         `json:"approval_id,omitempty"`
	Metadata   map[string]any `json:"metadata,omitempty"`
}

// Gate evaluates deterministic policy, IFC, or confirmation rules before execution.
type Gate interface {
	Name() string
	Evaluate(ctx context.Context, req GateRequest) (GateDecision, error)
}

// EvalContext provides resolved evidence, claims, and authorities to a PolicyEngine.
type EvalContext struct {
	Scope        Scope       `json:"scope"`
	SessionTrust TrustLevel  `json:"session_trust"`
	Evidences    []Evidence  `json:"evidences,omitempty"`
	Claims       []Claim     `json:"claims,omitempty"`
	Authorities  []Authority `json:"authorities,omitempty"`
	AsOf         time.Time   `json:"as_of"`
}

// AuthorityResolver resolves domain normative standing for an Evidence source.
// Implementations live in domain packs, never in the kernel.
type AuthorityResolver interface {
	Resolve(ctx context.Context, ev Evidence) (Authority, error)
}

// PolicyEngine evaluates deterministic domain constraints against a Proposal and its
// resolved EvalContext, returning structured PolicyResults.
type PolicyEngine interface {
	Evaluate(ctx context.Context, prop Proposal, evalCtx EvalContext) ([]PolicyResult, error)
}

// Violation reports a deterministic post-generation verification failure.
type Violation struct {
	Code    string `json:"code"`
	Field   string `json:"field,omitempty"`
	Message string `json:"message"`
}

// Verifier checks deliverable content deterministically before commit or delivery.
type Verifier interface {
	Name() string
	Verify(ctx context.Context, output string, meta map[string]any) ([]Violation, error)
}

// Observer receives canonical runtime events.
type Observer interface {
	Emit(ctx context.Context, ev Event)
}

// Signer signs and verifies 32-byte SHA-256 digests for tamper-evident ledger entries.
type Signer interface {
	KeyID() string
	Sign(ctx context.Context, digest [32]byte) ([]byte, error)
	Verify(ctx context.Context, digest [32]byte, sig []byte) error
}
