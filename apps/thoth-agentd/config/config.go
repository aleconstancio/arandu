// Package config provides configuration loading for thoth-agentd from JSON files and environment variables.
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/aleconstancio/thoth/go-libs/llmiface"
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
	MCP             map[string]MCPServerConfig     `json:"mcp,omitempty" jsonschema:"description=MCP server configurations"`
	Debug           bool                           `json:"debug" jsonschema:"description=Enable debug logging,default=false"`
	CORSOrigins     []string                       `json:"cors_origins,omitempty" jsonschema:"description=Allowed CORS origins"`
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
	cfg.Port = getEnv("THOTH_AGENT_PORT", "8081")
	cfg.DefaultModel = getEnv("THOTH_DEFAULT_MODEL", "openai/gpt-4o")
	cfg.DefaultProvider = getEnv("THOTH_DEFAULT_PROVIDER", "openrouter")
	cfg.Debug = os.Getenv("THOTH_DEBUG") == "true"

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

	jwtSecret := os.Getenv("THOTH_JWT_SECRET")
	if jwtSecret == "" {
		return nil, fmt.Errorf("THOTH_JWT_SECRET environment variable is required")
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
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
