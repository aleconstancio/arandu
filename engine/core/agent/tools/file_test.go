package tools

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestGrepTool_MemoryUsage(t *testing.T) {
	largeContent := strings.Repeat("test line\n", 100000)
	os.WriteFile("large_file.txt", []byte(largeContent), 0644)
	defer os.Remove("large_file.txt")

	tool := &GrepTool{}
	result, err := tool.Run(context.Background(), json.RawMessage(`{"pattern": "test", "path": "large_file.txt"}`))

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result.Content, "test line") {
		t.Error("expected to find matching lines")
	}
}

func TestGlobTool_RecursivePattern(t *testing.T) {
	os.MkdirAll("testdir/sub1/sub2", 0755)
	os.WriteFile("testdir/sub1/sub2/file.txt", []byte("content"), 0644)
	defer os.RemoveAll("testdir")

	tool := NewGlobTool()
	result, err := tool.Run(context.Background(), json.RawMessage(`{"pattern": "testdir/**/*.txt"}`))

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result.Content, "file.txt") {
		t.Errorf("expected to find file.txt, got: %s", result.Content)
	}
}
