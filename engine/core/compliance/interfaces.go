package compliance

import "context"

// Anonymizer anonymizes PII in text content
type Anonymizer interface {
	Anonymize(ctx context.Context, text string) (string, error)
}

// Validator validates that responses are grounded in context
type Validator interface {
	ValidateGrounding(ctx context.Context, response string, context []string) (bool, error)
}
