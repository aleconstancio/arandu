// Package config provides configuration loading for talos-agentd from JSON files and environment variables.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/aleconstancio/talos/engine/providers/llmiface"
)

var (
	ErrMissingJWTSecret = errors.New("missing JWT secret")
	ErrNoProviders      = errors.New("no providers configured")
)

type MCPServerConfig struct {
	Name    string            `json:"name" jsonschema:"description=Server display name"`
	Type    string            `json:"type" jsonschema:"description=Server type"`
	Command string            `json:"command,omitempty" jsonschema:"description=Command to launch the MCP server"`
	URL     string            `json:"url,omitempty" jsonschema:"description=URL for SSE-based MCP servers"`
	Timeout int               `json:"timeout,omitempty" jsonschema:"description=Connection timeout in seconds"`
	Env     map[string]string `json:"env,omitempty" jsonschema:"description=Environment variables for the server process"`
}

type AgentConfig struct {
	Port            string                         `json:"port" jsonschema:"description=Port to listen on,default=8081"`
	JWTSecret       []byte                         `json:"-" jsonschema:"description=JWT signing secret (required)"`
	Providers       map[string]llmiface.ProviderConfig `json:"providers" jsonschema:"description=LLM provider configurations"`
	DefaultModel    string                         `json:"default_model" jsonschema:"description=Default model ID,default=openai/gpt-4o"`
	DefaultProvider string                         `json:"default_provider" jsonschema:"description=Default provider name,default=openrouter"`
	PackPath        string                         `json:"pack_path,omitempty" jsonschema:"description=Path to a Domain Pack directory to load at startup"`
	MCP             map[string]MCPServerConfig     `json:"mcp,omitempty" jsonschema:"description=MCP server configurations"`
	Debug           bool                           `json:"debug" jsonschema:"description=Enable debug logging,default=false"`
	CORSOrigins     []string                       `json:"cors_origins,omitempty" jsonschema:"description=Allowed CORS origins"`
	MaxTurns        int                            `json:"max_turns,omitempty" jsonschema:"description=Max turns per session before FIFO eviction,default=100"`
	MaxSessionAge   string                         `json:"max_session_age,omitempty" jsonschema:"description=Max session age before cleanup (e.g., 24h, 7d),default=24h"`
}

func Load(path string) (*AgentConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	cfg := &AgentConfig{}
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, err
	}
	cfg.applyDefaults()
	return cfg, nil
}

func LoadFromEnv() (*AgentConfig, error) {
	cfg := &AgentConfig{}
	cfg.Port = getEnv("TALOS_AGENT_PORT", "8081")
	cfg.DefaultModel = getEnv("TALOS_DEFAULT_MODEL", "openai/gpt-4o")
	cfg.DefaultProvider = getEnv("TALOS_DEFAULT_PROVIDER", "openrouter")
	cfg.Debug = os.Getenv("TALOS_DEBUG") == "true"
	cfg.PackPath = os.Getenv("TALOS_PACK")

	corsRaw := os.Getenv("CORS_ORIGINS")
	if corsRaw != "" {
		var origins []string
		for _, origin := range strings.Split(corsRaw, ",") {
			trimmed := strings.TrimSpace(origin)
			if trimmed != "" {
				origins = append(origins, trimmed)
			}
		}
		cfg.CORSOrigins = origins
	}

	jwtSecret := os.Getenv("TALOS_JWT_SECRET")
	if jwtSecret == "" {
		return nil, fmt.Errorf("TALOS_JWT_SECRET environment variable is required")
	}
	cfg.JWTSecret = []byte(jwtSecret)

	openrouterAPIKey := os.Getenv("OPENROUTER_API_KEY")
	if openrouterAPIKey != "" {
		if cfg.Providers == nil {
			cfg.Providers = make(map[string]llmiface.ProviderConfig)
		}
		cfg.Providers["openrouter"] = llmiface.ProviderConfig{
			Name:    "openrouter",
			Type:    "openrouter",
			BaseURL: "https://openrouter.ai/api/v1",
			APIKey:  openrouterAPIKey,
		}
	}

	geminiAPIKey := os.Getenv("GEMINI_API_KEY")
	if geminiAPIKey != "" {
		if cfg.Providers == nil {
			cfg.Providers = make(map[string]llmiface.ProviderConfig)
		}
		cfg.Providers["gemini"] = llmiface.ProviderConfig{
			Name:    "gemini",
			Type:    "gemini",
			BaseURL: "https://generativelanguage.googleapis.com/v1beta",
			APIKey:  geminiAPIKey,
		}
	}

	cfg.applyDefaults()
	return cfg, nil
}

func (c *AgentConfig) applyDefaults() {
	if c.Port == "" {
		c.Port = "8081"
	}
	if c.DefaultModel == "" {
		c.DefaultModel = "openai/gpt-4o"
	}
	if c.DefaultProvider == "" {
		c.DefaultProvider = "openrouter"
	}
	if c.MaxTurns <= 0 {
		c.MaxTurns = 100
	}
	if c.MaxSessionAge == "" {
		c.MaxSessionAge = "24h"
	}
}

// Validate checks the config for required fields and valid values.
func (c *AgentConfig) Validate() error {
	if len(c.JWTSecret) == 0 {
		return fmt.Errorf("%w: JWTSecret is required", ErrMissingJWTSecret)
	}
	if len(c.Providers) == 0 {
		return fmt.Errorf("%w: at least one provider must be configured", ErrNoProviders)
	}
	if c.DefaultProvider != "" {
		if _, ok := c.Providers[c.DefaultProvider]; !ok {
			return fmt.Errorf("default_provider %q not found in providers", c.DefaultProvider)
		}
	}
	return nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
