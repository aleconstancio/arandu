package minotaur

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type mockRepo struct {
	identities map[string]CoreIdentityProfile
	overlays   map[string]PersonaOverlay
	policies   map[string]PersonaPolicy
	memories   map[string][]AdaptivePersonaMemory
}

func newMockRepo() *mockRepo {
	return &mockRepo{
		identities: map[string]CoreIdentityProfile{
			DefaultCoreIdentityID: DefaultCoreIdentityProfile(),
			ErisCoreIdentityID:    ErisCoreIdentityProfile(),
		},
		overlays: map[string]PersonaOverlay{},
		policies: map[string]PersonaPolicy{},
		memories: map[string][]AdaptivePersonaMemory{},
	}
}

func (m *mockRepo) GetCoreIdentityProfile(id string) (CoreIdentityProfile, error) {
	if p, ok := m.identities[id]; ok {
		return p, nil
	}
	return CoreIdentityProfile{}, errors.New("not found")
}

func (m *mockRepo) GetPersonaOverlay(id string) (PersonaOverlay, error) {
	if o, ok := m.overlays[id]; ok {
		return o, nil
	}
	return PersonaOverlay{}, errors.New("not found")
}

func (m *mockRepo) GetPersonaPolicy(channelID string) (PersonaPolicy, error) {
	if p, ok := m.policies[channelID]; ok {
		return p, nil
	}
	return PersonaPolicy{}, errors.New("not found")
}

func (m *mockRepo) ListPersonaOverlays(identityID string) ([]PersonaOverlay, error) {
	var result []PersonaOverlay
	for _, o := range m.overlays {
		if o.IdentityID == identityID {
			result = append(result, o)
		}
	}
	return result, nil
}

func (m *mockRepo) ListAdaptivePersonaMemories(channelID string) ([]AdaptivePersonaMemory, error) {
	if mems, ok := m.memories[channelID]; ok {
		return mems, nil
	}
	return nil, nil
}

func (m *mockRepo) seedOverlays() {
	for _, o := range DefaultPersonaOverlays() {
		m.overlays[o.ID] = o
	}
}

func TestNewResolver(t *testing.T) {
	repo := newMockRepo()
	r := NewResolver(repo)
	if r == nil {
		t.Fatal("expected non-nil resolver")
	}
}

func TestResolverFallbackOnMissingPolicy(t *testing.T) {
	repo := newMockRepo()
	repo.seedOverlays()
	r := NewResolver(repo)

	result, err := r.Resolve(context.Background(), "unknown-channel", "", "")
	if err != nil {
		t.Fatalf("Resolve() error: %v", err)
	}
	if result.Identity.ID != DefaultCoreIdentityID {
		t.Errorf("expected default identity, got %s", result.Identity.ID)
	}
	if len(result.Overlays) == 0 {
		t.Error("expected at least one overlay in fallback")
	}
}

func TestResolverUsesPolicy(t *testing.T) {
	repo := newMockRepo()
	repo.seedOverlays()
	repo.policies["test-channel"] = PersonaPolicy{
		ChannelID:         "test-channel",
		DefaultIdentityID: DefaultCoreIdentityID,
		DefaultPersonaID:  DefaultPersonaID,
		SelectionStrategy: SelectionStrategy{
			SelectionMode:     "default",
			AllowedIdentityIDs: []string{DefaultCoreIdentityID},
			AllowedPersonaIDs:  []string{DefaultPersonaID, "analyst"},
		},
	}
	r := NewResolver(repo)

	result, err := r.Resolve(context.Background(), "test-channel", "", "")
	if err != nil {
		t.Fatalf("Resolve() error: %v", err)
	}
	if result.Identity.ID != DefaultCoreIdentityID {
		t.Errorf("expected %s, got %s", DefaultCoreIdentityID, result.Identity.ID)
	}
	if len(result.Overlays) != 1 {
		t.Errorf("expected 1 overlay, got %d", len(result.Overlays))
	}
	if result.Overlays[0].ID != DefaultPersonaID {
		t.Errorf("expected overlay %s, got %s", DefaultPersonaID, result.Overlays[0].ID)
	}
}

func TestResolverIntentMapSelection(t *testing.T) {
	repo := newMockRepo()
	repo.seedOverlays()
	repo.policies["test-channel"] = PersonaPolicy{
		ChannelID:         "test-channel",
		DefaultIdentityID: DefaultCoreIdentityID,
		DefaultPersonaID:  DefaultPersonaID,
		SelectionStrategy: SelectionStrategy{
			SelectionMode:     "intent_map",
			AllowedIdentityIDs: []string{DefaultCoreIdentityID},
			AllowedPersonaIDs:  []string{DefaultPersonaID, "analyst", "teacher"},
			IntentPersonaMap:   map[string]string{"clarify": "analyst"},
		},
	}
	r := NewResolver(repo)

	result, err := r.Resolve(context.Background(), "test-channel", "clarify", "")
	if err != nil {
		t.Fatalf("Resolve() error: %v", err)
	}
	if result.Overlays[0].ID != "analyst" {
		t.Errorf("expected analyst overlay for clarify intent, got %s", result.Overlays[0].ID)
	}
}

func TestResolverModeMapFallback(t *testing.T) {
	repo := newMockRepo()
	repo.seedOverlays()
	repo.policies["test-channel"] = PersonaPolicy{
		ChannelID:         "test-channel",
		DefaultIdentityID: DefaultCoreIdentityID,
		DefaultPersonaID:  DefaultPersonaID,
		SelectionStrategy: SelectionStrategy{
			SelectionMode:     "intent_map",
			AllowedIdentityIDs: []string{DefaultCoreIdentityID},
			AllowedPersonaIDs:  []string{DefaultPersonaID, "analyst", "teacher"},
			ModePersonaMap:     map[string]string{"question": "teacher"},
		},
	}
	r := NewResolver(repo)

	result, err := r.Resolve(context.Background(), "test-channel", "unknown_intent", "question")
	if err != nil {
		t.Fatalf("Resolve() error: %v", err)
	}
	if result.Overlays[0].ID != "teacher" {
		t.Errorf("expected teacher overlay for question mode, got %s", result.Overlays[0].ID)
	}
}

func TestResolverManualOverride(t *testing.T) {
	repo := newMockRepo()
	repo.seedOverlays()
	repo.policies["test-channel"] = PersonaPolicy{
		ChannelID:                "test-channel",
		DefaultIdentityID:        DefaultCoreIdentityID,
		DefaultPersonaID:         DefaultPersonaID,
		ManualOverrideIdentityID: ErisCoreIdentityID,
		ManualOverridePersonaIDs: []string{"eris_default"},
		SelectionStrategy: SelectionStrategy{
			SelectionMode:      "default",
			AllowedIdentityIDs: []string{DefaultCoreIdentityID, ErisCoreIdentityID},
			AllowedPersonaIDs:  []string{DefaultPersonaID, "eris_default"},
		},
	}
	r := NewResolver(repo)

	result, err := r.Resolve(context.Background(), "test-channel", "", "")
	if err != nil {
		t.Fatalf("Resolve() error: %v", err)
	}
	if result.Identity.ID != ErisCoreIdentityID {
		t.Errorf("expected Eris identity via override, got %s", result.Identity.ID)
	}
	if result.Overlays[0].ID != "eris_default" {
		t.Errorf("expected eris_default overlay, got %s", result.Overlays[0].ID)
	}
}

func TestResolverTeamMode(t *testing.T) {
	repo := newMockRepo()
	repo.seedOverlays()
	repo.policies["test-channel"] = PersonaPolicy{
		ChannelID:         "test-channel",
		DefaultIdentityID: DefaultCoreIdentityID,
		DefaultPersonaIDs: []string{DefaultPersonaID, "analyst"},
		SelectionStrategy: SelectionStrategy{
			SelectionMode:     "default",
			AllowedIdentityIDs: []string{DefaultCoreIdentityID},
			AllowedPersonaIDs:  []string{DefaultPersonaID, "analyst", "teacher"},
		},
		TeamConfig: TeamConfig{TeamMode: true},
	}
	r := NewResolver(repo)

	result, err := r.Resolve(context.Background(), "test-channel", "", "")
	if err != nil {
		t.Fatalf("Resolve() error: %v", err)
	}
	if len(result.Overlays) != 2 {
		t.Errorf("team mode: expected 2 overlays, got %d", len(result.Overlays))
	}
}

func TestResolverDisabledIdentityFallsBack(t *testing.T) {
	repo := newMockRepo()
	repo.seedOverlays()
	// Make the default identity disabled
	identity := DefaultCoreIdentityProfile()
	identity.IsEnabled = false
	repo.identities[DefaultCoreIdentityID] = identity
	repo.policies["test-channel"] = PersonaPolicy{
		ChannelID:         "test-channel",
		DefaultIdentityID: DefaultCoreIdentityID,
		DefaultPersonaID:  DefaultPersonaID,
		SelectionStrategy: SelectionStrategy{
			AllowedIdentityIDs: []string{DefaultCoreIdentityID},
			AllowedPersonaIDs:  []string{DefaultPersonaID},
		},
	}
	r := NewResolver(repo)

	result, err := r.Resolve(context.Background(), "test-channel", "", "")
	if err != nil {
		t.Fatalf("Resolve() error: %v", err)
	}
	// Should fall back to DefaultCoreIdentityProfile() which creates a fresh enabled identity
	if !result.Identity.IsEnabled {
		t.Error("expected fallback identity to be enabled")
	}
}

func TestBuildSystemPromptSingleOverlay(t *testing.T) {
	rp := ResolvedPersona{
		Identity: DefaultCoreIdentityProfile(),
		Overlays: []PersonaOverlay{
			{
				ID:          "test",
				Name:        "Test",
				StylePrompt: "Be concise and precise.",
			},
		},
	}

	prompt := rp.BuildSystemPrompt()
	if !strings.Contains(prompt, "Be concise and precise") {
		t.Error("prompt should contain overlay style prompt")
	}
	if !strings.Contains(prompt, "DIRETRIZ DE ESTILO") {
		t.Error("prompt should contain style directive header")
	}
}

func TestBuildSystemPromptSingleOverlayEnglish(t *testing.T) {
	rp := ResolvedPersona{
		Locale: "en",
		Identity: CoreIdentityProfile{
			IdentityPrompt: "You are Talos.",
		},
		Overlays: []PersonaOverlay{
			{
				ID:          "test",
				Name:        "Test",
				StylePrompt: "Be concise and precise.",
			},
		},
	}

	prompt := rp.BuildSystemPrompt()
	if !strings.Contains(prompt, "STYLE GUIDELINE") {
		t.Errorf("expected English label, got: %s", prompt)
	}
	if strings.Contains(prompt, "DIRETRIZ DE ESTILO") {
		t.Error("should not contain Portuguese label when locale is en")
	}
}

func TestBuildSystemPromptMultipleOverlays(t *testing.T) {
	rp := ResolvedPersona{
		Identity: DefaultCoreIdentityProfile(),
		Overlays: []PersonaOverlay{
			{ID: "o1", Name: "First", StylePrompt: "First style."},
			{ID: "o2", Name: "Second", StylePrompt: "Second style."},
		},
	}

	prompt := rp.BuildSystemPrompt()
	if !strings.Contains(prompt, "First style") {
		t.Error("prompt should contain first overlay")
	}
	if !strings.Contains(prompt, "Second style") {
		t.Error("prompt should contain second overlay")
	}
	if !strings.Contains(prompt, "DIRETRIZ DE ESTILO") {
		t.Error("first overlay should use DIRETRIZ DE ESTILO header")
	}
	if !strings.Contains(prompt, "MODULADOR DE ESTILO") {
		t.Error("second overlay should use MODULADOR DE ESTILO header")
	}
}

func TestBuildSystemPromptMultipleOverlaysEnglish(t *testing.T) {
	rp := ResolvedPersona{
		Locale: "en",
		Identity: CoreIdentityProfile{
			IdentityPrompt: "You are Talos.",
		},
		Overlays: []PersonaOverlay{
			{ID: "o1", Name: "First", StylePrompt: "First style."},
			{ID: "o2", Name: "Second", StylePrompt: "Second style."},
		},
	}

	prompt := rp.BuildSystemPrompt()
	if !strings.Contains(prompt, "STYLE GUIDELINE") {
		t.Error("first overlay should use STYLE GUIDELINE header")
	}
	if !strings.Contains(prompt, "STYLE MODULATOR") {
		t.Error("second overlay should use STYLE MODULATOR header")
	}
}

func TestBuildSystemPromptAdaptiveStyle(t *testing.T) {
	rp := ResolvedPersona{
		Identity: DefaultCoreIdentityProfile(),
		Overlays: []PersonaOverlay{
			{ID: "test", Name: "Test", StylePrompt: "Base style."},
		},
		AdaptiveStyle: map[string]any{
			"verbosity": 0.3,
			"humor":     0.7,
		},
	}

	prompt := rp.BuildSystemPrompt()
	if !strings.Contains(prompt, "AJUSTE ADAPTATIVO") {
		t.Error("prompt should contain adaptive style section")
	}
	if !strings.Contains(prompt, "verbosity") {
		t.Error("prompt should contain adaptive style keys")
	}
	if !strings.Contains(prompt, "humor") {
		t.Error("prompt should contain adaptive style keys")
	}
}

func TestBuildSystemPromptAdaptiveStyleEnglish(t *testing.T) {
	rp := ResolvedPersona{
		Locale: "en",
		Identity: CoreIdentityProfile{
			IdentityPrompt: "You are Talos.",
		},
		Overlays: []PersonaOverlay{
			{ID: "test", Name: "Test", StylePrompt: "Base style."},
		},
		AdaptiveStyle: map[string]any{
			"verbosity": 0.3,
		},
	}

	prompt := rp.BuildSystemPrompt()
	if !strings.Contains(prompt, "ADAPTIVE ADJUSTMENT") {
		t.Errorf("expected English adaptive label, got: %s", prompt)
	}
}

func TestBuildSystemPromptNoOverlays(t *testing.T) {
	rp := ResolvedPersona{
		Identity: DefaultCoreIdentityProfile(),
	}

	prompt := rp.BuildSystemPrompt()
	if !strings.Contains(prompt, rp.Identity.IdentityPrompt) {
		t.Error("prompt should contain identity prompt even without overlays")
	}
	if strings.Contains(prompt, "DIRETRIZ DE ESTILO") {
		t.Error("no overlay headers when there are no overlays")
	}
}

func TestDefaultCoreIdentityProfile(t *testing.T) {
	p := DefaultCoreIdentityProfile()
	if p.ID != DefaultCoreIdentityID {
		t.Errorf("ID = %q, want %q", p.ID, DefaultCoreIdentityID)
	}
	if !p.IsEnabled {
		t.Error("default identity should be enabled")
	}
	if !p.IsDefault {
		t.Error("default identity should be marked as default")
	}
	if len(p.CoreValues) == 0 {
		t.Error("default identity should have core values")
	}
}

func TestErisCoreIdentityProfile(t *testing.T) {
	p := ErisCoreIdentityProfile()
	if p.ID != ErisCoreIdentityID {
		t.Errorf("ID = %q, want %q", p.ID, ErisCoreIdentityID)
	}
	if p.IsDefault {
		t.Error("Eris identity should not be default")
	}
}

func TestDefaultPersonaOverlays(t *testing.T) {
	overlays := DefaultPersonaOverlays()
	if len(overlays) == 0 {
		t.Fatal("expected non-empty overlays")
	}

	defaultsFound := 0
	for _, o := range overlays {
		if o.IsDefault {
			defaultsFound++
		}
		if !o.IsEnabled {
			t.Errorf("overlay %q should be enabled by default", o.ID)
		}
		if len(o.AllowedIntents) == 0 {
			t.Errorf("overlay %q should have allowed intents", o.ID)
		}
	}
	if defaultsFound == 0 {
		t.Error("expected at least one default overlay")
	}
}

func TestDefaultPersonaPolicy(t *testing.T) {
	policy := DefaultPersonaPolicy("test-chan")
	if policy.ChannelID != "test-chan" {
		t.Errorf("ChannelID = %q, want %q", policy.ChannelID, "test-chan")
	}
	if policy.DefaultIdentityID != DefaultCoreIdentityID {
		t.Errorf("DefaultIdentityID = %q, want %q", policy.DefaultIdentityID, DefaultCoreIdentityID)
	}
	if policy.SelectionMode != "intent_map" {
		t.Errorf("SelectionMode = %q, want %q", policy.SelectionMode, "intent_map")
	}
	if len(policy.IntentPersonaMap) == 0 {
		t.Error("IntentPersonaMap should not be empty")
	}
}

func TestResolverAdaptiveMemoryFiltering(t *testing.T) {
	repo := newMockRepo()
	repo.seedOverlays()
	repo.policies["test-channel"] = PersonaPolicy{
		ChannelID:         "test-channel",
		DefaultIdentityID: DefaultCoreIdentityID,
		DefaultPersonaID:  DefaultPersonaID,
		SelectionStrategy: SelectionStrategy{
			AllowedIdentityIDs: []string{DefaultCoreIdentityID},
			AllowedPersonaIDs:  []string{DefaultPersonaID},
		},
	}
	repo.memories["test-channel"] = []AdaptivePersonaMemory{
		{
			ChannelID:     "test-channel",
			IdentityID:    DefaultCoreIdentityID,
			PersonaID:     DefaultPersonaID,
			AdaptiveStyle: map[string]any{"tone": "formal"},
			Confidence:    0.9,
		},
	}
	r := NewResolver(repo)

	result, err := r.Resolve(context.Background(), "test-channel", "", "")
	if err != nil {
		t.Fatalf("Resolve() error: %v", err)
	}
	if result.AdaptiveStyle == nil {
		t.Error("expected adaptive style from memory")
	}
	if result.AdaptiveStyle["tone"] != "formal" {
		t.Errorf("adaptive style tone = %v, want formal", result.AdaptiveStyle["tone"])
	}
}

func TestIsAllowedIdentity(t *testing.T) {
	tests := []struct {
		id      string
		allowed []string
		want    bool
	}{
		{"", nil, false},
		{"  ", nil, false},
		{"test", nil, true},
		{"test", []string{}, true},
		{"test", []string{"test"}, true},
		{"test", []string{"other"}, false},
		{" test ", []string{"test"}, true},
	}
	for _, tt := range tests {
		got := isAllowedIdentity(tt.id, tt.allowed)
		if got != tt.want {
			t.Errorf("isAllowedIdentity(%q, %v) = %v, want %v", tt.id, tt.allowed, got, tt.want)
		}
	}
}

func TestIsAllowedPersona(t *testing.T) {
	tests := []struct {
		id      string
		allowed []string
		want    bool
	}{
		{"", nil, false},
		{"test", nil, true},
		{"test", []string{"other"}, false},
		{" test ", []string{"test"}, true},
	}
	for _, tt := range tests {
		got := isAllowedPersona(tt.id, tt.allowed)
		if got != tt.want {
			t.Errorf("isAllowedPersona(%q, %v) = %v, want %v", tt.id, tt.allowed, got, tt.want)
		}
	}
}
