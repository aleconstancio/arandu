package agent

import (
	"context"

	"github.com/aleconstancio/thoth/go-libs/llmiface"
)

type NoOpValidator struct{}

func (NoOpValidator) Validate(_ context.Context, _ *GatewayTurnResult, _ AssembledContext) (GroundingResult, error) {
	return &noOpGroundingResult{}, nil
}

type noOpGroundingResult struct{}

func (r *noOpGroundingResult) IsValid() bool            { return true }
func (r *noOpGroundingResult) Anchors() []string         { return nil }
func (r *noOpGroundingResult) MissingAnchors() []string  { return nil }

type PermissiveGater struct{}

func (PermissiveGater) ShouldProceed(_ context.Context, _ *PipelineInput, _ AssembledContext, _ any) (*GaterResult, error) {
	return &GaterResult{ShouldProceed: true}, nil
}

type StaticPersonaSelector struct {
	Persona any
}

func (s StaticPersonaSelector) Select(_ context.Context, _ *PipelineInput) (any, error) {
	return s.Persona, nil
}

type StaticClassifier struct {
	Classification any
}

func (s StaticClassifier) Classify(_ context.Context, _ *PipelineInput) (any, error) {
	return s.Classification, nil
}

type StaticGenerator struct {
	GenerateFunc func(ctx context.Context, input *PipelineInput, assembledCtx AssembledContext, persona any, gateResult *GaterResult) (*GatewayTurnResult, error)
}

func (g StaticGenerator) Generate(ctx context.Context, input *PipelineInput, assembledCtx AssembledContext, persona any, gateResult *GaterResult) (*GatewayTurnResult, error) {
	if g.GenerateFunc != nil {
		return g.GenerateFunc(ctx, input, assembledCtx, persona, gateResult)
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
