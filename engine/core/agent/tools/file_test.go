package tools

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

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
