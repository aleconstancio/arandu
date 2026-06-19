package maat

import "context"

// HookStep runs post-assembly hooks.
type HookStep struct{}

func (s *HookStep) Name() string { return "hook" }

func (s *HookStep) Run(ctx context.Context, state *AssemblyState) error {
	// Hooks are run by the engine after context assembly
	return nil
}
