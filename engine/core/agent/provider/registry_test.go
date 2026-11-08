package provider

import (
	"context"
	"errors"
	"testing"
)

func TestRegistryDuplicateInstance(t *testing.T) {
	caps := Capabilities{AuthModes: []AuthMode{AuthModeNone}}
	desc := Descriptor{ID: "duplicate", Kind: "fake", Name: "First"}
	registry := NewRegistry()
	first := newFakeAdapter(desc, caps)
	if err := registry.Register(first); err != nil {
		t.Fatalf("register first: %v", err)
	}

	second := newFakeAdapter(Descriptor{ID: "duplicate", Kind: "other"}, caps)
	if err := registry.Register(second); !errors.Is(err, ErrDuplicateInstance) {
		t.Fatalf("expected ErrDuplicateInstance, got %v", err)
	}

	got, err := registry.Get("duplicate")
	if err != nil {
		t.Fatalf("get after duplicate: %v", err)
	}
	if got != first {
		t.Fatal("duplicate registration replaced the original adapter")
	}
}

func TestRegistryRejectsInvalidInstances(t *testing.T) {
	caps := Capabilities{AuthModes: []AuthMode{AuthModeNone}}
	tests := []struct {
		name    string
		desc    Descriptor
		caps    Capabilities
		wantErr error
	}{
		{
			name:    "empty instance id",
			desc:    Descriptor{Kind: "fake"},
			caps:    caps,
			wantErr: ErrInvalidInstance,
		},
		{
			name:    "empty driver kind",
			desc:    Descriptor{ID: "no-kind"},
			caps:    caps,
			wantErr: ErrInvalidInstance,
		},
		{
			name:    "missing capabilities",
			desc:    Descriptor{ID: "no-caps", Kind: "fake"},
			caps:    Capabilities{},
			wantErr: ErrInvalidCapabilities,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			registry := NewRegistry()
			err := registry.Register(newFakeAdapter(tt.desc, tt.caps))
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected %v, got %v", tt.wantErr, err)
			}
			if len(registry.List()) != 0 {
				t.Fatal("invalid adapter was stored")
			}
		})
	}

	if _, err := NewRegistry().Get("missing"); !errors.Is(err, ErrUnknownInstance) {
		t.Fatalf("expected ErrUnknownInstance, got %v", err)
	}
}

func TestRegistryInstanceIsolation(t *testing.T) {
	caps := Capabilities{Streaming: Supported, AuthModes: []AuthMode{AuthModeAPIKey}}
	registry := NewRegistry()

	work := newFakeAdapter(Descriptor{ID: "work", Kind: "same-kind"}, caps)
	personal := newFakeAdapter(Descriptor{ID: "personal", Kind: "same-kind"}, caps)
	if err := registry.Register(work); err != nil {
		t.Fatalf("register work: %v", err)
	}
	if err := registry.Register(personal); err != nil {
		t.Fatalf("register personal: %v", err)
	}

	authorize(t, work)

	workStatus := mustStatus(t, work)
	personalStatus := mustStatus(t, personal)
	if workStatus.State != AuthAuthorized {
		t.Fatalf("work instance should be authorized, got %q", workStatus.State)
	}
	if personalStatus.State != AuthRequired {
		t.Fatalf("personal instance inherited work auth: %q", personalStatus.State)
	}

	if err := work.Logout(context.Background()); err != nil {
		t.Fatalf("logout work: %v", err)
	}
	if got := mustStatus(t, work).State; got != AuthRequired {
		t.Fatalf("work should be required after logout, got %q", got)
	}
	if got := mustStatus(t, personal).State; got != AuthRequired {
		t.Fatalf("personal state changed with work logout: %q", got)
	}
}

func TestRegistryIsolationAcrossRegistries(t *testing.T) {
	caps := Capabilities{AuthModes: []AuthMode{AuthModeNone}}
	desc := Descriptor{ID: "shared", Kind: "fake"}

	firstRegistry := NewRegistry()
	first := newFakeAdapter(desc, caps)
	if err := firstRegistry.Register(first); err != nil {
		t.Fatalf("register in first registry: %v", err)
	}

	secondRegistry := NewRegistry()
	second := newFakeAdapter(desc, caps)
	if err := secondRegistry.Register(second); err != nil {
		t.Fatalf("register in second registry: %v", err)
	}

	gotFirst, err := firstRegistry.Get("shared")
	if err != nil {
		t.Fatalf("first get: %v", err)
	}
	gotSecond, err := secondRegistry.Get("shared")
	if err != nil {
		t.Fatalf("second get: %v", err)
	}
	if gotFirst != first || gotSecond != second {
		t.Fatal("registries shared adapter state")
	}
}

func TestSetupIsExplicit(t *testing.T) {
	caps := Capabilities{Streaming: Supported, AuthModes: []AuthMode{AuthModeAPIKey}}
	desc := Descriptor{ID: "explicit", Kind: "fake"}
	adapter := newFakeAdapter(desc, caps)
	registry := NewRegistry()

	if err := registry.Register(adapter); err != nil {
		t.Fatalf("register: %v", err)
	}
	_ = adapter.Descriptor()
	_ = adapter.Capabilities()
	if _, err := registry.Get(desc.ID); err != nil {
		t.Fatalf("get: %v", err)
	}
	if _, err := registry.Resolve(desc.ID, FeatureStreaming); err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if got := registry.List(); len(got) != 1 {
		t.Fatalf("expected one adapter, got %d", len(got))
	}

	status, err := adapter.AuthStatus(context.Background())
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if status.State != AuthRequired {
		t.Fatalf("metadata operations changed auth state to %q", status.State)
	}

	calls := adapter.snapshot()
	if calls.start != 0 || calls.complete != 0 || calls.cancel != 0 || calls.logout != 0 || calls.refresh != 0 {
		t.Fatalf("metadata operations triggered auth lifecycle work: %+v", calls)
	}

	if _, err := adapter.StartAuth(context.Background(), AuthRequest{Mode: AuthModeAPIKey}); err != nil {
		t.Fatalf("explicit start: %v", err)
	}
	if calls := adapter.snapshot(); calls.start != 1 {
		t.Fatalf("expected one explicit start, got %+v", calls)
	}
	if got := mustStatus(t, adapter).State; got != AuthPending {
		t.Fatalf("expected pending after explicit start, got %q", got)
	}
	if got := mustStatus(t, adapter).State; got == AuthAuthorized {
		t.Fatal("setup completed without an explicit CompleteAuth")
	}
}

func TestRegistryListIsDeterministic(t *testing.T) {
	caps := Capabilities{AuthModes: []AuthMode{AuthModeNone}}
	registry := NewRegistry()
	for _, id := range []InstanceID{"charlie", "alpha", "bravo"} {
		adapter := newFakeAdapter(Descriptor{ID: id, Kind: "fake"}, caps)
		if err := registry.Register(adapter); err != nil {
			t.Fatalf("register %s: %v", id, err)
		}
	}

	listed := registry.List()
	if len(listed) != 3 {
		t.Fatalf("expected 3 adapters, got %d", len(listed))
	}
	want := []InstanceID{"alpha", "bravo", "charlie"}
	for i, adapter := range listed {
		if got := adapter.Descriptor().ID; got != want[i] {
			t.Errorf("position %d: expected %q, got %q", i, want[i], got)
		}
	}
}

func authorize(t *testing.T, adapter Adapter) {
	t.Helper()
	ctx := context.Background()

	challenge, err := adapter.StartAuth(ctx, AuthRequest{Mode: AuthModeAPIKey})
	if err != nil {
		t.Fatalf("start auth: %v", err)
	}
	if challenge.State != AuthPending {
		t.Fatalf("expected pending challenge, got %q", challenge.State)
	}
	status, err := adapter.CompleteAuth(ctx, AuthResponse{Params: map[string]string{"api_key": "fake"}})
	if err != nil {
		t.Fatalf("complete auth: %v", err)
	}
	if status.State != AuthAuthorized {
		t.Fatalf("expected authorized, got %q", status.State)
	}
}

func mustStatus(t *testing.T, adapter Adapter) AuthStatus {
	t.Helper()
	status, err := adapter.AuthStatus(context.Background())
	if err != nil {
		t.Fatalf("auth status: %v", err)
	}
	return status
}
