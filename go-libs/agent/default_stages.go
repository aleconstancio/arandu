package agent

import (
	"context"
	"fmt"
)

type ingestStage struct{ ingester Ingester }

func IngestStage(ingester Ingester) Stage {
	return &ingestStage{ingester: ingester}
}

func (s *ingestStage) Name() string { return "ingest" }

func (s *ingestStage) Run(ctx context.Context, state *PipelineState) error {
	if s.ingester == nil {
		return nil
	}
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
	return &classifyStage{classifier: classifier}
}

func (s *classifyStage) Name() string { return "classify" }

func (s *classifyStage) Run(ctx context.Context, state *PipelineState) error {
	if s.classifier == nil {
		return nil
	}
	classification, err := s.classifier.Classify(ctx, state.Input)
	if err != nil {
		return fmt.Errorf("classify: %w", err)
	}
	if state.Metrics == nil {
		state.Metrics = make(map[string]any)
	}
	state.Metrics["classification"] = classification
	return nil
}

type retrieveStage struct{ assembler ContextAssembler }

func RetrieveStage(assembler ContextAssembler) Stage {
	return &retrieveStage{assembler: assembler}
}

func (s *retrieveStage) Name() string { return "retrieve" }

func (s *retrieveStage) Run(ctx context.Context, state *PipelineState) error {
	if s.assembler == nil {
		return nil
	}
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
	return &personaStage{selector: selector}
}

func (s *personaStage) Name() string { return "persona" }

func (s *personaStage) Run(ctx context.Context, state *PipelineState) error {
	if s.selector == nil {
		return nil
	}
	persona, err := s.selector.Select(ctx, state.Input)
	if err != nil {
		return fmt.Errorf("persona: %w", err)
	}
	state.Persona = persona
	return nil
}

type gateStage struct{ gater Gater }

func GateStage(gater Gater) Stage {
	return &gateStage{gater: gater}
}

func (s *gateStage) Name() string { return "gate" }

func (s *gateStage) Run(ctx context.Context, state *PipelineState) error {
	if s.gater == nil {
		return nil
	}
	gateResult, err := s.gater.ShouldProceed(ctx, state.Input, state.Context, state.Persona)
	if err != nil {
		return fmt.Errorf("gate: %w", err)
	}
	if gateResult != nil && !gateResult.ShouldProceed {
		state.Blocked = true
		state.BlockReason = gateResult.Reason
	}
	return nil
}

type generateStage struct{ generator Generator }

func GenerateStage(generator Generator) Stage {
	return &generateStage{generator: generator}
}

func (s *generateStage) Name() string { return "generate" }

func (s *generateStage) Run(ctx context.Context, state *PipelineState) error {
	if s.generator == nil {
		return fmt.Errorf("generate: no generator configured")
	}
	generated, err := s.generator.Generate(ctx, state.Input, state.Context, state.Persona, nil)
	if err != nil {
		return fmt.Errorf("generate: %w", err)
	}
	state.Generated = generated
	return nil
}

type validateStage struct{ validator Validator }

func ValidateStage(validator Validator) Stage {
	return &validateStage{validator: validator}
}

func (s *validateStage) Name() string { return "validate" }

func (s *validateStage) Run(ctx context.Context, state *PipelineState) error {
	if s.validator == nil {
		return nil
	}
	grounding, err := s.validator.Validate(ctx, state.Generated, state.Context)
	if err != nil {
		return fmt.Errorf("validate: %w", err)
	}
	state.Grounding = grounding
	return nil
}

type learnStage struct{ learner Learner }

func LearnStage(learner Learner) Stage {
	return &learnStage{learner: learner}
}

func (s *learnStage) Name() string { return "learn" }

func (s *learnStage) Run(ctx context.Context, state *PipelineState) error {
	if s.learner == nil {
		return nil
	}
	learning, err := s.learner.Learn(ctx, state.Input, state.Generated, state.Grounding)
	if err != nil {
		return fmt.Errorf("learn: %w", err)
	}
	if learning != nil {
		state.MemoryOps = learning.MemoryOps
	}
	return nil
}
