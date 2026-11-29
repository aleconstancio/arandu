package guard

import (
	"context"
	"fmt"

	"github.com/aleconstancio/arandu"
)

// IFCGate enforces Control-vs-Data separation: when a session has ingested
// untrusted external data (SessionTrust < TrustUserAssertion), any privileged
// tool invocation requires human approval (or is blocked in unattended mode).
type IFCGate struct {
	Unattended bool
}

var _ arandu.Gate = (*IFCGate)(nil)

// Name returns the gate identifier.
func (g *IFCGate) Name() string { return "ifc" }

// Evaluate checks session taint against the requested tool privilege.
func (g *IFCGate) Evaluate(_ context.Context, req arandu.GateRequest) (arandu.GateDecision, error) {
	if req.Action != "tool.execute" || req.Tool == nil {
		return arandu.GateDecision{Kind: arandu.DecisionAllow, GateName: g.Name()}, nil
	}
	if req.Tool.Privilege < arandu.PrivilegePrivileged {
		return arandu.GateDecision{Kind: arandu.DecisionAllow, GateName: g.Name()}, nil
	}
	if req.SessionTrust >= arandu.TrustUserAssertion {
		return arandu.GateDecision{Kind: arandu.DecisionAllow, GateName: g.Name()}, nil
	}

	reason := fmt.Sprintf("tainted session (%s) cannot invoke privileged tool %q without authorization", req.SessionTrust, req.Tool.Name)
	if g.Unattended {
		return arandu.GateDecision{
			Kind:     arandu.DecisionBlock,
			GateName: g.Name(),
			Reason:   reason,
		}, nil
	}
	return arandu.GateDecision{
		Kind:     arandu.DecisionRequireHuman,
		GateName: g.Name(),
		Reason:   reason,
	}, nil
}
