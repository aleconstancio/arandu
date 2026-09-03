package agent

import (
	"context"

	"github.com/aleconstancio/arandu/v2/domain"
	"github.com/aleconstancio/arandu/v2/engine/core/prompt"
)

// Ingester normalizes raw input into a PipelineInput.
// The raw parameter accepts any type — implementations are responsible for
// type assertions and validation.
type Ingester interface {
	Ingest(ctx context.Context, raw any) (*PipelineInput, error)
}

// Classifier categorizes content and performs tone analysis.
// The classification result drives downstream routing and gating decisions.
type Classifier interface {
	Classify(ctx context.Context, input *PipelineInput) (domain.Classification, error)
}

// ContextAssembler builds the assembled context for the LLM prompt
// by retrieving, deduplicating, and allocating token budget across layers.
type ContextAssembler interface {
	Assemble(ctx context.Context, input *PipelineInput) (*prompt.AssembledContext, error)
}

// PersonaSelector resolves the active identity and persona overlays
// for the current conversation participant.
type PersonaSelector interface {
	Select(ctx context.Context, input *PipelineInput) (*domain.ResolvedPersona, error)
}

// Gater decides whether the pipeline should proceed with generation.
// It evaluates input, assembled context, and resolved persona to produce
// a gate result that may block, pass, or modify the pipeline.
type Gater interface {
	ShouldProceed(ctx context.Context, input *PipelineInput, assembledCtx *prompt.AssembledContext, p *domain.ResolvedPersona) (*GateResult, error)
}

// Generator calls the LLM with tool execution support.
// It produces the raw gateway turn result which is subsequently validated
// for grounding against the assembled context.
type Generator interface {
	Generate(ctx context.Context, input *PipelineInput, assembledCtx *prompt.AssembledContext, p *domain.ResolvedPersona, gateResult *GateResult) (*GatewayTurnResult, error)
}

// Validator grounds the generated response against the assembled context,
// checking for hallucinations, off-topic content, and compliance violations.
type Validator interface {
	Validate(ctx context.Context, output *GatewayTurnResult, assembledCtx *prompt.AssembledContext) (*prompt.GroundingResult, error)
}
