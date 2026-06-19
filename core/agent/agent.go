// Package agent provides the Thoth agent orchestration pipeline.
// It defines a 7-stage pipeline (Ingest, Classify, Retrieve, PersonaSelect,
// Gate, Generate, Validate) for processing inputs through LLM interactions
// with configurable stages and metrics collection. Learning is handled
// separately via LearningDispatcher as a post-pipeline background process.
package agent

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
)

var (
	ErrPipelineCancelled = fmt.Errorf("agent: pipeline cancelled")
	ErrNoGenerator       = fmt.Errorf("agent: no generator configured")
	ErrStageTimeout      = errors.New("agent: stage timeout")
	ErrMaxIterations     = errors.New("agent: max pipeline iterations exceeded")
)

// Agent orchestrates the full agentic intelligence pipeline.
type Agent struct {
	Ingester         Ingester
	Classifier       Classifier
	ContextAssembler ContextAssembler
	PersonaSelector  PersonaSelector
	Gater            Gater
	Generator        Generator
	Validator        Validator
	Logger           *slog.Logger
}

func (a *Agent) log() *slog.Logger {
	if a.Logger != nil {
		return a.Logger
	}
	return slog.Default()
}

// Run executes the full pipeline for a single turn.
// It constructs a Pipeline from the Agent's configured stages and delegates execution.
func (a *Agent) Run(ctx context.Context, raw any) (*TurnResult, error) {
	pipelineOpts := []PipelineOption{
		WithLogger(a.log()),
	}

	if a.Ingester != nil {
		pipelineOpts = append(pipelineOpts, WithStage(IngestStage(a.Ingester)))
	}
	if a.Classifier != nil {
		pipelineOpts = append(pipelineOpts, WithStage(ClassifyStage(a.Classifier)))
	}
	if a.ContextAssembler != nil {
		pipelineOpts = append(pipelineOpts, WithStage(RetrieveStage(a.ContextAssembler)))
	}
	if a.PersonaSelector != nil {
		pipelineOpts = append(pipelineOpts, WithStage(PersonaStage(a.PersonaSelector)))
	}
	if a.Gater != nil {
		pipelineOpts = append(pipelineOpts, WithStage(GateStage(a.Gater)))
	}
	pipelineOpts = append(pipelineOpts, WithStage(GenerateStage(a.Generator)))
	if a.Validator != nil {
		pipelineOpts = append(pipelineOpts, WithStage(ValidateStage(a.Validator)))
	}

	pipeline := NewPipeline(pipelineOpts...)
	return pipeline.Run(ctx, raw)
}

// Note on concurrency: Agent fields must not be mutated concurrently with Run.
// Run itself is safe to call from multiple goroutines once the Agent is configured.

// AgentOption configures an Agent.
type AgentOption func(*Agent)

// NewAgent creates an Agent with the given options.
// Fields not set via options default to nil (skipped in pipeline).
func NewAgent(opts ...AgentOption) *Agent {
	a := &Agent{}
	for _, opt := range opts {
		opt(a)
	}
	return a
}

// WithIngester sets the ingestion stage.
func WithIngester(i Ingester) AgentOption {
	return func(a *Agent) { a.Ingester = i }
}

// WithClassifier sets the classification stage.
func WithClassifier(c Classifier) AgentOption {
	return func(a *Agent) { a.Classifier = c }
}

// WithContextAssembler sets the context assembly stage.
func WithContextAssembler(ca ContextAssembler) AgentOption {
	return func(a *Agent) { a.ContextAssembler = ca }
}

// WithPersonaSelector sets the persona selection stage.
func WithPersonaSelector(ps PersonaSelector) AgentOption {
	return func(a *Agent) { a.PersonaSelector = ps }
}

// WithGater sets the gating stage.
func WithGater(g Gater) AgentOption {
	return func(a *Agent) { a.Gater = g }
}

// WithGenerator sets the generation stage.
func WithGenerator(g Generator) AgentOption {
	return func(a *Agent) { a.Generator = g }
}

// WithValidator sets the validation stage.
func WithValidator(v Validator) AgentOption {
	return func(a *Agent) { a.Validator = v }
}
