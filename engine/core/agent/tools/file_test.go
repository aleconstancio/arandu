package tools

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGrepTool_MemoryUsage(t *testing.T) {
	dir := t.TempDir()
	largeContent := strings.Repeat("test line\n", 100000)
	path := filepath.Join(dir, "large_file.txt")
	os.WriteFile(path, []byte(largeContent), 0644)

	tool := &GrepTool{}
	result, err := tool.Run(context.Background(), json.RawMessage(`{"pattern": "test", "path": "`+path+`"}`))

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result.Content, "test line") {
		t.Error("expected to find matching lines")
	}
}

func TestGrepTool_DirectoryWalking(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.go"), []byte("package main\nfunc main() {}\n"), 0644)
	sub := filepath.Join(dir, "sub")
	os.MkdirAll(sub, 0755)
	os.WriteFile(filepath.Join(sub, "b.go"), []byte("package sub\nfunc Helper() {}\n"), 0644)
	os.WriteFile(filepath.Join(sub, "c.txt"), []byte("not go\n"), 0644)

	tool := &GrepTool{}
	result, err := tool.Run(context.Background(), json.RawMessage(`{"pattern": "func", "path": "`+dir+`"}`))

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result.Content, "a.go") || !strings.Contains(result.Content, "b.go") {
		t.Errorf("expected to find matches in both .go files, got:\n%s", result.Content)
	}
}

func TestGrepTool_DirectoryWalking_NestedDirs(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "a", "b", "c"), 0755)
	os.WriteFile(filepath.Join(dir, "a", "b", "c", "deep.go"), []byte("package c\n// deeply nested\n"), 0644)

	tool := &GrepTool{}
	result, err := tool.Run(context.Background(), json.RawMessage(`{"pattern": "nested", "path": "`+dir+`"}`))

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result.Content, "deeply nested") {
		t.Errorf("expected to find match in deeply nested file, got:\n%s", result.Content)
	}
}

func TestGrepTool_IncludeFilter(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.go"), []byte("package main\n"), 0644)
	os.WriteFile(filepath.Join(dir, "b.txt"), []byte("package main\n"), 0644)

	tool := &GrepTool{}
	result, err := tool.Run(context.Background(), json.RawMessage(`{"pattern": "package", "path": "`+dir+`", "include": "*.go"}`))

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result.Content, "a.go") {
		t.Errorf("expected to find match in a.go, got:\n%s", result.Content)
	}
	if strings.Contains(result.Content, "b.txt") {
		t.Errorf("expected NOT to find match in b.txt, got:\n%s", result.Content)
	}
}

func TestGrepTool_OutputHasFilePathAndLineNumbers(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "hello.go"), []byte("line1\nmatch here\nline3\n"), 0644)

	tool := &GrepTool{}
	result, err := tool.Run(context.Background(), json.RawMessage(`{"pattern": "match", "path": "`+filepath.Join(dir, "hello.go")+`"}`))

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result.Content, "hello.go:2:") {
		t.Errorf("expected output to contain 'hello.go:2:', got:\n%s", result.Content)
	}
}

func TestGrepTool_ErrorResponseNotRawError(t *testing.T) {
	tool := &GrepTool{}

	_, err := tool.Run(context.Background(), json.RawMessage(`{"pattern": "test", "path": "/nonexistent/path"}`))
	if err != nil {
		t.Fatalf("expected nil error (tool returns error response), got: %v", err)
	}

	result, err := tool.Run(context.Background(), json.RawMessage(`{"pattern": "test", "path": "/nonexistent/path"}`))
	if err != nil {
		t.Fatalf("expected nil error, got: %v", err)
	}
	if !result.IsError {
		t.Error("expected IsError=true for nonexistent path")
	}
}

func TestGrepTool_DefaultPathEmptyString(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "target.go"), []byte("needle here\n"), 0644)

	tool := &GrepTool{}
	result, err := tool.Run(context.Background(), json.RawMessage(`{"pattern": "needle", "path": ""}`))

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result.Content, "needle here") {
		t.Errorf("expected to find 'needle here' when searching '.', got:\n%s", result.Content)
	}
}

func TestGrepTool_MaxResultLimit(t *testing.T) {
	dir := t.TempDir()
	var sb strings.Builder
	for i := 0; i < 150; i++ {
		sb.WriteString("match\n")
	}
	os.WriteFile(filepath.Join(dir, "many.txt"), []byte(sb.String()), 0644)

	tool := &GrepTool{}
	result, err := tool.Run(context.Background(), json.RawMessage(`{"pattern": "match", "path": "`+filepath.Join(dir, "many.txt")+`"}`))

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(result.Content), "\n")
	if len(lines) > 100 {
		t.Errorf("expected at most 100 results, got %d", len(lines))
	}
}

func TestGrepTool_InvalidRegexReturnsErrorResponse(t *testing.T) {
	tool := &GrepTool{}
	result, err := tool.Run(context.Background(), json.RawMessage(`{"pattern": "[invalid", "path": "."}`))

	if err != nil {
		t.Fatalf("expected nil error, got: %v", err)
	}
	if !result.IsError {
		t.Error("expected IsError=true for invalid regex")
	}
}

func TestGlobTool_RecursivePattern(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "sub1", "sub2"), 0755)
	os.WriteFile(filepath.Join(dir, "sub1", "sub2", "file.txt"), []byte("content"), 0644)

	tool := NewGlobTool()
	result, err := tool.Run(context.Background(), json.RawMessage(`{"pattern": "`+filepath.Join("**", "*.txt")+`", "path": "`+dir+`"}`))

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result.Content, "file.txt") {
		t.Errorf("expected to find file.txt, got: %s", result.Content)
	}
}
