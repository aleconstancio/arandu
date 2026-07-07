package lsp

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewService(t *testing.T) {
	svc := NewService(map[string]ServerConfig{
		"go":         {Command: "gopls"},
		"typescript": {Command: "typescript-language-server", Args: []string{"--stdio"}},
	})

	langs := svc.SupportedLanguages()
	assert.Len(t, langs, 2)
	assert.Contains(t, langs, "go")
	assert.Contains(t, langs, "typescript")
}

func TestEmptyService(t *testing.T) {
	svc := NewService(nil)
	assert.Empty(t, svc.SupportedLanguages())
}

func TestDiagnosticMarshalJSON(t *testing.T) {
	d := Diagnostic{
		File:     "main.go",
		Line:     10,
		Column:   5,
		Message:  "undefined variable",
		Source:   "go vet",
		Severity: 1,
	}

	data, err := json.Marshal(d)
	assert.NoError(t, err)

	var result map[string]any
	err = json.Unmarshal(data, &result)
	assert.NoError(t, err)

	assert.Equal(t, "main.go", result["file"])
	assert.Equal(t, float64(10), result["line"])
	assert.Equal(t, "undefined variable", result["message"])
	assert.Equal(t, "error", result["severity_name"])

	d2 := Diagnostic{Severity: 2}
	data2, _ := json.Marshal(d2)
	var r2 map[string]any
	json.Unmarshal(data2, &r2)
	assert.Equal(t, "warning", r2["severity_name"])

	d3 := Diagnostic{Severity: 3}
	data3, _ := json.Marshal(d3)
	var r3 map[string]any
	json.Unmarshal(data3, &r3)
	assert.Equal(t, "info", r3["severity_name"])
}

func TestSplitLines(t *testing.T) {
	tests := []struct {
		input    string
		expected []string
	}{
		{"a\nb\nc", []string{"a", "b", "c"}},
		{"single", []string{"single"}},
		{"", nil},
		{"line1\n", []string{"line1"}},
	}
	for _, tt := range tests {
		got := splitLines(tt.input)
		assert.Equal(t, tt.expected, got)
	}
}

func TestExtractFile(t *testing.T) {
	assert.Equal(t, "main.go", extractFile("main.go:5:1: undefined"))
	assert.Equal(t, "", extractFile("no colon here"))
}
