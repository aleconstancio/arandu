package guard

import (
	"context"
	"fmt"

	"github.com/aleconstancio/arandu"
)

// RuleAction defines the declarative action for a named tool or action pattern.
type RuleAction string

// Declarative rule actions.
const (
	RuleAllow   RuleAction = "allow"
	RuleDeny    RuleAction = "deny"
	RuleApprove RuleAction = "approve"
)

// PolicyGate evaluates explicit per-tool allow/deny/approve rules.
type PolicyGate struct {
	Rules map[string]RuleAction
}

var _ arandu.Gate = (*PolicyGate)(nil)

// Name returns the gate identifier.
func (g *PolicyGate) Name() string { return "policy" }

// Evaluate applies matching rules to req.
func (g *PolicyGate) Evaluate(_ context.Context, req arandu.GateRequest) (arandu.GateDecision, error) {
	if req.Tool == nil {
		return arandu.GateDecision{Kind: arandu.DecisionAllow, GateName: g.Name()}, nil
	}
	action, ok := g.Rules[req.Tool.Name]
	if !ok {
		return arandu.GateDecision{Kind: arandu.DecisionAllow, GateName: g.Name()}, nil
	}
	switch action {
	case RuleDeny:
		return arandu.GateDecision{
			Kind:     arandu.DecisionBlock,
			GateName: g.Name(),
			Reason:   fmt.Sprintf("tool %q denied by policy", req.Tool.Name),
		}, nil
	case RuleApprove:
		return arandu.GateDecision{
			Kind:     arandu.DecisionRequireHuman,
			GateName: g.Name(),
			Reason:   fmt.Sprintf("tool %q requires human approval", req.Tool.Name),
		}, nil
	default:
		return arandu.GateDecision{Kind: arandu.DecisionAllow, GateName: g.Name()}, nil
	}
}

// Chain composes multiple Gates in order, returning the first non-Allow decision.
type Chain struct {
	Gates []arandu.Gate
}

// Name returns the composite gate identifier.
func (c *Chain) Name() string { return "chain" }

// Evaluate runs each gate sequentially and returns the highest-precedence decision:
// Block > RequireHuman > Modify > Allow.
func (c *Chain) Evaluate(ctx context.Context, req arandu.GateRequest) (arandu.GateDecision, error) {
	best := arandu.GateDecision{Kind: arandu.DecisionAllow, GateName: c.Name()}
	for _, g := range c.Gates {
		if g == nil {
			continue
		}
		dec, err := g.Evaluate(ctx, req)
		if err != nil {
			return arandu.GateDecision{}, err
		}
		if dec.Kind == arandu.DecisionBlock {
			return dec, nil
		}
		if decisionRank(dec.Kind) > decisionRank(best.Kind) {
			best = dec
		}
	}
	return best, nil
}

func decisionRank(k arandu.DecisionKind) int {
	switch k {
	case arandu.DecisionBlock:
		return 3
	case arandu.DecisionRequireHuman:
		return 2
	case arandu.DecisionModify:
		return 1
	default:
		return 0
	}
}
