package agent

import (
	"context"
	"github.com/aleconstancio/thoth/go-libs/gateway"
	"github.com/aleconstancio/thoth/go-libs/intelligence"
	"github.com/aleconstancio/thoth/go-libs/maat"
	"github.com/aleconstancio/thoth/go-libs/persona"
)

type NoOpValidator struct{}

func (NoOpValidator) Validate(_ context.Context, _ *GatewayTurnResult, _ any) (*maat.GroundingResult, error) {
	return &maat.GroundingResult{Valid: true}, nil
}

type PermissiveGater struct{}

func (PermissiveGater) ShouldProceed(_ context.Context, _ *PipelineInput, _ *maat.AssembledContext, _ *persona.ResolvedPersona) (*GaterResult, error) {
	return &GaterResult{ShouldProceed: true}, nil
}

type StaticPersonaSelector struct {
	Persona persona.ResolvedPersona
}

func (s StaticPersonaSelector) Select(_ context.Context, _ *PipelineInput) (*persona.ResolvedPersona, error) {
	return &s.Persona, nil
}

type StaticClassifier struct {
	Classification *intelligence.Classification
}

func (s StaticClassifier) Classify(_ context.Context, _ *PipelineInput) (*intelligence.Classification, error) {
	return s.Classification, nil
}

type StaticGenerator struct {
	GenerateFunc func(ctx context.Context, input *PipelineInput, persona *persona.ResolvedPersona, gateResult *GaterResult) (*GatewayTurnResult, error)
}

func (g StaticGenerator) Generate(ctx context.Context, input *PipelineInput, _ *maat.AssembledContext, persona *persona.ResolvedPersona, gateResult *GaterResult) (*GatewayTurnResult, error) {
	return g.GenerateFunc(ctx, input, persona, gateResult)
}

// Compile-time interface compliance checks.
var (
	_ Validator       = (*NoOpValidator)(nil)
	_ Gater            = (*PermissiveGater)(nil)
	_ PersonaSelector = (*StaticPersonaSelector)(nil)
	_ Classifier      = (*StaticClassifier)(nil)
)
