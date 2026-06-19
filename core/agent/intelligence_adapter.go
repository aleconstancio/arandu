package agent

import (
	"context"

	"github.com/aleconstancio/thoth/go-libs/intelligence"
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
func (ic *IntelligenceClassifier) Classify(_ context.Context, input *PipelineInput) (intelligence.DetailedClassification, error) {
	if input == nil {
		return intelligence.DetailedClassification{}, nil
	}
	return ic.classifier.ClassifyDetailed(input.Content), nil
}

// DefaultIntelligenceClassifier implements agent.Classifier using the global,
// out-of-the-box PT-BR dictionary classification package functions.
type DefaultIntelligenceClassifier struct{}

// NewDefaultIntelligenceClassifier returns a preconfigured classifier stage.
func NewDefaultIntelligenceClassifier() Classifier {
	return DefaultIntelligenceClassifier{}
}

// Classify implements the agent.Classifier interface using global pillars.
func (DefaultIntelligenceClassifier) Classify(_ context.Context, input *PipelineInput) (intelligence.DetailedClassification, error) {
	if input == nil {
		return intelligence.DetailedClassification{}, nil
	}
	return intelligence.ClassifyDetailed(input.Content), nil
}

var (
	_ Classifier = (*IntelligenceClassifier)(nil)
	_ Classifier = DefaultIntelligenceClassifier{}
)
