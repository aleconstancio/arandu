// Package classification defines the core types for content classification.
// This package provides the foundation types that the agent pipeline uses
// for classification results, without depending on specific implementations.
package classification

import "context"

// Category represents a content classification category.
type Category string

// ToneProfile captures emotional tone characteristics of a message.
type ToneProfile struct {
	Intensity float64 `json:"intensity"` // 0.0 to 1.0 (Caps/!)
	Euphoria  float64 `json:"euphoria"`  // 0.0 to 1.0 (Laughs/Hype)
	Conflict  float64 `json:"conflict"`  // 0.0 to 1.0 (Negative triggers)
}

// Classification represents the result of classifying a message.
type Classification struct {
	Primary    Category         `json:"primary"`
	Categories []Category      `json:"categories"`
	Scores     map[Category]int `json:"scores"`
	Tone       ToneProfile      `json:"tone"`
}

// Classifier classifies messages into categories with tone analysis.
type Classifier interface {
	Classify(ctx context.Context, content string) (Classification, error)
}
