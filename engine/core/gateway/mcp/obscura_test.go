package mcp

import (
	"testing"
	"time"
)

func TestObscuraServerConfig_Defaults(t *testing.T) {
	cfg := ObscuraServerConfig(ObscuraConfig{})

	if cfg.Name != "obscura" {
		t.Errorf("Name: got %q, want %q", cfg.Name, "obscura")
	}
	if cfg.Type != "stdio" {
		t.Errorf("Type: got %q, want %q", cfg.Type, "stdio")
	}
	if cfg.Command != "obscura mcp" {
		t.Errorf("Command: got %q, want %q", cfg.Command, "obscura mcp")
	}
	if cfg.Timeout != 60*time.Second {
		t.Errorf("Timeout: got %v, want %v", cfg.Timeout, 60*time.Second)
	}
	if len(cfg.Env) != 0 {
		t.Errorf("Env: got %v, want empty", cfg.Env)
	}
	if len(cfg.DisabledTools) != 0 {
		t.Errorf("DisabledTools: got %v, want empty", cfg.DisabledTools)
	}
}

func TestObscuraServerConfig_Stealth(t *testing.T) {
	cfg := ObscuraServerConfig(ObscuraConfig{Stealth: true})

	if cfg.Command != "obscura mcp --stealth" {
		t.Errorf("Command: got %q, want %q", cfg.Command, "obscura mcp --stealth")
	}
}

func TestObscuraServerConfig_Proxy(t *testing.T) {
	cfg := ObscuraServerConfig(ObscuraConfig{
		Proxy: "socks5://127.0.0.1:1080",
	})

	expected := "obscura mcp --proxy socks5://127.0.0.1:1080"
	if cfg.Command != expected {
		t.Errorf("Command: got %q, want %q", cfg.Command, expected)
	}
}

func TestObscuraServerConfig_Workers(t *testing.T) {
	cfg := ObscuraServerConfig(ObscuraConfig{Workers: 4})

	if cfg.Command != "obscura mcp --workers 4" {
		t.Errorf("Command: got %q, want %q", cfg.Command, "obscura mcp --workers 4")
	}
}

func TestObscuraServerConfig_AllOptions(t *testing.T) {
	cfg := ObscuraServerConfig(ObscuraConfig{
		Stealth:       true,
		Proxy:         "http://proxy:8080",
		Workers:       8,
		Timeout:       120 * time.Second,
		DisabledTools: []string{"browser_close", "browser_console_messages"},
		Env:           map[string]string{"OBSCURA_LOG": "debug"},
	})

	if cfg.Timeout != 120*time.Second {
		t.Errorf("Timeout: got %v, want %v", cfg.Timeout, 120*time.Second)
	}
	if cfg.Env["OBSCURA_LOG"] != "debug" {
		t.Errorf("Env OBSCURA_LOG: got %q, want %q", cfg.Env["OBSCURA_LOG"], "debug")
	}
	if len(cfg.DisabledTools) != 2 {
		t.Errorf("DisabledTools: got %v, want [browser_close browser_console_messages]", cfg.DisabledTools)
	}

	// Verify command includes all flags
	if !containsFlag(cfg.Command, "--stealth") {
		t.Error("Command missing --stealth flag")
	}
	if !containsFlag(cfg.Command, "--proxy http://proxy:8080") {
		t.Error("Command missing --proxy flag")
	}
	if !containsFlag(cfg.Command, "--workers 8") {
		t.Error("Command missing --workers flag")
	}
}

func TestObscuraCommand_FlagOrdering(t *testing.T) {
	// Flags should be in consistent order
	cfg1 := obscuraCommand(ObscuraConfig{Stealth: true, Proxy: "p"})
	cfg2 := obscuraCommand(ObscuraConfig{Stealth: true, Proxy: "p"})

	if cfg1 != cfg2 {
		t.Errorf("non-deterministic command: %q != %q", cfg1, cfg2)
	}
}

func TestObscuraCommand_NoProxyEmpty(t *testing.T) {
	cmd := obscuraCommand(ObscuraConfig{})
	if cmd != "obscura mcp" {
		t.Errorf("Command: got %q, want %q", cmd, "obscura mcp")
	}
}

func containsFlag(cmd, flag string) bool {
	return len(flag) > 0 && len(cmd) >= len(flag) && contains(cmd, flag)
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
