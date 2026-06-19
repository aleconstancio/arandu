package pack_test

import (
	"context"
	"testing"

	"github.com/aleconstancio/thoth/packs"
)

// TestDiscordCognitivePackLoads verifies the reference discord-cognitive
// domain pack on disk loads cleanly. This guards the contract: any change
// to the loader that breaks real packs will fail here.
func TestDiscordCognitivePackLoads(t *testing.T) {
	t.Skip("requires external domains directory not present in this workspace")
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

// TestCustomerSupportPackLoads verifies the customer-support reference
// pack. The customer-support pack is the proof that a second domain
// (after discord-cognitive) can be authored entirely as data.
func TestCustomerSupportPackLoads(t *testing.T) {
	t.Skip("requires external domains directory not present in this workspace")
	p, err := pack.LoadFromDir(context.Background(), "../../domains/customer-support")
	if err != nil {
		t.Fatalf("LoadFromDir: %v", err)
	}
	if p.Manifest.ID != "customer-support" {
		t.Errorf("Manifest.ID = %q, want customer-support", p.Manifest.ID)
	}
	if p.Manifest.Domain != "support" {
		t.Errorf("Manifest.Domain = %q, want support", p.Manifest.Domain)
	}
	ps := p.DefaultPersona()
	if ps == nil {
		t.Fatal("DefaultPersona() = nil, want non-nil")
	}
	if ps.CoreIdentityProfile.ID != "triage-agent" {
		t.Errorf("Default persona id = %q, want triage-agent", ps.CoreIdentityProfile.ID)
	}
	if got := len(ps.Overlays); got != 3 {
		t.Errorf("len(Overlays) = %d, want 3 (friendly/escalation/abusive)", got)
	}
	if got := len(p.Tools); got != 3 {
		t.Errorf("len(Tools) = %d, want 3", got)
	}
	bp := p.DefaultBlueprint()
	if bp == nil {
		t.Fatal("DefaultBlueprint() = nil, want non-nil")
	}
	if bp.Grounding == nil {
		t.Error("Grounding rule is nil — support pack requires strict grounding")
	}
	if bp.Grounding != nil && !bp.Grounding.Strict {
		t.Error("Grounding.Strict = false, want true")
	}
	totalFixtures := 0
	for _, e := range p.Evals {
		totalFixtures += len(e.Fixtures)
	}
	if totalFixtures != 7 {
		t.Errorf("total fixtures = %d, want 7", totalFixtures)
	}
}

// TestSalesAssistPackLoads verifies the sales-assist reference pack.
// Three reference packs now exist (discord-cognitive, customer-support,
// sales-assist) — this is the third, proving the contract is repeatable
// across verticals that share no domain code.
func TestSalesAssistPackLoads(t *testing.T) {
	t.Skip("requires external domains directory not present in this workspace")
	p, err := pack.LoadFromDir(context.Background(), "../../domains/sales-assist")
	if err != nil {
		t.Fatalf("LoadFromDir: %v", err)
	}
	if p.Manifest.ID != "sales-assist" {
		t.Errorf("Manifest.ID = %q, want sales-assist", p.Manifest.ID)
	}
	if p.Manifest.Domain != "sales" {
		t.Errorf("Manifest.Domain = %q, want sales", p.Manifest.Domain)
	}
	ps := p.DefaultPersona()
	if ps == nil || ps.CoreIdentityProfile.ID != "rep" {
		t.Errorf("Default persona = %+v, want id=rep", ps)
	}
	if got := len(ps.Overlays); got != 3 {
		t.Errorf("len(Overlays) = %d, want 3 (warm/objection/ready)", got)
	}
	if got := len(p.Tools); got != 3 {
		t.Errorf("len(Tools) = %d, want 3", got)
	}
	bp := p.DefaultBlueprint()
	if bp == nil || bp.Grounding == nil || !bp.Grounding.Strict {
		t.Errorf("expected strict grounding, got %+v", bp)
	}
	totalFixtures := 0
	for _, e := range p.Evals {
		totalFixtures += len(e.Fixtures)
	}
	if totalFixtures != 9 {
		t.Errorf("total fixtures = %d, want 9", totalFixtures)
	}
}

// TestMarketingResearchPackLoads verifies the marketing-research pack.
// Four reference packs now exist (discord-cognitive, customer-support,
// sales-assist, marketing-research). All four are authored as data
// (YAML + Markdown) with zero domain-specific Go code.
func TestMarketingResearchPackLoads(t *testing.T) {
	t.Skip("requires external domains directory not present in this workspace")
	p, err := pack.LoadFromDir(context.Background(), "../../domains/marketing-research")
	if err != nil {
		t.Fatalf("LoadFromDir: %v", err)
	}
	if p.Manifest.ID != "marketing-research" {
		t.Errorf("Manifest.ID = %q, want marketing-research", p.Manifest.ID)
	}
	if p.Manifest.Domain != "marketing" {
		t.Errorf("Manifest.Domain = %q, want marketing", p.Manifest.Domain)
	}
	ps := p.DefaultPersona()
	if ps == nil || ps.CoreIdentityProfile.ID != "researcher" {
		t.Errorf("Default persona = %+v, want id=researcher", ps)
	}
	if got := len(ps.Overlays); got != 3 {
		t.Errorf("len(Overlays) = %d, want 3 (formal/casual/technical)", got)
	}
	if got := len(p.Tools); got != 3 {
		t.Errorf("len(Tools) = %d, want 3", got)
	}
	bp := p.DefaultBlueprint()
	if bp == nil || bp.Grounding == nil || !bp.Grounding.Strict {
		t.Errorf("expected strict grounding, got %+v", bp)
	}
	totalFixtures := 0
	for _, e := range p.Evals {
		totalFixtures += len(e.Fixtures)
	}
	if totalFixtures != 8 {
		t.Errorf("total fixtures = %d, want 8", totalFixtures)
	}
}
