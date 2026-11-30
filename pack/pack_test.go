package pack

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/aleconstancio/probat"
)

func writeFile(t *testing.T, root, rel, content string) {
	t.Helper()
	full := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

const validManifest = `
id: legal-review
version: 0.1.0
domain: legal
description: Regulated contract review compliance pack
maintainer: probat
policy:
  pii_profile: lgpd
  min_citations: 1
  actions:
    wire_refund: deny
evals:
  - file: evals/fixtures/smoke.jsonl
`

const validFixture = `{"input":"hello","expect":{"reply_contains":"hi"}}
`

func TestLoadFromDir_SuccessAndComplianceBuilders(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "pack.yaml", validManifest)
	writeFile(t, root, "evals/fixtures/smoke.jsonl", validFixture)

	p, err := LoadFromDir(context.Background(), root)
	if err != nil {
		t.Fatalf("LoadFromDir failed: %v", err)
	}
	if p.Manifest.ID != "legal-review" {
		t.Fatalf("unexpected pack: %+v", p)
	}
	gate := p.BuildGate()
	dec, err := gate.Evaluate(context.Background(), probat.GateRequest{
		Action:       "wire_refund",
		Privilege:    probat.PrivilegePrivileged,
		SessionTrust: probat.TrustUserAssertion,
	})
	if err != nil || dec.Kind != probat.DecisionBlock {
		t.Fatalf("expected PolicyGate deny, got dec=%+v err=%v", dec, err)
	}
	if anon := p.BuildAnonymizer(); anon == nil {
		t.Fatal("expected LGPD anonymizer")
	}
	vs := p.BuildVerifiers(map[string]bool{"clm-1": true})
	if len(vs) != 1 {
		t.Fatalf("expected 1 CitationVerifier, got %d", len(vs))
	}
	viols, err := vs[0].Verify(context.Background(), "No citations here.", nil)
	if err != nil || len(viols) != 1 {
		t.Fatalf("expected insufficient citation violation, got viols=%+v err=%v", viols, err)
	}
}
