package compliance

import "context"

// Anonymizer anonymizes PII in text content.
// This is a one-way redaction: the token map is intentionally not returned.
// The anonymized text cannot be deanonymized through this interface.
type Anonymizer interface {
	Anonymize(ctx context.Context, text string) (string, error)
}
