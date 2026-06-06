package pack_test

import (
	"context"
	"testing"

	"github.com/aleconstancio/thoth/go-libs/pack"
)

// TestDiscordCognitivePackLoads verifies the reference discord-cognitive
// domain pack on disk loads cleanly. This guards the contract: any change
// to the loader that breaks real packs will fail here.
func TestDiscordCognitivePackLoads(t *testing.T) {
	// Path is relative to the go-libs/pack module root.
	p, err := pack.LoadFromDir(context.Background(), "../../domains/discord-cognitive")
	if err != nil {
		t.Fatalf("LoadFromDir: %v", err)
	}
	if p.Manifest.ID != "discord-cognitive" {
		t.Errorf("Manifest.ID = %q, want discord-cognitive", p.Manifest.ID)
	}
	if got := len(p.Personas); got != 1 {
		t.Errorf("len(Personas) = %d, want 1", got)
	}
	ps := p.DefaultPersona()
	if ps == nil {
		t.Fatal("DefaultPersona() = nil, want non-nil")
	}
	if ps.CoreIdentityProfile.ID != "pulse" {
		t.Errorf("Default persona id = %q, want pulse", ps.CoreIdentityProfile.ID)
	}
	if got := len(ps.Overlays); got != 2 {
		t.Errorf("len(Overlays) = %d, want 2 (friendly + moderator)", got)
	}
	if got := len(p.Tools); got != 2 {
		t.Errorf("len(Tools) = %d, want 2", got)
	}
	if got := len(p.Blueprints); got != 1 {
		t.Errorf("len(Blueprints) = %d, want 1", got)
	}
	if p.DefaultBlueprint() == nil {
		t.Error("DefaultBlueprint() = nil, want non-nil")
	}
	if got := len(p.Evals); got != 1 {
		t.Errorf("len(Evals) = %d, want 1", got)
	}
	if got := len(p.Evals[0].Fixtures); got != 3 {
		t.Errorf("len(Evals[0].Fixtures) = %d, want 3", got)
	}
}
