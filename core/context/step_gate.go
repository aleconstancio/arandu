package maat

import (
	"context"

	"github.com/aleconstancio/thoth/go-libs/util/errors"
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
		if result.Status == GateBlock {
			state.Blocked = true
			break
		}
	}
	return nil
}
