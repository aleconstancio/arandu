package prompt

import (
	"context"

	"github.com/aleconstancio/arandu/v2/engine/core/prompt/gating"
	"github.com/aleconstancio/arandu/v2/engine/core/prompt/promptcore"
)

// Re-export gating types for backward compatibility.
type RegexGate = gating.RegexGate
type OutputGate = gating.OutputGate
type OutputGateFunc = gating.OutputGateFunc
type OutputGateChain = gating.OutputGateChain

var DefaultInjectionPatterns = gating.DefaultInjectionPatterns
var PromptInjectionGate = gating.PromptInjectionGate
var NewRegexGate = gating.NewRegexGate
var NewOutputGateFunc = gating.NewOutputGateFunc
var NewOutputGateChain = gating.NewOutputGateChain

// Compile-time interface check for OutputGateFunc
var _ OutputGate = (*OutputGateFunc)(nil)

// Ensure OutputGate satisfies the prompt Gate interface where needed.
var _ interface {
	Name() string
	CheckOutput(ctx context.Context, output string, assembled *promptcore.AssembledContext) (promptcore.GateResult, error)
} = (*OutputGateFunc)(nil)
