package twitter

import (
	"testing"
)

func TestNew_MissingBearerToken(t *testing.T) {
	_, err := New(Config{})
	if err == nil {
		t.Fatal("expected error for missing bearer token")
	}
	if err.Error() != "twitter: bearer token is required" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestNew_EmptyConfig(t *testing.T) {
	_, err := New(Config{})
	if err == nil {
		t.Fatal("expected error for empty config")
	}
}

func TestNew_ValidConfig(t *testing.T) {
	p, err := New(Config{BearerToken: "test-token-123"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p == nil {
		t.Fatal("expected non-nil provider")
	}
	if p.Name() != "twitter" {
		t.Fatalf("expected name 'twitter', got %q", p.Name())
	}
}
