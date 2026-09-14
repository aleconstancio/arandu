package arandu

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoad_YAML(t *testing.T) {
	content := `
port: 4000
default_model: "anthropic/claude-3"
default_provider: "gemini"
debug: true
session_max_age: "1h"
session_max_turns: 50
`
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if cfg.Port != 4000 {
		t.Errorf("Port: got %d, want 4000", cfg.Port)
	}
	if cfg.DefaultModel != "anthropic/claude-3" {
		t.Errorf("DefaultModel: got %q", cfg.DefaultModel)
	}
	if cfg.DefaultProvider != "gemini" {
		t.Errorf("DefaultProvider: got %q", cfg.DefaultProvider)
	}
	if !cfg.Debug {
		t.Error("expected Debug true")
	}
	if cfg.SessionMaxAge != time.Hour {
		t.Errorf("SessionMaxAge: got %v, want 1h", cfg.SessionMaxAge)
	}
	if cfg.SessionMaxTurns != 50 {
		t.Errorf("SessionMaxTurns: got %d, want 50", cfg.SessionMaxTurns)
	}
}

func TestLoad_YAMLWithProviders(t *testing.T) {
	content := `
port: 5000
providers:
  openrouter:
    type: openai-compat
    base_url: "https://openrouter.ai/api/v1"
    api_key: "test-key"
`
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if cfg.Port != 5000 {
		t.Errorf("Port: got %d, want 5000", cfg.Port)
	}
	p, ok := cfg.Providers["openrouter"]
	if !ok {
		t.Fatal("expected openrouter provider")
	}
	if p.APIKey != "test-key" {
		t.Errorf("APIKey: got %q", p.APIKey)
	}
}

func TestLoad_FileNotFound(t *testing.T) {
	_, err := Load("/nonexistent/config.yaml")
	if err == nil {
		t.Fatal("expected error for nonexistent file")
	}
}

func TestLoad_InvalidYAML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.yaml")
	if err := os.WriteFile(path, []byte("{{{{invalid"), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error for invalid YAML")
	}
}

func TestLoadFromEnv_Defaults(t *testing.T) {
	// Clear relevant env vars
	for _, k := range []string{
		"ARANDU_PORT", "ARANDU_MODEL", "ARANDU_DEFAULT_PROVIDER",
		"ARANDU_OPENROUTER_API_KEY", "ARANDU_GEMINI_API_KEY", "ARANDU_DEBUG",
	} {
		os.Unsetenv(k)
	}

	cfg := LoadFromEnv()
	if cfg.Port != 8081 {
		t.Errorf("Port: got %d, want 8081", cfg.Port)
	}
	if cfg.DefaultModel != "openai/gpt-4o" {
		t.Errorf("DefaultModel: got %q", cfg.DefaultModel)
	}
	if cfg.DefaultProvider != "openrouter" {
		t.Errorf("DefaultProvider: got %q", cfg.DefaultProvider)
	}
	if cfg.Debug {
		t.Error("expected Debug false")
	}
}

func TestLoadFromEnv_Port(t *testing.T) {
	os.Setenv("ARANDU_PORT", "3000")
	defer os.Unsetenv("ARANDU_PORT")

	cfg := LoadFromEnv()
	if cfg.Port != 3000 {
		t.Errorf("Port: got %d, want 3000", cfg.Port)
	}
}

func TestLoadFromEnv_Model(t *testing.T) {
	os.Setenv("ARANDU_MODEL", "custom/model")
	defer os.Unsetenv("ARANDU_MODEL")

	cfg := LoadFromEnv()
	if cfg.DefaultModel != "custom/model" {
		t.Errorf("DefaultModel: got %q", cfg.DefaultModel)
	}
}

func TestLoadFromEnv_DefaultProvider(t *testing.T) {
	os.Setenv("ARANDU_DEFAULT_PROVIDER", "gemini")
	defer os.Unsetenv("ARANDU_DEFAULT_PROVIDER")

	cfg := LoadFromEnv()
	if cfg.DefaultProvider != "gemini" {
		t.Errorf("DefaultProvider: got %q", cfg.DefaultProvider)
	}
}

func TestLoadFromEnv_DatabaseURL(t *testing.T) {
	os.Setenv("ARANDU_DATABASE_URL", "postgres://localhost/db")
	defer os.Unsetenv("ARANDU_DATABASE_URL")

	cfg := LoadFromEnv()
	if cfg.DatabaseURL != "postgres://localhost/db" {
		t.Errorf("DatabaseURL: got %q", cfg.DatabaseURL)
	}
}

func TestLoadFromEnv_JWTSecret(t *testing.T) {
	os.Setenv("ARANDU_JWT_SECRET", "s3cret")
	defer os.Unsetenv("ARANDU_JWT_SECRET")

	cfg := LoadFromEnv()
	if cfg.JWTSecret != "s3cret" {
		t.Errorf("JWTSecret: got %q", cfg.JWTSecret)
	}
}

func TestLoadFromEnv_DebugTrue(t *testing.T) {
	os.Setenv("ARANDU_DEBUG", "true")
	defer os.Unsetenv("ARANDU_DEBUG")

	cfg := LoadFromEnv()
	if !cfg.Debug {
		t.Error("expected Debug true")
	}
}

func TestLoadFromEnv_DebugOne(t *testing.T) {
	os.Setenv("ARANDU_DEBUG", "1")
	defer os.Unsetenv("ARANDU_DEBUG")

	cfg := LoadFromEnv()
	if !cfg.Debug {
		t.Error("expected Debug true for ARANDU_DEBUG=1")
	}
}

func TestLoadFromEnv_DebugFalse(t *testing.T) {
	os.Setenv("ARANDU_DEBUG", "false")
	defer os.Unsetenv("ARANDU_DEBUG")

	cfg := LoadFromEnv()
	if cfg.Debug {
		t.Error("expected Debug false")
	}
}

func TestLoadFromEnv_InvalidPortIgnored(t *testing.T) {
	os.Setenv("ARANDU_PORT", "not-a-number")
	defer os.Unsetenv("ARANDU_PORT")

	cfg := LoadFromEnv()
	if cfg.Port != 8081 {
		t.Errorf("Port: got %d, want 8081 (default)", cfg.Port)
	}
}
