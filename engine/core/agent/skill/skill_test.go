package skill

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFileService(t *testing.T) {
	dir := t.TempDir()

	// Create test skill files
	os.WriteFile(filepath.Join(dir, "test-skill.md"), []byte("# Test Skill\n\nThis is a test skill."), 0o644)
	os.WriteFile(filepath.Join(dir, "another.md"), []byte("# Another Skill\n\nAnother one."), 0o644)

	svc := NewFileService(dir)

	t.Run("list discovers skills", func(t *testing.T) {
		skills := svc.List()
		if len(skills) != 2 {
			t.Fatalf("expected 2 skills, got %d", len(skills))
		}
	})

	t.Run("get by name", func(t *testing.T) {
		info, err := svc.Get("test-skill")
		if err != nil {
			t.Fatal(err)
		}
		if info.Name != "test-skill" {
			t.Fatalf("expected test-skill, got %s", info.Name)
		}
		if info.Description != "Test Skill" {
			t.Fatalf("expected 'Test Skill', got %q", info.Description)
		}
	})

	t.Run("load content", func(t *testing.T) {
		content, err := svc.Load("test-skill")
		if err != nil {
			t.Fatal(err)
		}
		if content != "# Test Skill\n\nThis is a test skill." {
			t.Fatalf("unexpected content: %q", content)
		}
	})

	t.Run("get missing skill", func(t *testing.T) {
		_, err := svc.Get("nonexistent")
		if err == nil {
			t.Fatal("expected error for missing skill")
		}
	})
}
