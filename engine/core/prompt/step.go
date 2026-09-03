package prompt

import (
	"github.com/aleconstancio/arandu/v2/engine/core/prompt/steps"
)

// Re-export step types for backward compatibility.
type AssemblyStep = steps.AssemblyStep
type AssemblyState = steps.AssemblyState
type StepChain = steps.StepChain
type PreambleStep = steps.PreambleStep
type RetrieveStep = steps.RetrieveStep
type DedupStep = steps.DedupStep
type AllocateStep = steps.AllocateStep
type GateStep = steps.GateStep
type RenderStep = steps.RenderStep
type AnonymizeStep = steps.AnonymizeStep

var NewStepChain = steps.NewStepChain
var NewHookStep = steps.NewHookStep
