package steps

import (
	"context"

	"github.com/aleconstancio/arandu/v2/engine/core/compliance"
)

// AnonymizeStep anonymizes PII in context items before LLM processing.
type AnonymizeStep struct {
	Anonymizer compliance.Anonymizer
}

func (s *AnonymizeStep) Name() string { return "anonymize" }

func (s *AnonymizeStep) Run(ctx context.Context, state *AssemblyState) error {
	if s.Anonymizer == nil {
		return nil
	}

	for layerName, items := range state.Allocated {
		for i, item := range items {
			anonymized, err := s.Anonymizer.Anonymize(ctx, item.Content)
			if err != nil {
				return err
			}
			state.Allocated[layerName][i].Content = anonymized
		}
	}

	return nil
}
