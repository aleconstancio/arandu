package goal

import "context"

// GateDecision is a deterministic gate's answer to an auditor verdict.
type GateDecision string

const (
	// GateAllow lets the auditor verdict stand.
	GateAllow GateDecision = "allow"
	// GateAsk stops the goal until a human approves it.
	GateAsk GateDecision = "ask"
	// GateBlock stops the goal and requires human approval to continue.
	GateBlock GateDecision = "block"
)

// GateResult is what a gate returns for one step.
type GateResult struct {
	Decision GateDecision `json:"decision"`
	Reason   string       `json:"reason,omitempty"`
}

// Gate is a deterministic check that outranks the auditor. It may veto a
// completion or force a goal to wait for approval, but it can never turn a
// non-done verdict into done. An empty decision is treated as GateAllow.
type Gate interface {
	Review(ctx context.Context, g *Goal, verdict Verdict) GateResult
}

// GateFunc adapts a function to Gate.
type GateFunc func(ctx context.Context, g *Goal, verdict Verdict) GateResult

// Review implements Gate.
func (f GateFunc) Review(ctx context.Context, g *Goal, verdict Verdict) GateResult {
	if f == nil {
		return GateResult{Decision: GateAllow}
	}
	return f(ctx, g, verdict)
}
