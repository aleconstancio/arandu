package agent

import (
	"context"

	"github.com/aleconstancio/talos/engine/intelligence"
	"github.com/aleconstancio/talos/engine/providers/llmiface"
	"github.com/aleconstancio/talos/engine/core/context"
	"github.com/aleconstancio/talos/behavior/persona"
)

type NoOpValidator struct{}

func (NoOpValidator) Validate(_ context.Context, _ *GatewayTurnResult, _ *maat.AssembledContext) (*maat.GroundingResult, error) {
	return &maat.GroundingResult{Valid: true}, nil
}

type PermissiveGater struct{}

func (PermissiveGater) ShouldProceed(_ context.Context, _ *PipelineInput, _ *maat.AssembledContext, _ *minotaur.ResolvedPersona) (*GaterResult, error) {
	return &GaterResult{ShouldProceed: true}, nil
}

type StaticPersonaSelector struct {
	Persona *minotaur.ResolvedPersona
}

func (s StaticPersonaSelector) Select(_ context.Context, _ *PipelineInput) (*minotaur.ResolvedPersona, error) {
	return s.Persona, nil
}

type StaticClassifier struct {
	Classification intelligence.DetailedClassification
}

func (s StaticClassifier) Classify(_ context.Context, _ *PipelineInput) (intelligence.DetailedClassification, error) {
	return s.Classification, nil
}

type StaticGenerator struct {
	GenerateFunc func(ctx context.Context, input *PipelineInput, assembledCtx *maat.AssembledContext, p *minotaur.ResolvedPersona, gateResult *GaterResult) (*GatewayTurnResult, error)
}

func (g StaticGenerator) Generate(ctx context.Context, input *PipelineInput, assembledCtx *maat.AssembledContext, p *minotaur.ResolvedPersona, gateResult *GaterResult) (*GatewayTurnResult, error) {
	if g.GenerateFunc != nil {
		return g.GenerateFunc(ctx, input, assembledCtx, p, gateResult)
	}
	return &GatewayTurnResult{
		ReplyText: "static reply",
		LLMCompletion: llmiface.Completion{
			Text: "static reply",
		},
	}, nil
}

var (
	_ Validator       = NoOpValidator{}
	_ Gater           = PermissiveGater{}
	_ PersonaSelector = StaticPersonaSelector{}
	_ Classifier      = StaticClassifier{}
	_ Generator       = StaticGenerator{}
)
