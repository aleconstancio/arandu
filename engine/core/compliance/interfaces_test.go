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

// mockValidator is a test double for the Validator interface.
type mockValidator struct{}

func (m *mockValidator) ValidateGrounding(_ context.Context, response string, ctx []string) (bool, error) {
	return true, nil
}

// Verify mockValidator satisfies the Validator interface at compile time.
var _ Validator = (*mockValidator)(nil)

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

func TestValidatorInterface(t *testing.T) {
	var v Validator = &mockValidator{}
	valid, err := v.ValidateGrounding(context.Background(), "response text", []string{"context"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !valid {
		t.Error("expected valid result")
	}
}
