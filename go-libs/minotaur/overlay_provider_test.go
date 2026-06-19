package minotaur

import (
	"context"
	"errors"
	"testing"
)

type mockOverlayRepo struct {
	identities map[string]CoreIdentityProfile
	overlays   map[string]PersonaOverlay
	policies   map[string]PersonaPolicy
}

func newMockOverlayRepo() *mockOverlayRepo {
	repo := &mockOverlayRepo{
		identities: map[string]CoreIdentityProfile{
			DefaultCoreIdentityID: DefaultCoreIdentityProfile(),
		},
		overlays: make(map[string]PersonaOverlay),
		policies: make(map[string]PersonaPolicy),
	}
	for _, o := range DefaultPersonaOverlays() {
		repo.overlays[o.ID] = o
	}
	return repo
}

func (m *mockOverlayRepo) GetCoreIdentityProfile(id string) (CoreIdentityProfile, error) {
	if p, ok := m.identities[id]; ok {
		return p, nil
	}
	return CoreIdentityProfile{}, errors.New("not found")
}

func (m *mockOverlayRepo) GetPersonaOverlay(id string) (PersonaOverlay, error) {
	if o, ok := m.overlays[id]; ok {
		return o, nil
	}
	return PersonaOverlay{}, errors.New("not found")
}

func (m *mockOverlayRepo) GetPersonaPolicy(channelID string) (PersonaPolicy, error) {
	if p, ok := m.policies[channelID]; ok {
		return p, nil
	}
	return PersonaPolicy{}, errors.New("not found")
}

func (m *mockOverlayRepo) ListPersonaOverlays(identityID string) ([]PersonaOverlay, error) {
	var result []PersonaOverlay
	for _, o := range m.overlays {
		if o.IdentityID == identityID {
			result = append(result, o)
		}
	}
	return result, nil
}

func (m *mockOverlayRepo) ListAdaptivePersonaMemories(channelID string) ([]AdaptivePersonaMemory, error) {
	return nil, nil
}

func TestOverlayProviderMissingPolicy(t *testing.T) {
	repo := newMockOverlayRepo()
	p := &ChannelOverlayProvider{Repo: repo}

	overlays, err := p.GetOverlays(context.Background(), "unknown", nil)
	if err != nil {
		t.Fatalf("GetOverlays() error: %v", err)
	}
	if overlays != nil {
		t.Errorf("expected nil overlays for missing policy, got %d", len(overlays))
	}
}

func TestOverlayProviderDefault(t *testing.T) {
	repo := newMockOverlayRepo()
	repo.policies["ch-1"] = PersonaPolicy{
		ChannelID:         "ch-1",
		DefaultIdentityID: DefaultCoreIdentityID,
		DefaultPersonaID:  DefaultPersonaID,
		SelectionStrategy: SelectionStrategy{
			AllowedIdentityIDs: []string{DefaultCoreIdentityID},
			AllowedPersonaIDs:  []string{DefaultPersonaID, "analyst"},
		},
	}
	p := &ChannelOverlayProvider{Repo: repo}

	overlays, err := p.GetOverlays(context.Background(), "ch-1", nil)
	if err != nil {
		t.Fatalf("GetOverlays() error: %v", err)
	}
	if len(overlays) != 1 {
		t.Fatalf("expected 1 overlay, got %d", len(overlays))
	}
	if overlays[0].ID != DefaultPersonaID {
		t.Errorf("overlay ID = %q, want %q", overlays[0].ID, DefaultPersonaID)
	}
}

func TestOverlayProviderIntentMap(t *testing.T) {
	repo := newMockOverlayRepo()
	repo.policies["ch-1"] = PersonaPolicy{
		DefaultIdentityID: DefaultCoreIdentityID,
		DefaultPersonaID:  DefaultPersonaID,
		SelectionStrategy: SelectionStrategy{
			SelectionMode:     "intent_map",
			AllowedIdentityIDs: []string{DefaultCoreIdentityID},
			AllowedPersonaIDs:  []string{DefaultPersonaID, "analyst", "teacher"},
			IntentPersonaMap: map[string]string{
				"clarify": "analyst",
			},
		},
	}
	p := &ChannelOverlayProvider{Repo: repo}

	overlays, err := p.GetOverlays(context.Background(), "ch-1", map[string]any{"intent": "clarify"})
	if err != nil {
		t.Fatalf("GetOverlays() error: %v", err)
	}
	if len(overlays) != 1 || overlays[0].ID != "analyst" {
		t.Errorf("expected analyst overlay, got %v", overlays)
	}
}

func TestOverlayProviderModeMap(t *testing.T) {
	repo := newMockOverlayRepo()
	repo.policies["ch-1"] = PersonaPolicy{
		DefaultIdentityID: DefaultCoreIdentityID,
		DefaultPersonaID:  DefaultPersonaID,
		SelectionStrategy: SelectionStrategy{
			AllowedIdentityIDs: []string{DefaultCoreIdentityID},
			AllowedPersonaIDs:  []string{DefaultPersonaID, "teacher"},
			ModePersonaMap: map[string]string{
				"question": "teacher",
			},
		},
	}
	p := &ChannelOverlayProvider{Repo: repo}

	overlays, err := p.GetOverlays(context.Background(), "ch-1", map[string]any{"mode": "question"})
	if err != nil {
		t.Fatalf("GetOverlays() error: %v", err)
	}
	if len(overlays) != 1 || overlays[0].ID != "teacher" {
		t.Errorf("expected teacher overlay, got %v", overlays)
	}
}

func TestOverlayProviderTeamMode(t *testing.T) {
	repo := newMockOverlayRepo()
	repo.policies["ch-1"] = PersonaPolicy{
		DefaultIdentityID: DefaultCoreIdentityID,
		DefaultPersonaIDs: []string{DefaultPersonaID, "analyst"},
		SelectionStrategy: SelectionStrategy{
			AllowedIdentityIDs: []string{DefaultCoreIdentityID},
			AllowedPersonaIDs:  []string{DefaultPersonaID, "analyst", "teacher"},
		},
		TeamConfig: TeamConfig{
			TeamMode: true,
		},
	}
	p := &ChannelOverlayProvider{Repo: repo}

	overlays, err := p.GetOverlays(context.Background(), "ch-1", nil)
	if err != nil {
		t.Fatalf("GetOverlays() error: %v", err)
	}
	if len(overlays) != 2 {
		t.Errorf("team mode: expected 2 overlays, got %d", len(overlays))
	}
}

func TestOverlayProviderFallbackOnDisabledOverlay(t *testing.T) {
	repo := newMockOverlayRepo()
	repo.policies["ch-1"] = PersonaPolicy{
		DefaultIdentityID: DefaultCoreIdentityID,
		DefaultPersonaID:  "nonexistent",
		SelectionStrategy: SelectionStrategy{
			AllowedIdentityIDs: []string{DefaultCoreIdentityID},
			AllowedPersonaIDs:  []string{DefaultPersonaID, "analyst"},
		},
	}
	p := &ChannelOverlayProvider{Repo: repo}

	overlays, err := p.GetOverlays(context.Background(), "ch-1", nil)
	if err != nil {
		t.Fatalf("GetOverlays() error: %v", err)
	}
	if len(overlays) != 1 {
		t.Errorf("expected fallback overlay, got %d", len(overlays))
	}
}
