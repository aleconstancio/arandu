// Package steps provides the assembly step implementations for the prompt engine pipeline.
package steps

import (
	"context"
	"log/slog"

	"github.com/aleconstancio/arandu/v2/engine/core/errors"
	"github.com/aleconstancio/arandu/v2/engine/core/prompt/promptcore"
)

// AssemblyStep is a single step in the context assembly pipeline.
type AssemblyStep interface {
	Name() string
	Run(ctx context.Context, state *AssemblyState) error
}

// AssemblyState holds the mutable state passed between pipeline steps.
type AssemblyState struct {
	Blueprint          promptcore.Blueprint
	Params             map[string]string
	ModelContextWindow int
	ResponseReserve    int
	AssemblyBudget     int
	Retrieved          map[string][]promptcore.ContextItem
	Deduped            map[string][]promptcore.ContextItem
	Allocated          map[string][]promptcore.ContextItem
	TokenUsage         map[string]int
	Truncated          []string
	BudgetReport       promptcore.BudgetReport
	GateResults        []promptcore.GateResult
	Blocked            bool
	AuditID            string
	Prompt             string
	Preamble           string
}

// StepChain runs a sequence of assembly steps.
type StepChain struct {
	steps []AssemblyStep
}

// NewStepChain creates a new step chain.
func NewStepChain(steps ...AssemblyStep) *StepChain {
	return &StepChain{steps: steps}
}

// Run executes all steps in sequence.
func (c *StepChain) Run(ctx context.Context, state *AssemblyState) error {
	for _, step := range c.steps {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		if err := step.Run(ctx, state); err != nil {
			return errors.E("StepChain.Run", "step "+step.Name()+" failed", err)
		}
	}
	return nil
}

// HookRunner is the interface that Engine must satisfy for hookStep.
// Defined here to avoid importing the root prompt package (which would create a cycle).
type HookRunner interface {
	Logger() *slog.Logger
	PostAssemblyHooks() []PostAssemblyHook
}

// PostAssemblyHook is a minimal interface for hooks that run after assembly.
type PostAssemblyHook interface {
	Name() string
	AfterAssembly(ctx context.Context, assembled *promptcore.AssembledContext) error
}
