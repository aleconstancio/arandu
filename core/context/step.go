package maat

import (
	"context"

	"github.com/aleconstancio/thoth/go-libs/compliance"
	"github.com/aleconstancio/thoth/go-libs/util/errors"
)

// AssemblyStep is a single step in the context assembly pipeline.
type AssemblyStep interface {
	Name() string
	Run(ctx context.Context, state *AssemblyState) error
}

// AssemblyState holds the mutable state passed between pipeline steps.
type AssemblyState struct {
	Blueprint          Blueprint
	Params             map[string]string
	ModelContextWindow int
	ResponseReserve    int
	AssemblyBudget     int
	Retrieved          map[string][]ContextItem
	Deduped            map[string][]ContextItem
	Allocated          map[string][]ContextItem
	TokenUsage         map[string]int
	Truncated          []string
	BudgetReport       BudgetReport
	GateResults        []GateResult
	Blocked            bool
	AuditID            string
	Prompt             string
	Preamble           string
	TokenMaps          map[string]*compliance.TokenMap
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
