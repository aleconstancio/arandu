package agent

import (
	"context"
	"github.com/aleconstancio/thoth/go-libs/identity"
	"github.com/aleconstancio/thoth/go-libs/intelligence"
	"github.com/aleconstancio/thoth/go-libs/persona"
)

// AssembledContext is the context assembled for a turn.
// Implementations: maat.AssembledContext.
type AssembledContext interface {
	IsBlocked() bool
}

// GroundingResult is the validation result of a turn.
// Implementations: maat.GroundingResult.
type GroundingResult interface {
	IsValid() bool
	Anchors() []string
	MissingAnchors() []string
}

type Ingester interface {
	Ingest(ctx context.Context, raw any) (*PipelineInput, error)
}

type Classifier interface {
	Classify(ctx context.Context, input *PipelineInput) (*intelligence.Classification, error)
}

type ContextAssembler interface {
	Assemble(ctx context.Context, input *PipelineInput) (AssembledContext, error)
}

type PersonaSelector interface {
	Select(ctx context.Context, input *PipelineInput) (*persona.ResolvedPersona, error)
}

type Gater interface {
	ShouldProceed(ctx context.Context, input *PipelineInput, assembledCtx AssembledContext, p *persona.ResolvedPersona) (*GaterResult, error)
}

type Generator interface {
	Generate(ctx context.Context, input *PipelineInput, assembledCtx AssembledContext, p *persona.ResolvedPersona, gateResult *GaterResult) (*GatewayTurnResult, error)
}

type Validator interface {
	Validate(ctx context.Context, output *GatewayTurnResult, assembledCtx AssembledContext) (GroundingResult, error)
}

type Learner interface {
	Learn(ctx context.Context, input *PipelineInput, output *GatewayTurnResult, grounding GroundingResult) (*LearningResult, error)
}

type StanceLearner interface {
	LearnStances(ctx context.Context, stances []identity.StanceEvent) error
}
