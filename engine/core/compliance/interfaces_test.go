package compliance

import (
	"context"
	"testing"
)

// mockAnonymizer is a test double for the Anonymizer interface.
type mockAnonymizer struct{}

func (m *mockAnonymizer) Anonymize(_ context.Context, text string) (string, error) {
	return text, nil
}

// Verify mockAnonymizer satisfies the Anonymizer interface at compile time.
var _ Anonymizer = (*mockAnonymizer)(nil)

func TestAnonymizerInterface(t *testing.T) {
	var a Anonymizer = &mockAnonymizer{}
	result, err := a.Anonymize(context.Background(), "Hello João")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "Hello João" {
		t.Errorf("expected unchanged text, got %q", result)
	}
}
