package prompt

import (
	"context"

	"github.com/urupedev/arandu/v2/engine/core/prompt/gating"
	"github.com/urupedev/arandu/v2/engine/core/prompt/promptcore"
)

// Re-export gating types for backward compatibility.
type RegexGate = gating.RegexGate
type OutputGate = gating.OutputGate
type OutputGateFunc = gating.OutputGateFunc
type OutputGateChain = gating.OutputGateChain

// Decision gate: a second-pass, fail-closed content gate over a calibrated
// decision model (TypeSafe Jev / System One contract — engine/providers/jev).
type DecisionGate = gating.DecisionGate
type DecisionDecider = gating.DecisionDecider
type DecisionGateOption = gating.DecisionGateOption

var DefaultInjectionPatterns = gating.DefaultInjectionPatterns
var PromptInjectionGate = gating.PromptInjectionGate
var NewRegexGate = gating.NewRegexGate
var NewOutputGateFunc = gating.NewOutputGateFunc
var NewOutputGateChain = gating.NewOutputGateChain
var NewDecisionGate = gating.NewDecisionGate
var WithDecisionGateName = gating.WithDecisionGateName
var WithDecisionQuestion = gating.WithDecisionQuestion
var WithDecisionThreshold = gating.WithDecisionThreshold
var WithDecisionStateLimit = gating.WithDecisionStateLimit

// Compile-time interface check for OutputGateFunc
var _ OutputGate = (*OutputGateFunc)(nil)

// Ensure OutputGate satisfies the prompt Gate interface where needed.
var _ interface {
	Name() string
	CheckOutput(ctx context.Context, output string, assembled *promptcore.AssembledContext) (promptcore.GateResult, error)
} = (*OutputGateFunc)(nil)
