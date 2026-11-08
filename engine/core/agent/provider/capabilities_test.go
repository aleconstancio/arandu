package provider

import (
	"errors"
	"testing"
)

func TestZeroCapabilitiesSupportNothing(t *testing.T) {
	var caps Capabilities

	features := []Feature{
		FeatureStreaming,
		FeatureTools,
		FeatureImages,
		FeatureFiles,
		FeatureGoals,
		FeatureRewind,
		FeatureCheckpoints,
		FeatureCompaction,
		FeatureUsageLimits,
	}
	for _, feature := range features {
		if caps.Supports(feature) {
			t.Errorf("zero capabilities reported support for %q", feature)
		}
	}
	if caps.Supports(Feature("teleportation")) {
		t.Error("zero capabilities reported support for an unknown feature")
	}
	if caps.SupportsAuth(AuthModeNone) {
		t.Error("zero capabilities reported an auth mode")
	}
}

func TestSupportRequiresExplicitOptIn(t *testing.T) {
	if Support("").IsSupported() {
		t.Error("empty support value must not be supported")
	}
	if Unsupported.IsSupported() {
		t.Error("unsupported value reported support")
	}
	if !Supported.IsSupported() {
		t.Error("supported value did not report support")
	}
}

func TestCapabilitiesValidate(t *testing.T) {
	tests := []struct {
		name    string
		caps    Capabilities
		wantErr bool
	}{
		{
			name: "minimal no-auth declaration",
			caps: Capabilities{AuthModes: []AuthMode{AuthModeNone}},
		},
		{
			name: "full declaration",
			caps: Capabilities{
				Streaming:   Supported,
				Tools:       Supported,
				Images:      Unsupported,
				Files:       Supported,
				Goals:       Supported,
				Rewind:      Supported,
				Checkpoints: Supported,
				Compaction:  Supported,
				UsageLimits: Supported,
				AuthModes:   []AuthMode{AuthModeAPIKey, AuthModeOAuth},
			},
		},
		{
			name:    "missing auth modes",
			caps:    Capabilities{Streaming: Supported},
			wantErr: true,
		},
		{
			name:    "duplicate auth mode",
			caps:    Capabilities{AuthModes: []AuthMode{AuthModeAPIKey, AuthModeAPIKey}},
			wantErr: true,
		},
		{
			name:    "unknown auth mode",
			caps:    Capabilities{AuthModes: []AuthMode{AuthMode("bogus")}},
			wantErr: true,
		},
		{
			name:    "unknown support value",
			caps:    Capabilities{Streaming: Support("maybe"), AuthModes: []AuthMode{AuthModeNone}},
			wantErr: true,
		},
		{
			name:    "no auth combined with another mode",
			caps:    Capabilities{AuthModes: []AuthMode{AuthModeNone, AuthModeAPIKey}},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.caps.Validate()
			if tt.wantErr {
				if !errors.Is(err, ErrInvalidCapabilities) {
					t.Fatalf("expected ErrInvalidCapabilities, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected validation error: %v", err)
			}
		})
	}
}

func TestResolveGatesCapabilities(t *testing.T) {
	registry := NewRegistry()
	adapter := newFakeAdapter(
		Descriptor{ID: "gated", Kind: "fake"},
		Capabilities{Streaming: Supported, AuthModes: []AuthMode{AuthModeNone}},
	)
	if err := registry.Register(adapter); err != nil {
		t.Fatalf("register: %v", err)
	}

	got, err := registry.Resolve("gated", FeatureStreaming)
	if err != nil {
		t.Fatalf("resolve supported feature: %v", err)
	}
	if got != adapter {
		t.Fatal("resolve returned a different adapter")
	}

	_, err = registry.Resolve("gated", FeatureStreaming, FeatureTools)
	if !errors.Is(err, ErrCapabilityUnsupported) {
		t.Fatalf("expected ErrCapabilityUnsupported, got %v", err)
	}
	var unsupported *UnsupportedError
	if !errors.As(err, &unsupported) {
		t.Fatalf("expected UnsupportedError, got %T", err)
	}
	if unsupported.Instance != "gated" {
		t.Errorf("wrong instance in error: %q", unsupported.Instance)
	}
	if unsupported.Feature != FeatureTools {
		t.Errorf("wrong feature in error: %q", unsupported.Feature)
	}

	_, err = registry.Resolve("gated", Feature("teleportation"))
	if !errors.Is(err, ErrInvalidFeature) {
		t.Fatalf("expected ErrInvalidFeature, got %v", err)
	}
}

func TestCapabilitiesArePerInstance(t *testing.T) {
	registry := NewRegistry()
	streamer := newFakeAdapter(
		Descriptor{ID: "streamer", Kind: "same-kind"},
		Capabilities{Streaming: Supported, AuthModes: []AuthMode{AuthModeNone}},
	)
	tooler := newFakeAdapter(
		Descriptor{ID: "tooler", Kind: "same-kind"},
		Capabilities{Tools: Supported, AuthModes: []AuthMode{AuthModeNone}},
	)
	if err := registry.Register(streamer); err != nil {
		t.Fatalf("register streamer: %v", err)
	}
	if err := registry.Register(tooler); err != nil {
		t.Fatalf("register tooler: %v", err)
	}

	if _, err := registry.Resolve("streamer", FeatureStreaming); err != nil {
		t.Fatalf("streamer should support streaming: %v", err)
	}
	if _, err := registry.Resolve("streamer", FeatureTools); !errors.Is(err, ErrCapabilityUnsupported) {
		t.Fatalf("streamer must not inherit tools from its kind: %v", err)
	}
	if _, err := registry.Resolve("tooler", FeatureTools); err != nil {
		t.Fatalf("tooler should support tools: %v", err)
	}
	if _, err := registry.Resolve("tooler", FeatureStreaming); !errors.Is(err, ErrCapabilityUnsupported) {
		t.Fatalf("tooler must not inherit streaming from its kind: %v", err)
	}
}
