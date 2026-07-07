package socialiface

import (
	"context"
	"testing"
)

type mockProvider struct {
	name string
}

func (m *mockProvider) Name() string { return m.name }
func (m *mockProvider) Post(_ context.Context, _ PostRequest) (*PostResponse, error) {
	return nil, nil
}
func (m *mockProvider) Reply(_ context.Context, _ string, _ string) (*PostResponse, error) {
	return nil, nil
}
func (m *mockProvider) SearchMentions(_ context.Context, _ string) ([]Mention, error) {
	return nil, nil
}

func resetRegistry() {
	mu.Lock()
	defer mu.Unlock()
	providers = make(map[string]Provider)
}

func TestRegisterAndGet(t *testing.T) {
	resetRegistry()

	mock := &mockProvider{name: "twitter"}
	Register(mock)

	got, ok := Get("twitter")
	if !ok {
		t.Fatal("expected provider to be found")
	}
	if got.Name() != "twitter" {
		t.Fatalf("expected name 'twitter', got %q", got.Name())
	}
}

func TestGet_NotFound(t *testing.T) {
	resetRegistry()

	_, ok := Get("nonexistent")
	if ok {
		t.Fatal("expected ok=false for nonexistent provider")
	}
}

func TestMustGet_Panics(t *testing.T) {
	resetRegistry()

	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("expected panic from MustGet")
		}
		msg, ok := r.(string)
		if !ok {
			t.Fatalf("expected string panic, got %T", r)
		}
		if msg != "social provider not found: nonexistent" {
			t.Fatalf("unexpected panic message: %q", msg)
		}
	}()

	MustGet("nonexistent")
}

func TestList(t *testing.T) {
	resetRegistry()

	Register(&mockProvider{name: "twitter"})
	Register(&mockProvider{name: "mastodon"})
	Register(&mockProvider{name: "bluesky"})

	names := List()
	if len(names) != 3 {
		t.Fatalf("expected 3 providers, got %d", len(names))
	}

	expected := map[string]bool{"twitter": true, "mastodon": true, "bluesky": true}
	for _, n := range names {
		delete(expected, n)
	}
	if len(expected) != 0 {
		t.Fatalf("unexpected names in list: %v", expected)
	}
}
