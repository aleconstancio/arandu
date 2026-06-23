package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type DiagnosticsParams struct {
	FilePath string `json:"file_path" description:"File path to get diagnostics for (optional, checks all if empty)"`
}

// NewDiagnosticsTool creates a tool that runs static analysis/diagnostics on code.
// Uses go vet, golangci-lint, or language-specific linters.
func NewDiagnosticsTool() BaseTool {
	return NewFuncTool(
		ToolInfo{
			Name:        "diagnostics",
			Description: "Runs static analysis and diagnostics on code files. Returns errors, warnings, and suggestions.",
			Parameters: map[string]any{
				"file_path": map[string]any{
					"type":        "string",
					"description": "File path to check (optional, checks project if empty)",
				},
			},
			Required: []string{},
		},
		func(ctx context.Context, input json.RawMessage) (ToolResponse, error) {
			var params DiagnosticsParams
			if err := json.Unmarshal(input, &params); err != nil {
				return ErrorResponse("invalid parameters"), nil
			}

			var results []string

			if params.FilePath != "" {
				// Diagnostics for a specific file
				diags, err := diagnoseFile(ctx, params.FilePath)
				if err != nil {
					return ErrorResponse(fmt.Sprintf("diagnostics failed: %v", err)), nil
				}
				results = diags
			} else {
				// Project-level diagnostics
				diags, err := diagnoseProject(ctx)
				if err != nil {
					return ErrorResponse(fmt.Sprintf("diagnostics failed: %v", err)), nil
				}
				results = diags
			}

			if len(results) == 0 {
				return TextResponse("no issues found"), nil
			}

			return TextResponse(strings.Join(results, "\n")), nil
		},
	)
}

func diagnoseFile(ctx context.Context, filePath string) ([]string, error) {
	ext := filepath.Ext(filePath)
	var results []string

	switch ext {
	case ".go":
		diags, err := runGoVet(ctx, filePath)
		if err != nil {
			return nil, err
		}
		results = append(results, diags...)
	case ".ts", ".tsx", ".js", ".jsx":
		diags, err := runTSLint(ctx, filePath)
		if err != nil {
			// TSLint not available, skip
			_ = err
		}
		results = append(results, diags...)
	}

	return results, nil
}

func diagnoseProject(ctx context.Context) ([]string, error) {
	var results []string

	// Try go vet if it's a Go project
	if _, err := os.Stat("go.mod"); err == nil {
		diags, err := runGoVet(ctx, "./...")
		if err == nil {
			results = append(results, diags...)
		}
	}

	return results, nil
}

func runGoVet(ctx context.Context, target string) ([]string, error) {
	cmd := exec.CommandContext(ctx, "go", "vet", target)
	cmd.Dir = "."
	output, err := cmd.CombinedOutput()
	if err != nil {
		// go vet returns non-zero on findings
		lines := strings.Split(string(output), "\n")
		var results []string
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if line != "" && !strings.HasPrefix(line, "#") {
				results = append(results, line)
			}
		}
		if len(results) == 0 && err != nil {
			return nil, fmt.Errorf("go vet: %w", err)
		}
		return results, nil
	}
	return nil, nil
}

func runTSLint(ctx context.Context, filePath string) ([]string, error) {
	// Try npx tsc --noEmit for type checking
	if _, err := os.Stat("node_modules/.bin/tsc"); err == nil {
		cmd := exec.CommandContext(ctx, "npx", "tsc", "--noEmit", "--pretty", filePath)
		output, err := cmd.CombinedOutput()
		if err != nil {
			lines := strings.Split(string(output), "\n")
			var results []string
			for _, line := range lines {
				line = strings.TrimSpace(line)
				if line != "" && strings.Contains(line, "error TS") {
					results = append(results, line)
				}
			}
			return results, nil
		}
	}
	return nil, nil
}
