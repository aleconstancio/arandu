package context

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadGlobalNoFiles(t *testing.T) {
	svc := &FileService{globalPaths: []string{"/nonexistent/path"}}
	result := svc.LoadGlobal()
	if result != "" {
		t.Fatalf("expected empty, got %q", result)
	}
}

func TestLoadProjectNoFiles(t *testing.T) {
	svc := NewService()
	result := svc.LoadProject("/nonexistent/dir")
	if result != "" {
		t.Fatalf("expected empty, got %q", result)
	}
}

func TestLoadProjectWithFile(t *testing.T) {
	dir := t.TempDir()
	err := os.WriteFile(filepath.Join(dir, "AGENTS.md"), []byte("test content"), 0644)
	if err != nil {
		t.Fatal(err)
	}

	svc := NewService()
	result := svc.LoadProject(dir)
	if result != "test content" {
		t.Fatalf("expected 'test content', got %q", result)
	}
}

func TestLoadAllEmpty(t *testing.T) {
	svc := &FileService{globalPaths: []string{"/nonexistent"}}
	result := svc.LoadAll("/nonexistent")
	if result != "" {
		t.Fatalf("expected empty, got %q", result)
	}
}
