package agent

import (
	"context"

	"github.com/aleconstancio/talos/domain"
	"github.com/aleconstancio/talos/engine/core/prompt"
)

type Ingester interface {
	Ingest(ctx context.Context, raw any) (*PipelineInput, error)
}

type Classifier interface {
	Classify(ctx context.Context, input *PipelineInput) (domain.Classification, error)
}

type ContextAssembler interface {
	Assemble(ctx context.Context, input *PipelineInput) (*prompt.AssembledContext, error)
}

type PersonaSelector interface {
	Select(ctx context.Context, input *PipelineInput) (*domain.ResolvedPersona, error)
}

type Gater interface {
	ShouldProceed(ctx context.Context, input *PipelineInput, assembledCtx *prompt.AssembledContext, p *domain.ResolvedPersona) (*GateResult, error)
}

type Generator interface {
	Generate(ctx context.Context, input *PipelineInput, assembledCtx *prompt.AssembledContext, p *domain.ResolvedPersona, gateResult *GateResult) (*GatewayTurnResult, error)
}

type Validator interface {
	Validate(ctx context.Context, output *GatewayTurnResult, assembledCtx *prompt.AssembledContext) (*prompt.GroundingResult, error)
}
