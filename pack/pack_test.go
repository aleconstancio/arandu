package pack

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/aleconstancio/arandu"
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
version: 1.0.0
domain: legal
description: Regulated contract review compliance pack
maintainer: arandu
policy:
  pii_profile: lgpd
  min_citations: 1
  tools:
    wire_refund: deny
tools:
  - file: tools/echo.yaml
blueprints:
  - file: blueprints/default/review.yaml
    default: true
evals:
  - file: evals/fixtures/smoke.jsonl
`

const validTool = `
name: echo
description: Echo back input
type: built-in
builtin:
  handler: echo.Handler
`

const validBlueprint = `
name: default
preamble:
  role: assistant
  audience: legal_counsel
  style: precise
  instructions:
    - Cite primary sources using [clm-...] anchors.
  constraints:
    - Never fabricate citations.
layers:
  - name: system
    priority: 100
    max_tokens: 500
    min_tokens: 100
    usage: system_prompt
    is_knowledge: false
renderer: simple
`

const validFixture = `{"input":"hello","expect":{"reply_contains":"hi"}}
`

func TestLoadFromDir_SuccessAndComplianceBuilders(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "pack.yaml", validManifest)
	writeFile(t, root, "tools/echo.yaml", validTool)
	writeFile(t, root, "blueprints/default/review.yaml", validBlueprint)
	writeFile(t, root, "evals/fixtures/smoke.jsonl", validFixture)

	p, err := LoadFromDir(context.Background(), root)
	if err != nil {
		t.Fatalf("LoadFromDir failed: %v", err)
	}
	if p.Manifest.ID != "legal-review" || len(p.Tools) != 1 || p.DefaultBlueprint() == nil {
		t.Fatalf("unexpected pack: %+v", p)
	}
	gate := p.BuildGate()
	dec, err := gate.Evaluate(context.Background(), arandu.GateRequest{
		Action:       "tool.execute",
		SessionTrust: arandu.TrustUserAssertion,
		Tool:         &arandu.ToolDefinition{Name: "wire_refund", Privilege: arandu.PrivilegePrivileged},
	})
	if err != nil || dec.Kind != arandu.DecisionBlock {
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
