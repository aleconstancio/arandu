package mcp

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// ObscuraConfig configures the Obscura MCP adapter.
type ObscuraConfig struct {
	Stealth       bool              // enable anti-detection mode (default: false)
	Proxy         string            // HTTP/SOCKS5 proxy URL
	Timeout       time.Duration     // tool execution timeout (default: 60s)
	Workers       int               // number of parallel worker processes (default: 1)
	Env           map[string]string // extra env vars for the MCP process
	DisabledTools []string          // Obscura tools to disable
}

// obscuraCommand builds the full obscura CLI command string from an ObscuraConfig.
func obscuraCommand(cfg ObscuraConfig) string {
	parts := []string{"obscura", "mcp"}

	if cfg.Stealth {
		parts = append(parts, "--stealth")
	}
	if cfg.Proxy != "" {
		parts = append(parts, "--proxy", cfg.Proxy)
	}
	if cfg.Workers > 0 {
		parts = append(parts, "--workers", strconv.Itoa(cfg.Workers))
	}

	return strings.Join(parts, " ")
}

// ObscuraServerConfig builds the ServerConfig for Obscura from an ObscuraConfig.
// This is exported for use by higher-level packages (e.g., arandu options).
func ObscuraServerConfig(cfg ObscuraConfig) ServerConfig {
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 60 * time.Second
	}

	env := make(map[string]string)
	for k, v := range cfg.Env {
		env[k] = v
	}

	return ServerConfig{
		Name:          "obscura",
		Type:          "stdio",
		Command:       obscuraCommand(cfg),
		Timeout:       timeout,
		Env:           env,
		DisabledTools: cfg.DisabledTools,
	}
}

// NewObscuraAdapter creates an MCPAdapter pre-configured for Obscura.
// It configures the stdio transport for the Obscura MCP server.
// The returned adapter is NOT connected — call Connect(ctx) before use.
func NewObscuraAdapter(cfg ObscuraConfig) (*MCPAdapter, error) {
	adapter, err := NewMCPAdapter(ObscuraServerConfig(cfg))
	if err != nil {
		return nil, fmt.Errorf("obscura adapter: %w", err)
	}

	return adapter, nil
}
