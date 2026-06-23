package mcp

import (
	"fmt"
	"strconv"
	"time"
)

// PlaywrightConfig configures the Playwright MCP adapter.
type PlaywrightConfig struct {
	Headless      bool              // run browser headless (default: true)
	Timeout       time.Duration     // tool execution timeout (default: 60s)
	Env           map[string]string // extra env vars for the MCP process
	DisabledTools []string          // Playwright tools to disable
}

// playwrightServerConfig builds the ServerConfig for Playwright from a PlaywrightConfig.
func playwrightServerConfig(cfg PlaywrightConfig) ServerConfig {
	env := map[string]string{
		"HEADLESS": strconv.FormatBool(cfg.Headless),
	}
	for k, v := range cfg.Env {
		env[k] = v
	}

	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 60 * time.Second
	}

	return ServerConfig{
		Name:          "playwright",
		Type:          "stdio",
		Command:       "npx @playwright/mcp@latest",
		Timeout:       timeout,
		Env:           env,
		DisabledTools: cfg.DisabledTools,
	}
}

// NewPlaywrightAdapter creates an MCPAdapter pre-configured for Playwright.
// It configures the stdio transport for the Playwright MCP server via npx.
// The returned adapter is NOT connected — call Connect(ctx) before use.
func NewPlaywrightAdapter(cfg PlaywrightConfig) (*MCPAdapter, error) {
	adapter, err := NewMCPAdapter(playwrightServerConfig(cfg))
	if err != nil {
		return nil, fmt.Errorf("playwright adapter: %w", err)
	}

	return adapter, nil
}
