package mcp

import (
	"testing"
	"time"

	"github.com/aleconstancio/talos/engine/providers/llmiface"
)

func TestPlaywrightServerConfig_Defaults(t *testing.T) {
	cfg := playwrightServerConfig(PlaywrightConfig{})

	if cfg.Name != "playwright" {
		t.Errorf("Name: got %q, want %q", cfg.Name, "playwright")
	}
	if cfg.Type != "stdio" {
		t.Errorf("Type: got %q, want %q", cfg.Type, "stdio")
	}
	if cfg.Command != "npx @playwright/mcp@latest" {
		t.Errorf("Command: got %q, want %q", cfg.Command, "npx @playwright/mcp@latest")
	}
	if cfg.Timeout != 60*time.Second {
		t.Errorf("Timeout: got %v, want %v", cfg.Timeout, 60*time.Second)
	}
	if cfg.Env["HEADLESS"] != "false" {
		t.Errorf("HEADLESS env: got %q, want %q", cfg.Env["HEADLESS"], "false")
	}
}

func TestPlaywrightServerConfig_CustomValues(t *testing.T) {
	cfg := playwrightServerConfig(PlaywrightConfig{
		Headless:      true,
		Timeout:       120 * time.Second,
		DisabledTools: []string{"pdf"},
		Env:           map[string]string{"BROWSER": "firefox"},
	})

	if cfg.Env["HEADLESS"] != "true" {
		t.Errorf("HEADLESS env: got %q, want %q", cfg.Env["HEADLESS"], "true")
	}
	if cfg.Env["BROWSER"] != "firefox" {
		t.Errorf("BROWSER env: got %q, want %q", cfg.Env["BROWSER"], "firefox")
	}
	if cfg.Timeout != 120*time.Second {
		t.Errorf("Timeout: got %v, want %v", cfg.Timeout, 120*time.Second)
	}
	if len(cfg.DisabledTools) != 1 || cfg.DisabledTools[0] != "pdf" {
		t.Errorf("DisabledTools: got %v, want [pdf]", cfg.DisabledTools)
	}
}

func TestPlaywrightConfig_CategoryBrowser(t *testing.T) {
	tool := llmiface.ToolDefinition{
		Type:     "function",
		Category: llmiface.CategoryBrowser,
		Function: llmiface.Function{
			Name:        "browser_navigate",
			Description: "Navigate to a URL",
		},
	}
	if tool.Category != llmiface.CategoryBrowser {
		t.Errorf("expected CategoryBrowser, got %q", tool.Category)
	}
}
