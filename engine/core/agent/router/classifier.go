package router

import "context"

// Classification is a classifier verdict for one task.
type Classification struct {
	Category   Category `json:"category"`
	Confidence float64  `json:"confidence"`
}

// Classifier categorizes a task. Implementations must honor context
// cancellation: the router applies Config.Timeout to every call. Classifiers
// may perform their own I/O; the router itself never does.
type Classifier interface {
	Classify(ctx context.Context, task string) (Classification, error)
}

// ClassifierFunc adapts a function to Classifier.
type ClassifierFunc func(ctx context.Context, task string) (Classification, error)

// Classify calls f.
func (f ClassifierFunc) Classify(ctx context.Context, task string) (Classification, error) {
	return f(ctx, task)
}
