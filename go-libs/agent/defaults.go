package agent

import (
	"context"
	"github.com/aleconstancio/thoth/go-libs/intelligence"
	"github.com/aleconstancio/thoth/go-libs/persona"
)

// noOpGrounding satisfies GroundingResult for NoOpValidator.
type noOpGrounding struct{}

func (noOpGrounding) IsValid() bool            { return true }
func (noOpGrounding) Anchors() []string        { return nil }
func (noOpGrounding) MissingAnchors() []string { return nil }

type NoOpValidator struct{}

func (NoOpValidator) Validate(_ context.Context, _ *GatewayTurnResult, _ AssembledContext) (GroundingResult, error) {
	return noOpGrounding{}, nil
}

type PermissiveGater struct{}

func (PermissiveGater) ShouldProceed(_ context.Context, _ *PipelineInput, _ AssembledContext, _ *persona.ResolvedPersona) (*GaterResult, error) {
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
	GenerateFunc func(ctx context.Context, input *PipelineInput, assembledCtx AssembledContext, persona *persona.ResolvedPersona, gateResult *GaterResult) (*GatewayTurnResult, error)
}

func (g StaticGenerator) Generate(ctx context.Context, input *PipelineInput, assembledCtx AssembledContext, persona *persona.ResolvedPersona, gateResult *GaterResult) (*GatewayTurnResult, error) {
	return g.GenerateFunc(ctx, input, assembledCtx, persona, gateResult)
}

// Compile-time interface compliance checks.
var (
	_ Validator       = (*NoOpValidator)(nil)
	_ Gater           = (*PermissiveGater)(nil)
	_ PersonaSelector = (*StaticPersonaSelector)(nil)
	_ Classifier      = (*StaticClassifier)(nil)
	_ Generator       = (*StaticGenerator)(nil)
	_ Learner         = (*DefaultLearner)(nil)
)
