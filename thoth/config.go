package thoth

import "time"

// Config holds the Thoth server configuration.
type Config struct {
	Port            int
	DefaultModel    string
	DefaultProvider string
	Providers       map[string]ProviderConfig
	MCP             map[string]MCPConfig
	PackPath        string
	DatabaseURL     string
	JWTSecret       string
	SessionMaxAge   time.Duration
	SessionMaxTurns int
	Debug           bool
}

// ProviderConfig holds LLM provider configuration.
type ProviderConfig struct {
	Type    string `json:"type"`
	BaseURL string `json:"base_url"`
	APIKey  string `json:"api_key"`
}

// MCPConfig holds MCP server configuration.
type MCPConfig struct {
	Type    string            `json:"type"`
	Command string            `json:"command,omitempty"`
	URL     string            `json:"url,omitempty"`
	Args    []string          `json:"args,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
	Timeout int               `json:"timeout,omitempty"`
}

func defaultConfig() *Config {
	return &Config{
		Port:            8081,
		DefaultModel:    "openai/gpt-4o",
		DefaultProvider: "openrouter",
		Providers:       make(map[string]ProviderConfig),
		SessionMaxAge:   24 * time.Hour,
		SessionMaxTurns: 100,
	}
}
