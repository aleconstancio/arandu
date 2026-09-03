package agent

import (
	"context"
	"testing"

	"github.com/aleconstancio/arandu/v2/domain"
	"github.com/aleconstancio/arandu/v2/engine/core/prompt"
)

type benchIngester struct{}

func (b *benchIngester) Ingest(_ context.Context, _ any) (*PipelineInput, error) {
	return &PipelineInput{TurnID: "bench", Content: "test input"}, nil
}

type benchClassifier struct{}

func (b *benchClassifier) Classify(_ context.Context, _ *PipelineInput) (domain.Classification, error) {
	return domain.Classification{Primary: "bench"}, nil
}

type benchAssembler struct{}

func (b *benchAssembler) Assemble(_ context.Context, _ *PipelineInput) (*prompt.AssembledContext, error) {
	return &prompt.AssembledContext{Blocked: false}, nil
}

type benchPersonaSelector struct{}

func (b *benchPersonaSelector) Select(_ context.Context, _ *PipelineInput) (*domain.ResolvedPersona, error) {
	return &domain.ResolvedPersona{}, nil
}

type benchGater struct{}

func (b *benchGater) ShouldProceed(_ context.Context, _ *PipelineInput, _ *prompt.AssembledContext, _ *domain.ResolvedPersona) (*GateResult, error) {
	return &GateResult{ShouldProceed: true}, nil
}

type benchGenerator struct{}

func (b *benchGenerator) Generate(_ context.Context, _ *PipelineInput, _ *prompt.AssembledContext, _ *domain.ResolvedPersona, _ *GateResult) (*GatewayTurnResult, error) {
	return &GatewayTurnResult{ReplyText: "bench response"}, nil
}

type benchValidator struct{}

func (b *benchValidator) Validate(_ context.Context, _ *GatewayTurnResult, _ *prompt.AssembledContext) (*prompt.GroundingResult, error) {
	return &prompt.GroundingResult{Valid: true}, nil
}

func BenchmarkPipeline_Simple(b *testing.B) {
	pipeline := NewPipeline(
		WithStage(IngestStage(&benchIngester{})),
		WithStage(GenerateStage(&benchGenerator{})),
	)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pipeline.Run(context.Background(), "test input")
	}
}

func BenchmarkPipeline_Full(b *testing.B) {
	pipeline := NewPipeline(
		WithStage(IngestStage(&benchIngester{})),
		WithStage(ClassifyStage(&benchClassifier{})),
		WithStage(RetrieveStage(&benchAssembler{})),
		WithStage(PersonaStage(&benchPersonaSelector{})),
		WithStage(GateStage(&benchGater{})),
		WithStage(GenerateStage(&benchGenerator{})),
		WithStage(ValidateStage(&benchValidator{})),
	)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pipeline.Run(context.Background(), "test input")
	}
}

func BenchmarkPipeline_WithMetrics(b *testing.B) {
	pipeline := NewPipeline(
		WithStage(IngestStage(&benchIngester{})),
		WithStage(ClassifyStage(&benchClassifier{})),
		WithStage(RetrieveStage(&benchAssembler{})),
		WithStage(PersonaStage(&benchPersonaSelector{})),
		WithStage(GateStage(&benchGater{})),
		WithStage(GenerateStage(&benchGenerator{})),
		WithStage(ValidateStage(&benchValidator{})),
		WithMetrics(&NoOpMetricsCollector{}),
	)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pipeline.Run(context.Background(), "test input")
	}
}

func BenchmarkPipeline_WithLogger(b *testing.B) {
	pipeline := NewPipeline(
		WithStage(IngestStage(&benchIngester{})),
		WithStage(GenerateStage(&benchGenerator{})),
	)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pipeline.Run(context.Background(), "test input")
	}
}
