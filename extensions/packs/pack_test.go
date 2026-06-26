package pack

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// writeFile is a tiny helper to scaffold a pack directory in a tempdir.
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

const validManifest = `
id: test-pack
version: 0.1.0
domain: test
description: A test pack
maintainer: tester

personas:
  - file: personas/agent.yaml
    default: true
tools:
  - file: tools/echo.yaml
blueprints:
  - file: blueprints/prompt/default.yaml
    default: true
evals:
  - file: evals/fixtures/smoke.jsonl
`

const validPersona = `
id: agent
name: Agent
display_name: Agent
description: A simple agent
identity_prompt: |
  You are a test agent.
core_values:
  - helpful
overlays:
  - id: friendly
    name: Friendly
    style_prompt: |
      Speak warmly.
    traits:
      warmth: 0.8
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
  audience: end-user
  style: concise
  instructions:
    - Be helpful
  constraints:
    - Do not hallucinate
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
{"input":"bye","expect":{"reply_contains":"goodbye"}}
`

func TestLoadFromDir_Success(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "pack.yaml", validManifest)
	writeFile(t, root, "personas/agent.yaml", validPersona)
	writeFile(t, root, "tools/echo.yaml", validTool)
	writeFile(t, root, "blueprints/prompt/default.yaml", validBlueprint)
	writeFile(t, root, "evals/fixtures/smoke.jsonl", validFixture)

	p, err := LoadFromDir(context.Background(), root)
	if err != nil {
		t.Fatalf("LoadFromDir: %v", err)
	}

	if p.Manifest.ID != "test-pack" {
		t.Errorf("Manifest.ID = %q, want test-pack", p.Manifest.ID)
	}
	if p.Manifest.Version != "0.1.0" {
		t.Errorf("Manifest.Version = %q, want 0.1.0", p.Manifest.Version)
	}
	if got := len(p.Personas); got != 1 {
		t.Fatalf("len(Personas) = %d, want 1", got)
	}
	if p.Personas[0].CoreIdentityProfile.ID != "agent" {
		t.Errorf("Persona ID = %q, want agent", p.Personas[0].CoreIdentityProfile.ID)
	}
	if got := len(p.Personas[0].Overlays); got != 1 {
		t.Errorf("len(Overlays) = %d, want 1", got)
	}
	if got := len(p.Tools); got != 1 {
		t.Fatalf("len(Tools) = %d, want 1", got)
	}
	if p.Tools[0].Name != "echo" {
		t.Errorf("Tool.Name = %q, want echo", p.Tools[0].Name)
	}
	if got := len(p.Blueprints); got != 1 {
		t.Fatalf("len(Blueprints) = %d, want 1", got)
	}
	if p.Blueprints[0].Name != "default" {
		t.Errorf("Blueprint.Name = %q, want default", p.Blueprints[0].Name)
	}
	if got := len(p.Evals); got != 1 {
		t.Fatalf("len(Evals) = %d, want 1", got)
	}
}

func TestLoadFromDir_MissingManifest(t *testing.T) {
	root := t.TempDir()
	_, err := LoadFromDir(context.Background(), root)
	if err == nil {
		t.Fatal("expected error for missing pack.yaml, got nil")
	}
}

func TestLoadFromDir_InvalidYAML(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "pack.yaml", "id: [broken: yaml")
	_, err := LoadFromDir(context.Background(), root)
	if err == nil {
		t.Fatal("expected error for invalid YAML, got nil")
	}
}

func TestLoadFromDir_EmptyPack(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "pack.yaml", `
id: minimal
version: 0.1.0
domain: minimal
description: Just a manifest
maintainer: tester
`)
	p, err := LoadFromDir(context.Background(), root)
	if err != nil {
		t.Fatalf("LoadFromDir: %v", err)
	}
	if p.Manifest.ID != "minimal" {
		t.Errorf("Manifest.ID = %q, want minimal", p.Manifest.ID)
	}
	if len(p.Personas) != 0 || len(p.Tools) != 0 || len(p.Blueprints) != 0 {
		t.Errorf("empty pack should have empty slices, got %+v", p)
	}
}

func TestLoadFromDir_BrokenPersonaReference(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "pack.yaml", `
id: bad
version: 0.1.0
domain: bad
description: bad pack
maintainer: tester
personas:
  - file: personas/missing.yaml
    default: true
`)
	_, err := LoadFromDir(context.Background(), root)
	if err == nil {
		t.Fatal("expected error for missing persona file, got nil")
	}
}

func TestLoadFromDir_DuplicatePersonaIDs(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "pack.yaml", `
id: dup
version: 0.1.0
domain: dup
description: dup pack
maintainer: tester
personas:
  - file: a.yaml
    default: true
  - file: b.yaml
`)
	writeFile(t, root, "a.yaml", validPersona)
	writeFile(t, root, "b.yaml", validPersona)
	_, err := LoadFromDir(context.Background(), root)
	if err == nil {
		t.Fatal("expected error for duplicate persona IDs, got nil")
	}
}

func TestLoadFromDir_DefaultPersonaMissing(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "pack.yaml", `
id: nodefault
version: 0.1.0
domain: nodefault
description: no default
maintainer: tester
personas:
  - file: a.yaml
    default: true
  - file: b.yaml
    default: true
`)
	writeFile(t, root, "a.yaml", validPersona)
	writeFile(t, root, "b.yaml", validPersona)
	_, err := LoadFromDir(context.Background(), root)
	if err == nil {
		t.Fatal("expected error when two personas are marked default, got nil")
	}
}
