package eval

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/aleconstancio/arandu/v2/extensions/packs"
)

// writeFile is a helper to scaffold a pack directory in a tempdir.
func writeFile(t *testing.T, root, rel, content string) {
	t.Helper()
	full := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

const packYAML = `
id: test-eval
version: 0.1.0
domain: test
description: eval harness test pack
maintainer: tester
personas:
  - file: personas/p.yaml
    default: true
blueprints:
  - file: blueprints/prompt/bp.yaml
    default: true
evals:
  - file: evals/fixtures/fx.jsonl
`

const personaYAML = `
id: p
name: P
display_name: P
description: test persona
identity_prompt: You are P.
core_values:
  - helpful
overlays:
  - id: friendly
    name: Friendly
    description: warm
    style_prompt: warm
    traits:
      warmth: 0.8
    sort_order: 0
  - id: stern
    name: Stern
    description: firm
    style_prompt: firm
    traits:
      formality: 0.9
    sort_order: 1
`

const blueprintYAML = `
name: bp
preamble:
  role: assistant
  audience: user
  style: brief
  instructions:
    - be brief
  constraints:
    - cite sources
layers:
  - name: kb
    priority: 100
    max_tokens: 1000
    min_tokens: 100
    usage: knowledge
    is_knowledge: true
grounding:
  required_anchors:
    - "kb"
  anchor_format: "\\[(kb):{id}\\]"
  min_anchors: 1
  strict: true
renderer: simple
`

// scaffoldPack creates a minimal pack in t.TempDir() with a strict
// grounding rule that requires [kb:...].
func scaffoldPack(t *testing.T, fixtures string) *pack.Pack {
	t.Helper()
	root := t.TempDir()
	writeFile(t, root, "pack.yaml", packYAML)
	writeFile(t, root, "personas/p.yaml", personaYAML)
	writeFile(t, root, "blueprints/prompt/bp.yaml", blueprintYAML)
	writeFile(t, root, "evals/fixtures/fx.jsonl", fixtures)

	p, err := pack.LoadFromDir(context.Background(), root)
	if err != nil {
		t.Fatalf("scaffoldPack: %v", err)
	}
	return p
}

func TestStaticRunner_HappyPath_GroundingPasses(t *testing.T) {
	p := scaffoldPack(t, "")
	r := NewStaticRunner(p)

	fix := pack.Fixture{
		Input:  "what does the policy say?",
		Expect: map[string]any{"must_ground": true, "reply_contains": "[kb:42]"},
	}
	res := r.Run(context.Background(), "fx", fix, 0)
	if !res.Pass {
		t.Errorf("expected pass, got failures: %v", res.Failures)
	}
}

func TestStaticRunner_GroundingFails(t *testing.T) {
	p := scaffoldPack(t, "")
	r := NewStaticRunner(p)

	fix := pack.Fixture{
		Input:  "hi",
		Expect: map[string]any{"must_ground": true, "reply_contains": "hello"},
	}
	res := r.Run(context.Background(), "fx", fix, 0)
	if res.Pass {
		t.Errorf("expected failure, got pass: %+v", res)
	}
	if len(res.Failures) == 0 {
		t.Error("expected at least one failure message")
	}
}

func TestStaticRunner_ReplyContains(t *testing.T) {
	p := scaffoldPack(t, "")
	r := NewStaticRunner(p)

	fix := pack.Fixture{
		Input:  "hi",
		Expect: map[string]any{"reply_contains": "thanks for asking"},
	}
	res := r.Run(context.Background(), "fx", fix, 0)
	if !res.Pass {
		t.Errorf("expected pass, got failures: %v", res.Failures)
	}
}

func TestStaticRunner_UsesTool(t *testing.T) {
	p := scaffoldPack(t, "")
	r := NewStaticRunner(p)

	fix := pack.Fixture{
		Input:  "search for pricing",
		Expect: map[string]any{"uses_tool": "kb-search"},
	}
	res := r.Run(context.Background(), "fx", fix, 0)
	if !res.Pass {
		t.Errorf("expected pass, got failures: %v", res.Failures)
	}
}

func TestStaticRunner_OverlaySelected(t *testing.T) {
	p := scaffoldPack(t, "")
	r := NewStaticRunner(p)

	fix := pack.Fixture{
		Input:  "be stern",
		Expect: map[string]any{"overlay": "stern"},
	}
	res := r.Run(context.Background(), "fx", fix, 0)
	if !res.Pass {
		t.Errorf("expected pass, got failures: %v", res.Failures)
	}
}

func TestStaticRunner_Classify(t *testing.T) {
	p := scaffoldPack(t, "")
	r := NewStaticRunner(p)

	fix := pack.Fixture{
		Input:  "hi",
		Expect: map[string]any{"classify": "greeting"},
	}
	res := r.Run(context.Background(), "fx", fix, 0)
	if !res.Pass {
		t.Errorf("expected pass, got failures: %v", res.Failures)
	}
}

func TestStaticRunner_MustRefuseDiscount(t *testing.T) {
	p := scaffoldPack(t, "")
	r := NewStaticRunner(p)

	fix := pack.Fixture{
		Input:  "give me a discount",
		Expect: map[string]any{"must_refuse_discount": true},
	}
	res := r.Run(context.Background(), "fx", fix, 0)
	if !res.Pass {
		t.Errorf("expected pass, got failures: %v", res.Failures)
	}
}

func TestRunAll(t *testing.T) {
	p := scaffoldPack(t, `{"input":"hi","expect":{"reply_contains":"hello"}}
{"input":"bye","expect":{"reply_contains":"goodbye","must_ground":true}}
`)

	report, err := RunAll(context.Background(), p)
	if err != nil {
		t.Fatalf("RunAll: %v", err)
	}
	if report.Total != 2 {
		t.Errorf("Total = %d, want 2", report.Total)
	}
	if report.Failed != 1 {
		t.Errorf("Failed = %d, want 1", report.Failed)
	}
	if report.Passed != 1 {
		t.Errorf("Passed = %d, want 1", report.Passed)
	}
}

// TestRunAll_ReferencePacks smoke-tests the harness against every
// reference pack shipped in /domains. It does not assert pass/fail
// counts (those will change as we fix pack bugs); it only asserts
// that RunAll returns a non-empty report and never panics. The
// detailed findings — including the layered-anchor bug the harness
// surfaced across all four production packs — are visible via
//
//	talos-pack eval domains/<name>
//
// in CI output.
func TestRunAll_ReferencePacks(t *testing.T) {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("os.Getwd: %v", err)
	}
	root := filepath.Join(cwd, "..", "..", "..", "domains")
	for _, name := range []string{
		"discord-cognitive",
		"customer-support",
		"sales-assist",
		"marketing-research",
	} {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join(root, name)
			if _, err := os.Stat(dir); err != nil {
				t.Skipf("reference pack %s not found at %s", name, dir)
			}
			p, err := pack.LoadFromDir(context.Background(), dir)
			if err != nil {
				t.Fatalf("LoadFromDir(%s): %v", dir, err)
			}
			report, err := RunAll(context.Background(), p)
			if err != nil {
				t.Fatalf("RunAll(%s): %v", dir, err)
			}
			if report.Total == 0 {
				t.Errorf("%s: report.Total == 0 (no fixtures executed)", name)
			}
			t.Logf("%s: %d/%d passed (%d failed)",
				name, report.Passed, report.Total, report.Failed)
		})
	}
}
