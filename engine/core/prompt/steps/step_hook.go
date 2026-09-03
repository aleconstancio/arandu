package steps

import (
	"context"

	"github.com/aleconstancio/arandu/v2/engine/core/prompt/promptcore"
)

// NewHookStep creates a step that runs post-assembly hooks.
// The assembled context must be set in state before calling this step.
func NewHookStep(runner HookRunner, assembled *promptcore.AssembledContext) AssemblyStep {
	return &hookStep{runner: runner, assembled: assembled}
}

type hookStep struct {
	runner    HookRunner
	assembled *promptcore.AssembledContext
}

func (s *hookStep) Name() string { return "hook" }

func (s *hookStep) Run(ctx context.Context, _ *AssemblyState) error {
	for _, hook := range s.runner.PostAssemblyHooks() {
		if err := hook.AfterAssembly(ctx, s.assembled); err != nil {
			s.runner.Logger().Error("post-assembly hook failed",
				"hook", hook.Name(),
				"error", err,
				"audit_id", s.assembled.AuditID,
			)
			// Hooks are non-blocking, log and continue
		}
	}
	return nil
}
