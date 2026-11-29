package pack_test

import (
	"context"
	"testing"

	"github.com/aleconstancio/arandu/pack"
)

func TestCustomerSupportPackLoads(t *testing.T) {
	p, err := pack.LoadFromDir(context.Background(), "reference/customer-support")
	if err != nil {
		t.Fatalf("LoadFromDir(reference/customer-support) failed: %v", err)
	}
	if p.Manifest.ID != "customer-support" {
		t.Errorf("Manifest.ID = %q, want customer-support", p.Manifest.ID)
	}
	if got := len(p.Tools); got != 3 {
		t.Errorf("len(Tools) = %d, want 3", got)
	}
	if got := len(p.Blueprints); got != 1 {
		t.Errorf("len(Blueprints) = %d, want 1", got)
	}
	if p.DefaultBlueprint() == nil {
		t.Fatal("DefaultBlueprint() = nil, want non-nil")
	}
	if got := len(p.Prompts); got != 1 {
		t.Errorf("len(Prompts) = %d, want 1", got)
	}
	if got := len(p.Evals); got != 2 {
		t.Errorf("len(Evals) = %d, want 2", got)
	}
	if gate := p.BuildGate(); gate == nil {
		t.Fatal("BuildGate() = nil")
	}
	if anon := p.BuildAnonymizer(); anon == nil {
		t.Fatal("BuildAnonymizer() = nil")
	}
}
