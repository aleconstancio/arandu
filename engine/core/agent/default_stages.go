// Package agent provides pipeline stages for processing messages through
// a series of transformations.
//
// State Contracts:
// Each stage declares what PipelineState fields it reads and writes.
// Stages must not read fields written by downstream stages.
// Stages must not write fields read by upstream stages (except for intentional overrides).
package agent

import (
	"context"
	"fmt"
)

// nilSafeStage wraps a Stage so that Run is a no-op when the inner stage is nil.
type nilSafeStage struct {
	inner Stage
	name  string
}

func (s *nilSafeStage) Name() string { return s.name }

func (s *nilSafeStage) Run(ctx context.Context, state *PipelineState) error {
	if s.inner == nil {
		return nil
	}
	return s.inner.Run(ctx, state)
}

type ingestStage struct{ ingester Ingester }

func IngestStage(ingester Ingester) Stage {
	if ingester == nil {
		return &nilSafeStage{name: "ingest"}
	}
	return &ingestStage{ingester: ingester}
}

func (s *ingestStage) Name() string { return "ingest" }

// Run transforms raw input into structured PipelineInput and sets the TurnID.
//
// State contract:
//
//	Reads:  Metrics["raw"]
//	Writes: Input, TurnID
func (s *ingestStage) Run(ctx context.Context, state *PipelineState) error {
	raw, ok := state.Metrics["raw"]
	if !ok {
		return fmt.Errorf("ingest stage: metric 'raw' not found")
	}
	input, err := s.ingester.Ingest(ctx, raw)
	if err != nil {
		return fmt.Errorf("ingest: %w", err)
	}
	state.Input = input
	state.TurnID = input.TurnID
	return nil
}

type classifyStage struct{ classifier Classifier }

func ClassifyStage(classifier Classifier) Stage {
	if classifier == nil {
		return &nilSafeStage{name: "classify"}
	}
	return &classifyStage{classifier: classifier}
}

func (s *classifyStage) Name() string { return "classify" }

// Run classifies the input and stores the classification result in state.
//
// State contract:
//
//	Reads:  Input
//	Writes: Classification
func (s *classifyStage) Run(ctx context.Context, state *PipelineState) error {
	classification, err := s.classifier.Classify(ctx, state.Input)
	if err != nil {
		return fmt.Errorf("classify: %w", err)
	}
	state.Classification = classification
	return nil
}

type retrieveStage struct{ assembler ContextAssembler }

func RetrieveStage(assembler ContextAssembler) Stage {
	if assembler == nil {
		return &nilSafeStage{name: "retrieve"}
	}
	return &retrieveStage{assembler: assembler}
}

func (s *retrieveStage) Name() string { return "retrieve" }

// Run assembles context from the input. If the context is blocked, sets Blocked flag.
//
// State contract:
//
//	Reads:  Input
//	Writes: Context, Blocked
func (s *retrieveStage) Run(ctx context.Context, state *PipelineState) error {
	assembled, err := s.assembler.Assemble(ctx, state.Input)
	if err != nil {
		return fmt.Errorf("retrieve: %w", err)
	}
	if assembled != nil && assembled.IsBlocked() {
		state.Blocked = true
		return nil
	}
	state.Context = assembled
	return nil
}

type personaStage struct{ selector PersonaSelector }

func PersonaStage(selector PersonaSelector) Stage {
	if selector == nil {
		return &nilSafeStage{name: "persona"}
	}
	return &personaStage{selector: selector}
}

func (s *personaStage) Name() string { return "persona" }

// Run selects a persona based on the input.
//
// State contract:
//
//	Reads:  Input
//	Writes: Persona
func (s *personaStage) Run(ctx context.Context, state *PipelineState) error {
	p, err := s.selector.Select(ctx, state.Input)
	if err != nil {
		return fmt.Errorf("persona: %w", err)
	}
	state.Persona = p
	return nil
}

type gateStage struct{ gater Gater }

func GateStage(gater Gater) Stage {
	if gater == nil {
		return &nilSafeStage{name: "gate"}
	}
	return &gateStage{gater: gater}
}

func (s *gateStage) Name() string { return "gate" }

// Run evaluates whether the pipeline should proceed based on input, context, and persona.
//
// State contract:
//
//	Reads:  Input, Context, Persona
//	Writes: GateResult, Gated, GateReason
func (s *gateStage) Run(ctx context.Context, state *PipelineState) error {
	gateResult, err := s.gater.ShouldProceed(ctx, state.Input, state.Context, state.Persona)
	if err != nil {
		return fmt.Errorf("gate: %w", err)
	}
	state.GateResult = gateResult
	if gateResult != nil && !gateResult.ShouldProceed {
		state.Gated = true
		state.GateReason = gateResult.Reason
	}
	return nil
}

type generateStage struct{ generator Generator }

func GenerateStage(generator Generator) Stage {
	return &generateStage{generator: generator}
}

func (s *generateStage) Name() string { return "generate" }

// Run generates a response using the input, context, persona, and gate result.
//
// State contract:
//
//	Reads:  Input, Context, Persona, GateResult
//	Writes: Generated
func (s *generateStage) Run(ctx context.Context, state *PipelineState) error {
	if s.generator == nil {
		return ErrNoGenerator
	}
	generated, err := s.generator.Generate(ctx, state.Input, state.Context, state.Persona, state.GateResult)
	if err != nil {
		return fmt.Errorf("generate: %w", err)
	}
	state.Generated = generated
	return nil
}

type validateStage struct{ validator Validator }

func ValidateStage(validator Validator) Stage {
	if validator == nil {
		return &nilSafeStage{name: "validate"}
	}
	return &validateStage{validator: validator}
}

func (s *validateStage) Name() string { return "validate" }

// Run validates the generated response against the context for grounding.
//
// State contract:
//
//	Reads:  Generated, Context
//	Writes: Validation
func (s *validateStage) Run(ctx context.Context, state *PipelineState) error {
	grounding, err := s.validator.Validate(ctx, state.Generated, state.Context)
	if err != nil {
		return fmt.Errorf("validate: %w", err)
	}
	state.Validation = grounding
	return nil
}

var (
	_ Stage = (*ingestStage)(nil)
	_ Stage = (*classifyStage)(nil)
	_ Stage = (*retrieveStage)(nil)
	_ Stage = (*personaStage)(nil)
	_ Stage = (*gateStage)(nil)
	_ Stage = (*generateStage)(nil)
	_ Stage = (*validateStage)(nil)
)
