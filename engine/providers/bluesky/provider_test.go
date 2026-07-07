package bluesky

import (
	"testing"
)

func TestNew_MissingServiceURL(t *testing.T) {
	_, err := New(Config{
		DID:      "did:plc:test",
		Handle:   "test.bsky.social",
		Password: "pass",
	})
	if err == nil {
		t.Fatal("expected error for missing service URL")
	}
	if err.Error() != "bluesky: service URL is required" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestNew_MissingDID(t *testing.T) {
	_, err := New(Config{
		ServiceURL: "https://bsky.social",
		Handle:     "test.bsky.social",
		Password:   "pass",
	})
	if err == nil {
		t.Fatal("expected error for missing DID")
	}
	if err.Error() != "bluesky: DID is required" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestNew_MissingHandle(t *testing.T) {
	_, err := New(Config{
		ServiceURL: "https://bsky.social",
		DID:        "did:plc:test",
		Password:   "pass",
	})
	if err == nil {
		t.Fatal("expected error for missing handle")
	}
	if err.Error() != "bluesky: handle is required" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestNew_MissingPassword(t *testing.T) {
	_, err := New(Config{
		ServiceURL: "https://bsky.social",
		DID:        "did:plc:test",
		Handle:     "test.bsky.social",
	})
	if err == nil {
		t.Fatal("expected error for missing password")
	}
	if err.Error() != "bluesky: password is required" {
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
	p, err := New(Config{
		ServiceURL: "https://bsky.social",
		DID:        "did:plc:test123",
		Handle:     "test.bsky.social",
		Password:   "pass123",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p == nil {
		t.Fatal("expected non-nil provider")
	}
	if p.Name() != "bluesky" {
		t.Fatalf("expected name 'bluesky', got %q", p.Name())
	}
}
