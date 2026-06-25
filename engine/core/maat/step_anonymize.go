package maat

import (
	"context"

	"github.com/aleconstancio/talos/extensions/compliance"
)

// AnonymizeStep anonymizes PII in context items before LLM processing.
type AnonymizeStep struct {
	Anonymizer *compliance.PipelineAnonymizer
}

func (s *AnonymizeStep) Name() string { return "anonymize" }

func (s *AnonymizeStep) Run(ctx context.Context, state *AssemblyState) error {
	if s.Anonymizer == nil {
		return nil
	}

	state.TokenMaps = make(map[string]*compliance.TokenMap)

	for layerName, items := range state.Allocated {
		for i, item := range items {
			anonymized, tm := s.Anonymizer.AnonymizePrompt(item.Content)
			if tm.Len() > 0 {
				state.Allocated[layerName][i].Content = anonymized
				state.TokenMaps[layerName+":"+item.ID] = tm
			}
		}
	}

	return nil
}
