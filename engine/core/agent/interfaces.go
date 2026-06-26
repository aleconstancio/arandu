package agent

import (
	"context"

	"github.com/aleconstancio/talos/engine/core/classification"
	"github.com/aleconstancio/talos/engine/core/prompt"
	"github.com/aleconstancio/talos/engine/core/persona"
)

type Ingester interface {
	Ingest(ctx context.Context, raw any) (*PipelineInput, error)
}

type Classifier interface {
	Classify(ctx context.Context, input *PipelineInput) (classification.Classification, error)
}

type ContextAssembler interface {
	Assemble(ctx context.Context, input *PipelineInput) (*prompt.AssembledContext, error)
}

type PersonaSelector interface {
	Select(ctx context.Context, input *PipelineInput) (*persona.ResolvedPersona, error)
}

type Gater interface {
	ShouldProceed(ctx context.Context, input *PipelineInput, assembledCtx *prompt.AssembledContext, p *persona.ResolvedPersona) (*GaterResult, error)
}

type Generator interface {
	Generate(ctx context.Context, input *PipelineInput, assembledCtx *prompt.AssembledContext, p *persona.ResolvedPersona, gateResult *GaterResult) (*GatewayTurnResult, error)
}

type Validator interface {
	Validate(ctx context.Context, output *GatewayTurnResult, assembledCtx *prompt.AssembledContext) (*prompt.GroundingResult, error)
}
