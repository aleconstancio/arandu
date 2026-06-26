package agent

import (
	"context"

	"github.com/aleconstancio/talos/engine/core/classification"
	"github.com/aleconstancio/talos/engine/core/prompt"
	"github.com/aleconstancio/talos/engine/core/persona"
	"github.com/aleconstancio/talos/engine/providers/llmiface"
)

type NoOpValidator struct{}

func (NoOpValidator) Validate(_ context.Context, _ *GatewayTurnResult, _ *prompt.AssembledContext) (*prompt.GroundingResult, error) {
	return &prompt.GroundingResult{Valid: true}, nil
}

type PermissiveGater struct{}

func (PermissiveGater) ShouldProceed(_ context.Context, _ *PipelineInput, _ *prompt.AssembledContext, _ *persona.ResolvedPersona) (*GaterResult, error) {
	return &GaterResult{ShouldProceed: true}, nil
}

type StaticPersonaSelector struct {
	Persona *persona.ResolvedPersona
}

func (s StaticPersonaSelector) Select(_ context.Context, _ *PipelineInput) (*persona.ResolvedPersona, error) {
	return s.Persona, nil
}

type StaticClassifier struct {
	Classification classification.Classification
}

func (s StaticClassifier) Classify(_ context.Context, _ *PipelineInput) (classification.Classification, error) {
	return s.Classification, nil
}

type StaticGenerator struct {
	GenerateFunc func(ctx context.Context, input *PipelineInput, assembledCtx *prompt.AssembledContext, p *persona.ResolvedPersona, gateResult *GaterResult) (*GatewayTurnResult, error)
}

func (g StaticGenerator) Generate(ctx context.Context, input *PipelineInput, assembledCtx *prompt.AssembledContext, p *persona.ResolvedPersona, gateResult *GaterResult) (*GatewayTurnResult, error) {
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
