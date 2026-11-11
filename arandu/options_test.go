package arandu

import (
	"slices"
	"testing"
	"time"

	"github.com/urupedev/arandu/v2/engine/memory/vector"
)

func TestWithPort_SetsPort(t *testing.T) {
	cfg := &Config{}
	WithPort(4000)(cfg)
	if cfg.Port != 4000 {
		t.Errorf("Port: got %d, want 4000", cfg.Port)
	}
}

func TestWithModel_SetsModel(t *testing.T) {
	cfg := &Config{}
	WithModel("test-model")(cfg)
	if cfg.DefaultModel != "test-model" {
		t.Errorf("DefaultModel: got %q", cfg.DefaultModel)
	}
}

func TestWithProvider_SetsProviderAndDefault(t *testing.T) {
	cfg := &Config{}
	pcfg := ProviderConfig{Type: "gemini", APIKey: "k"}
	WithProvider("gemini", pcfg)(cfg)
	if cfg.DefaultProvider != "gemini" {
		t.Errorf("DefaultProvider: got %q", cfg.DefaultProvider)
	}
	if cfg.Providers == nil {
		t.Fatal("expected Providers map")
	}
	if cfg.Providers["gemini"].APIKey != "k" {
		t.Errorf("APIKey: got %q", cfg.Providers["gemini"].APIKey)
	}
}

func TestWithProvider_NilMapInitialized(t *testing.T) {
	cfg := &Config{}
	WithProvider("x", ProviderConfig{})(cfg)
	if cfg.Providers == nil {
		t.Fatal("expected Providers map to be initialized")
	}
}

func TestWithOpenRouter_SetsConfig(t *testing.T) {
	cfg := &Config{}
	WithOpenRouter("ak")(cfg)
	if cfg.DefaultProvider != "openrouter" {
		t.Errorf("DefaultProvider: got %q", cfg.DefaultProvider)
	}
	p := cfg.Providers["openrouter"]
	if p.Type != "openai-compat" {
		t.Errorf("Type: got %q", p.Type)
	}
	if p.BaseURL != "https://openrouter.ai/api/v1" {
		t.Errorf("BaseURL: got %q", p.BaseURL)
	}
	if p.APIKey != "ak" {
		t.Errorf("APIKey: got %q", p.APIKey)
	}
}

func TestWithOpenRouter_NilMapInitialized(t *testing.T) {
	cfg := &Config{}
	WithOpenRouter("k")(cfg)
	if cfg.Providers == nil {
		t.Fatal("expected Providers map initialized")
	}
}

func TestWithGemini_SetsConfig(t *testing.T) {
	cfg := &Config{}
	WithGemini("gk")(cfg)
	if cfg.DefaultProvider != "gemini" {
		t.Errorf("DefaultProvider: got %q", cfg.DefaultProvider)
	}
	p := cfg.Providers["gemini"]
	if p.Type != "gemini" {
		t.Errorf("Type: got %q", p.Type)
	}
	if p.BaseURL != "https://generativelanguage.googleapis.com/v1beta" {
		t.Errorf("BaseURL: got %q", p.BaseURL)
	}
	if p.APIKey != "gk" {
		t.Errorf("APIKey: got %q", p.APIKey)
	}
}

func TestWithPack_SetsPath(t *testing.T) {
	cfg := &Config{}
	WithPack("/data/packs")(cfg)
	if cfg.PackPath != "/data/packs" {
		t.Errorf("PackPath: got %q", cfg.PackPath)
	}
}

func TestWithDatabase_SetsURL(t *testing.T) {
	cfg := &Config{}
	WithDatabase("postgres://db")(cfg)
	if cfg.DatabaseURL != "postgres://db" {
		t.Errorf("DatabaseURL: got %q", cfg.DatabaseURL)
	}
}

func TestWithJWTSecret_SetsSecret(t *testing.T) {
	cfg := &Config{}
	WithJWTSecret("secret")(cfg)
	if cfg.JWTSecret != "secret" {
		t.Errorf("JWTSecret: got %q", cfg.JWTSecret)
	}
}

func TestWithSessionMaxAge_SetsDuration(t *testing.T) {
	cfg := &Config{}
	WithSessionMaxAge(time.Hour)(cfg)
	if cfg.SessionMaxAge != time.Hour {
		t.Errorf("SessionMaxAge: got %v", cfg.SessionMaxAge)
	}
}

func TestWithSessionMaxTurns_SetsCount(t *testing.T) {
	cfg := &Config{}
	WithSessionMaxTurns(200)(cfg)
	if cfg.SessionMaxTurns != 200 {
		t.Errorf("SessionMaxTurns: got %d", cfg.SessionMaxTurns)
	}
}

func TestWithMCP_SetsConfig(t *testing.T) {
	cfg := &Config{}
	mcfg := MCPConfig{Type: "stdio", Command: "server"}
	WithMCP("tools", mcfg)(cfg)
	if cfg.MCP == nil {
		t.Fatal("expected MCP map")
	}
	if cfg.MCP["tools"].Command != "server" {
		t.Errorf("Command: got %q", cfg.MCP["tools"].Command)
	}
}

func TestWithMCP_NilMapInitialized(t *testing.T) {
	cfg := &Config{}
	WithMCP("x", MCPConfig{})(cfg)
	if cfg.MCP == nil {
		t.Fatal("expected MCP map initialized")
	}
}

func TestWithDebug_SetsDebug(t *testing.T) {
	cfg := &Config{}
	WithDebug()(cfg)
	if !cfg.Debug {
		t.Error("expected Debug true")
	}
}

func TestUnsupportedOptions(t *testing.T) {
	all := []Option{
		WithMCP("docs", MCPConfig{Type: "stdio", Command: "mcp-docs"}),
		WithPack("./pack"),
		WithVectorStore(vector.NewInMemoryProvider()),
	}
	tests := []struct {
		name string
		opts []Option
		want []string
	}{
		{"none", nil, nil},
		{"mcp", all[:1], []string{"WithMCP"}},
		{"pack", all[1:2], []string{"WithPack"}},
		{"vector", all[2:], []string{"WithVectorStore"}},
		{"all", all, []string{"WithMCP", "WithPack", "WithVectorStore"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := defaultConfig()
			for _, opt := range tt.opts {
				opt(cfg)
			}
			got := cfg.unsupportedOptions()
			if !slices.Equal(got, tt.want) {
				t.Fatalf("unsupportedOptions() = %v, want %v", got, tt.want)
			}
			for _, opt := range got {
				if unsupportedOptionUse[opt] == "" {
					t.Errorf("option %s has no replacement guidance", opt)
				}
			}
		})
	}
}

func TestOptions_AreComposable(t *testing.T) {
	cfg := &Config{}
	opts := []Option{
		WithPort(3000),
		WithDebug(),
		WithModel("test"),
		WithOpenRouter("k"),
	}
	for _, opt := range opts {
		opt(cfg)
	}
	if cfg.Port != 3000 {
		t.Errorf("Port: got %d", cfg.Port)
	}
	if !cfg.Debug {
		t.Error("expected Debug true")
	}
	if cfg.DefaultModel != "test" {
		t.Errorf("DefaultModel: got %q", cfg.DefaultModel)
	}
	if cfg.DefaultProvider != "openrouter" {
		t.Errorf("DefaultProvider: got %q", cfg.DefaultProvider)
	}
}
