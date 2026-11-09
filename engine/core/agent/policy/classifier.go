package policy

import "context"

// Classification is a classifier verdict for one request. Only EffectAllow and
// EffectAsk are meaningful: the classifier may confirm a routine allow or
// require human approval, but it never denies and never overrides a rule deny.
type Classification struct {
	Effect Effect `json:"effect"`
	Reason string `json:"reason,omitempty"`
}

// Classifier routes a request between allow and ask. Implementations must honor
// context cancellation: Gate applies a timeout to every call. A nil Classifier
// disables classification, leaving the static rule decision unchanged.
type Classifier interface {
	Classify(ctx context.Context, req Request) (Classification, error)
}

// ClassifierFunc adapts a function to Classifier.
type ClassifierFunc func(ctx context.Context, req Request) (Classification, error)

// Classify calls f. A nil f reports no classification.
func (f ClassifierFunc) Classify(ctx context.Context, req Request) (Classification, error) {
	if f == nil {
		return Classification{}, nil
	}
	return f(ctx, req)
}
