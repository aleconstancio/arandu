package steps

import (
	"context"

	"github.com/aleconstancio/arandu/v2/engine/core/errors"
	"github.com/aleconstancio/arandu/v2/engine/core/prompt/promptcore"
)

// GateStep runs pre-flight compliance gates.
type GateStep struct{}

func (s *GateStep) Name() string { return "gate" }

func (s *GateStep) Run(ctx context.Context, state *AssemblyState) error {
	state.GateResults = nil
	state.Blocked = false

	for _, gate := range state.Blueprint.Gates {
		result, err := gate.Check(ctx, state.Allocated)
		if err != nil {
			return errors.E("GateStep.Run", "gate "+gate.Name()+" failed", err)
		}
		state.GateResults = append(state.GateResults, result)
		if result.Status == promptcore.GateBlock {
			state.Blocked = true
			break
		}
	}
	return nil
}
