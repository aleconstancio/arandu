package arandu

import (
	"testing"
	"time"
)

func TestNewServer_Defaults(t *testing.T) {
	s := NewServer()
	if s.config == nil {
		t.Fatal("expected non-nil config")
	}
	if s.config.Port != 8060 {
		t.Errorf("Port: got %d, want 8060", s.config.Port)
	}
	if s.config.DefaultModel != "openai/gpt-4o" {
		t.Errorf("DefaultModel: got %q, want %q", s.config.DefaultModel, "openai/gpt-4o")
	}
	if s.config.DefaultProvider != "openrouter" {
		t.Errorf("DefaultProvider: got %q, want %q", s.config.DefaultProvider, "openrouter")
	}
	if s.config.SessionMaxAge != 24*time.Hour {
		t.Errorf("SessionMaxAge: got %v, want 24h", s.config.SessionMaxAge)
	}
	if s.config.SessionMaxTurns != 100 {
		t.Errorf("SessionMaxTurns: got %d, want 100", s.config.SessionMaxTurns)
	}
}

func TestNewServer_WithOpenRouter(t *testing.T) {
	s := NewServer(WithOpenRouter("test-key"))
	provider, ok := s.config.Providers["openrouter"]
	if !ok {
		t.Fatal("expected openrouter provider to be registered")
	}
	if provider.Type != "openai-compat" {
		t.Errorf("Type: got %q, want %q", provider.Type, "openai-compat")
	}
	if provider.BaseURL != "https://openrouter.ai/api/v1" {
		t.Errorf("BaseURL: got %q, want %q", provider.BaseURL, "https://openrouter.ai/api/v1")
	}
	if provider.APIKey != "test-key" {
		t.Errorf("APIKey: got %q, want %q", provider.APIKey, "test-key")
	}
	if s.config.DefaultProvider != "openrouter" {
		t.Errorf("DefaultProvider: got %q, want %q", s.config.DefaultProvider, "openrouter")
	}
}

func TestNewServer_WithPort(t *testing.T) {
	s := NewServer(WithPort(9090))
	if s.config.Port != 9090 {
		t.Errorf("Port: got %d, want 9090", s.config.Port)
	}
}

func TestNewServer_WithDebug(t *testing.T) {
	s := NewServer(WithDebug())
	if !s.config.Debug {
		t.Error("expected Debug to be true")
	}
}

func TestNewServer_WithModel(t *testing.T) {
	s := NewServer(WithModel("anthropic/claude-3"))
	if s.config.DefaultModel != "anthropic/claude-3" {
		t.Errorf("DefaultModel: got %q, want %q", s.config.DefaultModel, "anthropic/claude-3")
	}
}

func TestNewServer_WithProvider(t *testing.T) {
	cfg := ProviderConfig{Type: "gemini", APIKey: "k"}
	s := NewServer(WithProvider("gemini", cfg))
	if s.config.DefaultProvider != "gemini" {
		t.Errorf("DefaultProvider: got %q, want %q", s.config.DefaultProvider, "gemini")
	}
	stored, ok := s.config.Providers["gemini"]
	if !ok {
		t.Fatal("expected gemini provider")
	}
	if stored.APIKey != "k" {
		t.Errorf("APIKey: got %q, want %q", stored.APIKey, "k")
	}
}

func TestNewServer_WithPack(t *testing.T) {
	s := NewServer(WithPack("/data/packs/myapp"))
	if s.config.PackPath != "/data/packs/myapp" {
		t.Errorf("PackPath: got %q", s.config.PackPath)
	}
}

func TestNewServer_WithDatabase(t *testing.T) {
	s := NewServer(WithDatabase("postgres://localhost/test"))
	if s.config.DatabaseURL != "postgres://localhost/test" {
		t.Errorf("DatabaseURL: got %q", s.config.DatabaseURL)
	}
}

func TestNewServer_WithJWTSecret(t *testing.T) {
	s := NewServer(WithJWTSecret("s3cret"))
	if s.config.JWTSecret != "s3cret" {
		t.Errorf("JWTSecret: got %q", s.config.JWTSecret)
	}
}

func TestNewServer_WithSessionMaxAge(t *testing.T) {
	s := NewServer(WithSessionMaxAge(1e9))
	if s.config.SessionMaxAge != 1e9 {
		t.Errorf("SessionMaxAge: got %v", s.config.SessionMaxAge)
	}
}

func TestNewServer_WithSessionMaxTurns(t *testing.T) {
	s := NewServer(WithSessionMaxTurns(50))
	if s.config.SessionMaxTurns != 50 {
		t.Errorf("SessionMaxTurns: got %d, want 50", s.config.SessionMaxTurns)
	}
}

func TestNewServer_WithMCP(t *testing.T) {
	mcfg := MCPConfig{Type: "stdio", Command: "mcp-server"}
	s := NewServer(WithMCP("tools", mcfg))
	if s.config.MCP == nil {
		t.Fatal("expected MCP map to be initialized")
	}
	stored, ok := s.config.MCP["tools"]
	if !ok {
		t.Fatal("expected tools MCP config")
	}
	if stored.Command != "mcp-server" {
		t.Errorf("Command: got %q", stored.Command)
	}
}

func TestNewServer_WithGemini(t *testing.T) {
	s := NewServer(WithGemini("gkey"))
	provider, ok := s.config.Providers["gemini"]
	if !ok {
		t.Fatal("expected gemini provider")
	}
	if provider.Type != "gemini" {
		t.Errorf("Type: got %q, want %q", provider.Type, "gemini")
	}
	if provider.APIKey != "gkey" {
		t.Errorf("APIKey: got %q, want %q", provider.APIKey, "gkey")
	}
	if s.config.DefaultProvider != "gemini" {
		t.Errorf("DefaultProvider: got %q, want %q", s.config.DefaultProvider, "gemini")
	}
}

func TestNewServer_MultipleOptions(t *testing.T) {
	s := NewServer(
		WithPort(3000),
		WithDebug(),
		WithModel("custom/model"),
		WithOpenRouter("key1"),
	)
	if s.config.Port != 3000 {
		t.Errorf("Port: got %d", s.config.Port)
	}
	if !s.config.Debug {
		t.Error("expected Debug true")
	}
	if s.config.DefaultModel != "custom/model" {
		t.Errorf("DefaultModel: got %q", s.config.DefaultModel)
	}
	if s.config.DefaultProvider != "openrouter" {
		t.Errorf("DefaultProvider: got %q", s.config.DefaultProvider)
	}
}
