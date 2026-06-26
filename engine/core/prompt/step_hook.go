package prompt

import "context"

// NewHookStep creates a step that runs post-assembly hooks.
// The assembled context must be set in state before calling this step.
func NewHookStep(e *Engine, assembled *AssembledContext) AssemblyStep {
	return &hookStep{engine: e, assembled: assembled}
}

type hookStep struct {
	engine    *Engine
	assembled *AssembledContext
}

func (s *hookStep) Name() string { return "hook" }

func (s *hookStep) Run(ctx context.Context, _ *AssemblyState) error {
	for _, hook := range s.engine.PostAssemblyHooks {
		if err := hook.AfterAssembly(ctx, s.assembled); err != nil {
			s.engine.Logger.Error("post-assembly hook failed",
				"hook", hook.Name(),
				"error", err,
				"audit_id", s.assembled.AuditID,
			)
			// Hooks are non-blocking, log and continue
		}
	}
	return nil
}
