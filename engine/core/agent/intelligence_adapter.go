package agent

import (
	"context"

	"github.com/aleconstancio/arandu/v2/domain"
	"github.com/aleconstancio/arandu/v2/engine/intelligence"
)

// IntelligenceClassifier wraps a low-level intelligence.Classifier to implement
// the agent.Classifier interface.
type IntelligenceClassifier struct {
	classifier intelligence.Classifier
}

// NewIntelligenceClassifier creates a new adapter for any intelligence.Classifier.
func NewIntelligenceClassifier(c intelligence.Classifier) *IntelligenceClassifier {
	return &IntelligenceClassifier{classifier: c}
}

// Classify implements the agent.Classifier interface by matching incoming text content.
func (ic *IntelligenceClassifier) Classify(_ context.Context, input *PipelineInput) (domain.Classification, error) {
	if input == nil {
		return domain.Classification{}, nil
	}
	result := ic.classifier.ClassifyDetailed(input.Content)
	return domain.Classification{
		Primary:    domain.Category(result.Primary),
		Categories: toCategories(result.Categories),
		Scores:     toScores(result.Scores),
		Tone: domain.ToneProfile{
			Intensity: result.Tone.Intensity,
			Euphoria:  result.Tone.Euphoria,
			Conflict:  result.Tone.Conflict,
		},
	}, nil
}

// DefaultIntelligenceClassifier implements agent.Classifier using the global,
// out-of-the-box PT-BR dictionary classification package functions.
type DefaultIntelligenceClassifier struct{}

// NewDefaultIntelligenceClassifier returns a preconfigured classifier stage.
func NewDefaultIntelligenceClassifier() Classifier {
	return DefaultIntelligenceClassifier{}
}

// Classify implements the agent.Classifier interface using global pillars.
func (DefaultIntelligenceClassifier) Classify(_ context.Context, input *PipelineInput) (domain.Classification, error) {
	if input == nil {
		return domain.Classification{}, nil
	}
	result := intelligence.ClassifyDetailed(input.Content)
	return domain.Classification{
		Primary:    domain.Category(result.Primary),
		Categories: toCategories(result.Categories),
		Scores:     toScores(result.Scores),
		Tone: domain.ToneProfile{
			Intensity: result.Tone.Intensity,
			Euphoria:  result.Tone.Euphoria,
			Conflict:  result.Tone.Conflict,
		},
	}, nil
}

// toCategories converts intelligence.Category slice to classification.Category slice.
func toCategories(cats []intelligence.Category) []domain.Category {
	result := make([]domain.Category, len(cats))
	for i, c := range cats {
		result[i] = domain.Category(c)
	}
	return result
}

// toScores converts intelligence.Category-keyed map to domain.Category-keyed map.
func toScores(scores map[intelligence.Category]int) map[domain.Category]int {
	result := make(map[domain.Category]int, len(scores))
	for k, v := range scores {
		result[domain.Category(k)] = v
	}
	return result
}

var (
	_ Classifier = (*IntelligenceClassifier)(nil)
	_ Classifier = DefaultIntelligenceClassifier{}
)
