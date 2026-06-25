package agent

import (
	"context"

	"github.com/aleconstancio/talos/engine/intelligence"
	"github.com/aleconstancio/talos/engine/core/maat"
	"github.com/aleconstancio/talos/engine/core/persona"
)

type Ingester interface {
	Ingest(ctx context.Context, raw any) (*PipelineInput, error)
}

type Classifier interface {
	Classify(ctx context.Context, input *PipelineInput) (intelligence.DetailedClassification, error)
}

type ContextAssembler interface {
	Assemble(ctx context.Context, input *PipelineInput) (*maat.AssembledContext, error)
}

type PersonaSelector interface {
	Select(ctx context.Context, input *PipelineInput) (*persona.ResolvedPersona, error)
}

type Gater interface {
	ShouldProceed(ctx context.Context, input *PipelineInput, assembledCtx *maat.AssembledContext, p *persona.ResolvedPersona) (*GaterResult, error)
}

type Generator interface {
	Generate(ctx context.Context, input *PipelineInput, assembledCtx *maat.AssembledContext, p *persona.ResolvedPersona, gateResult *GaterResult) (*GatewayTurnResult, error)
}

type Validator interface {
	Validate(ctx context.Context, output *GatewayTurnResult, assembledCtx *maat.AssembledContext) (*maat.GroundingResult, error)
}
