package agent

import "context"

type AssembledContext interface {
	IsBlocked() bool
}

type GroundingResult interface {
	IsValid() bool
	Anchors() []string
	MissingAnchors() []string
}

type Ingester interface {
	Ingest(ctx context.Context, raw any) (*PipelineInput, error)
}

type Classifier interface {
	Classify(ctx context.Context, input *PipelineInput) (any, error)
}

type ContextAssembler interface {
	Assemble(ctx context.Context, input *PipelineInput) (AssembledContext, error)
}

type PersonaSelector interface {
	Select(ctx context.Context, input *PipelineInput) (any, error)
}

type Gater interface {
	ShouldProceed(ctx context.Context, input *PipelineInput, assembledCtx AssembledContext, persona any) (*GaterResult, error)
}

type Generator interface {
	Generate(ctx context.Context, input *PipelineInput, assembledCtx AssembledContext, persona any, gateResult *GaterResult) (*GatewayTurnResult, error)
}

type Validator interface {
	Validate(ctx context.Context, output *GatewayTurnResult, assembledCtx AssembledContext) (GroundingResult, error)
}

type Learner interface {
	Learn(ctx context.Context, input *PipelineInput, output *GatewayTurnResult, grounding GroundingResult) (*LearningResult, error)
}
