package pack

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestPack_TraversalRejected(t *testing.T) {
	badRoot := t.TempDir()
	writeFile(t, badRoot, "pack.yaml", `
id: bad
version: 0.1.0
domain: test
description: traversal test
maintainer: test
prompts:
  - file: ../../etc/passwd
`)
	if _, err := LoadFromDir(context.Background(), badRoot); err == nil {
		t.Fatal("expected path traversal error")
	}
	_ = os.Remove(filepath.Join(badRoot, "pack.yaml"))
}
