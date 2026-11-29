package pack

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestPack_ToolDefinitionsAndTraversalRejected(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "pack.yaml", validManifest)
	writeFile(t, root, "tools/echo.yaml", validTool)
	writeFile(t, root, "blueprints/default/review.yaml", validBlueprint)
	writeFile(t, root, "evals/fixtures/smoke.jsonl", validFixture)

	p, err := LoadFromDir(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	defs := ToolDefinitions(p)
	if len(defs) != 1 || defs[0].Name != "echo" {
		t.Fatalf("unexpected ToolDefinitions: %+v", defs)
	}

	badRoot := t.TempDir()
	writeFile(t, badRoot, "pack.yaml", `
id: bad
version: 1.0.0
domain: test
description: traversal test
maintainer: test
tools:
  - file: ../../etc/passwd
`)
	if _, err := LoadFromDir(context.Background(), badRoot); err == nil {
		t.Fatal("expected path traversal error")
	}
	_ = os.Remove(filepath.Join(badRoot, "pack.yaml"))
}
