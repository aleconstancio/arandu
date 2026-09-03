package legal

import (
	"context"
	"testing"

	"github.com/aleconstancio/arandu/v2/engine/core/prompt/promptcore"
)

func TestNewLegalBlueprint(t *testing.T) {
	bp := NewLegalBlueprint()

	if bp.Name != "legal" {
		t.Errorf("Name = %q, want %q", bp.Name, "legal")
	}

	if len(bp.Layers) != 4 {
		t.Errorf("Layers = %d, want 4", len(bp.Layers))
	}

	expectedLayers := []string{
		"statute_knowledge",
		"jurisprudence",
		"client_context",
		"conversation_history",
	}

	seen := make(map[string]bool)
	for _, layer := range bp.Layers {
		seen[layer.Name] = true
	}
	for _, name := range expectedLayers {
		if !seen[name] {
			t.Errorf("missing layer %q", name)
		}
	}

	if bp.Compliance == nil {
		t.Fatal("Compliance is nil")
	}
	if !bp.Compliance.LGPDCompliant {
		t.Error("LGPDCompliant = false, want true")
	}
	if !bp.Compliance.OABCompliant {
		t.Error("OABCompliant = false, want true")
	}
}

func TestLegalBlueprintValidation(t *testing.T) {
	bp := NewLegalBlueprint()
	if err := bp.Validate(); err != nil {
		t.Errorf("Validate() error = %v", err)
	}
}

func TestConflictOfInterestGate(t *testing.T) {
	gate := &ConflictOfInterestGate{}

	if gate.Name() != "conflict_of_interest" {
		t.Errorf("Name() = %q, want %q", gate.Name(), "conflict_of_interest")
	}

	// Test without legal context
	result, err := gate.Check(context.Background(), nil)
	if err != nil {
		t.Fatalf("Check() error = %v", err)
	}
	if result.Status != promptcore.GatePass {
		t.Errorf("Status = %q, want %q", result.Status, promptcore.GatePass)
	}

	// Test with legal context
	lc := &LegalContext{
		TenantID: "tenant-123",
		ItemID:   "item-456",
	}
	ctx := ContextWithLegal(context.Background(), lc)
	result, err = gate.Check(ctx, nil)
	if err != nil {
		t.Fatalf("Check() error = %v", err)
	}
	if result.Status != promptcore.GatePass {
		t.Errorf("Status = %q, want %q", result.Status, promptcore.GatePass)
	}
}

func TestLGPDConsentGate(t *testing.T) {
	gate := &LGPDConsentGate{}

	if gate.Name() != "lgpd_consent" {
		t.Errorf("Name() = %q, want %q", gate.Name(), "lgpd_consent")
	}

	result, err := gate.Check(context.Background(), nil)
	if err != nil {
		t.Fatalf("Check() error = %v", err)
	}
	if result.Status != promptcore.GatePass {
		t.Errorf("Status = %q, want %q", result.Status, promptcore.GatePass)
	}
}

func TestJurisdictionGate(t *testing.T) {
	gate := &JurisdictionGate{}

	if gate.Name() != "jurisdiction" {
		t.Errorf("Name() = %q, want %q", gate.Name(), "jurisdiction")
	}

	result, err := gate.Check(context.Background(), nil)
	if err != nil {
		t.Fatalf("Check() error = %v", err)
	}
	if result.Status != promptcore.GatePass {
		t.Errorf("Status = %q, want %q", result.Status, promptcore.GatePass)
	}
}

func TestLegalGates(t *testing.T) {
	gates := LegalGates()
	if len(gates) != 3 {
		t.Errorf("LegalGates() returned %d gates, want 3", len(gates))
	}

	names := make(map[string]bool)
	for _, gate := range gates {
		names[gate.Name()] = true
	}

	expected := []string{
		"conflict_of_interest",
		"lgpd_consent",
		"jurisdiction",
	}

	for _, name := range expected {
		if !names[name] {
			t.Errorf("LegalGates() missing gate %q", name)
		}
	}
}
