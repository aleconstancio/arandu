package agent

import (
	"context"

	"github.com/aleconstancio/arandu/v2/domain"
	"github.com/aleconstancio/arandu/v2/engine/core/prompt"
)

type NoOpValidator struct{}

func (NoOpValidator) Validate(_ context.Context, _ *GatewayTurnResult, _ *prompt.AssembledContext) (*prompt.GroundingResult, error) {
	return &prompt.GroundingResult{Valid: true}, nil
}

type PermissiveGater struct{}

func (PermissiveGater) ShouldProceed(_ context.Context, _ *PipelineInput, _ *prompt.AssembledContext, _ *domain.ResolvedPersona) (*GateResult, error) {
	return &GateResult{ShouldProceed: true}, nil
}

type StaticPersonaSelector struct {
	Persona *domain.ResolvedPersona
}

func (s StaticPersonaSelector) Select(_ context.Context, _ *PipelineInput) (*domain.ResolvedPersona, error) {
	return s.Persona, nil
}

type StaticClassifier struct {
	Classification domain.Classification
}

func (s StaticClassifier) Classify(_ context.Context, _ *PipelineInput) (domain.Classification, error) {
	return s.Classification, nil
}

type StaticGenerator struct {
	GenerateFunc func(ctx context.Context, input *PipelineInput, assembledCtx *prompt.AssembledContext, p *domain.ResolvedPersona, gateResult *GateResult) (*GatewayTurnResult, error)
}

func (g StaticGenerator) Generate(ctx context.Context, input *PipelineInput, assembledCtx *prompt.AssembledContext, p *domain.ResolvedPersona, gateResult *GateResult) (*GatewayTurnResult, error) {
	if g.GenerateFunc != nil {
		return g.GenerateFunc(ctx, input, assembledCtx, p, gateResult)
	}
	return &GatewayTurnResult{
		ReplyText: "static reply",
		Completion: domain.Completion{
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
