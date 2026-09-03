package adapters

import (
	"context"
	"fmt"

	"github.com/aleconstancio/arandu/v2/domain"
	"github.com/aleconstancio/arandu/v2/engine/core/agent"
)

// PersonaAdapter wraps persona.Resolver as an agent.PersonaSelector.
type PersonaAdapter struct {
	Resolver domain.Resolver
}

func (a *PersonaAdapter) Select(ctx context.Context, input *agent.PipelineInput) (*domain.ResolvedPersona, error) {
	channelID := ""
	intent := ""
	if input != nil {
		channelID = input.ChannelID
		if input.Metadata != nil {
			intent = input.Metadata["intent"]
		}
	}
	rctx := domain.ResolveContext{
		ChannelID: channelID,
		Intent:    intent,
	}
	p, err := a.Resolver.Resolve(ctx, input.ParticipantID, rctx)
	if err != nil {
		return nil, fmt.Errorf("persona resolve: %w", err)
	}
	return p, nil
}

// StaticPersonaAdapter returns a fixed persona regardless of input.
type StaticPersonaAdapter struct {
	Persona *domain.ResolvedPersona
}

func (a *StaticPersonaAdapter) Select(_ context.Context, _ *agent.PipelineInput) (*domain.ResolvedPersona, error) {
	return a.Persona, nil
}
