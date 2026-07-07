package projinit

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAnalyzeGoProject(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main"), 0o644)
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module test"), 0o644)
	os.WriteFile(filepath.Join(dir, "Dockerfile"), []byte("FROM scratch"), 0o644)
	os.WriteFile(filepath.Join(dir, "foo_test.go"), []byte("package foo"), 0o644)
	os.Mkdir(filepath.Join(dir, "internal"), 0o755)
	os.Mkdir(filepath.Join(dir, "cmd"), 0o755)

	svc := NewService()
	info, err := svc.Analyze(dir)

	assert.NoError(t, err)
	assert.Equal(t, "go", info.Language)
	assert.Equal(t, "go", info.BuildTool)
	assert.True(t, info.HasTests)
	assert.True(t, info.HasDocker)
	assert.Contains(t, info.Patterns, "Go internal package pattern")
	assert.Contains(t, info.Patterns, "cmd/ directory for entry points")
}

func TestAnalyzeEmptyDir(t *testing.T) {
	dir := t.TempDir()

	svc := NewService()
	info, err := svc.Analyze(dir)

	assert.NoError(t, err)
	assert.Equal(t, "", info.Language)
	assert.Equal(t, "", info.BuildTool)
	assert.False(t, info.HasTests)
}

func TestGenerate(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "app.py"), []byte("import"), 0o644)

	svc := NewService()
	err := svc.Generate(dir)
	assert.NoError(t, err)

	data, err := os.ReadFile(filepath.Join(dir, "AGENTS.md"))
	assert.NoError(t, err)
	content := string(data)
	assert.Contains(t, content, "# Project Context")
	assert.Contains(t, content, "python")
}
