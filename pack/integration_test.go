package pack_test

import (
	"context"
	"testing"

	"github.com/aleconstancio/probat/pack"
)

func TestLegalBRPackLoads(t *testing.T) {
	p, err := pack.LoadFromDir(context.Background(), "reference/legal-br")
	if err != nil {
		t.Fatalf("LoadFromDir(reference/legal-br) failed: %v", err)
	}
	if p.Manifest.ID != "legal-br" {
		t.Errorf("Manifest.ID = %q, want legal-br", p.Manifest.ID)
	}
	if got := len(p.Prompts); got != 1 {
		t.Errorf("len(Prompts) = %d, want 1", got)
	}
	if got := len(p.Evals); got != 1 {
		t.Errorf("len(Evals) = %d, want 1", got)
	}
	if gate := p.BuildGate(); gate == nil {
		t.Fatal("BuildGate() = nil")
	}
	if anon := p.BuildAnonymizer(); anon == nil {
		t.Fatal("BuildAnonymizer() = nil")
	}
}
