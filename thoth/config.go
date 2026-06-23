package thoth

import (
	"fmt"
	"os"
	"time"

	"github.com/aleconstancio/thoth/core/agent/acp"
	agentctx "github.com/aleconstancio/thoth/core/agent/context"
	"github.com/aleconstancio/thoth/core/agent/hooks"
	"github.com/aleconstancio/thoth/core/agent/lsp"
	"github.com/aleconstancio/thoth/core/agent/mode"
	"github.com/aleconstancio/thoth/core/agent/orchestrate"
	"github.com/aleconstancio/thoth/core/agent/permission"
	"github.com/aleconstancio/thoth/core/agent/policy"
	"github.com/aleconstancio/thoth/core/agent/projinit"
	"github.com/aleconstancio/thoth/core/agent/question"
	"github.com/aleconstancio/thoth/core/agent/reference"
	"github.com/aleconstancio/thoth/core/agent/share"
	"github.com/aleconstancio/thoth/core/agent/skill"
	"github.com/aleconstancio/thoth/core/agent/snapshot"
	"github.com/aleconstancio/thoth/core/agent/tools"
	"github.com/aleconstancio/thoth/core/context/compact"
	"github.com/aleconstancio/thoth/infra/cost"
	"github.com/aleconstancio/thoth/memory"
	"github.com/aleconstancio/thoth/memory/vector"
	"github.com/aleconstancio/thoth/session"
	"gopkg.in/yaml.v3"
)

// Config holds the Thoth server configuration.
type Config struct {
	Port            int                       `yaml:"port" json:"port"`
	DefaultModel    string                    `yaml:"default_model" json:"default_model"`
	DefaultProvider string                    `yaml:"default_provider" json:"default_provider"`
	Providers       map[string]ProviderConfig  `yaml:"providers" json:"providers"`
	MCP             map[string]MCPConfig       `yaml:"mcp" json:"mcp"`
	PackPath        string                    `yaml:"pack_path" json:"pack_path"`
	DatabaseURL     string                    `yaml:"database_url" json:"database_url"`
	JWTSecret       string                    `yaml:"jwt_secret" json:"jwt_secret"`
	CORSOrigins     []string                  `yaml:"cors_origins" json:"cors_origins"`
	RateLimitRPM    int                       `yaml:"rate_limit_rpm" json:"rate_limit_rpm"`
	SessionMaxAge   time.Duration             `yaml:"session_max_age" json:"session_max_age"`
	SessionMaxTurns  int                       `yaml:"session_max_turns" json:"session_max_turns"`
	Debug            bool                      `yaml:"debug" json:"debug"`
	ComplianceProfile string                   `yaml:"compliance_profile" json:"compliance_profile"`
	LearningEnabled  bool                      `yaml:"learning_enabled" json:"learning_enabled"`

	Orchestrator  orchestrate.Orchestrator    `yaml:"-" json:"-"`
	CostTracker   cost.CostTracker            `yaml:"-" json:"-"`
	ApprovalGate  interface{}                 `yaml:"-" json:"-"`
	BudgetLimit   *cost.BudgetLimit           `yaml:"-" json:"-"`
	PermMode      permission.PermissionMode   `yaml:"-" json:"-"`
	PermApprover  permission.Approver         `yaml:"-" json:"-"`
	BuiltinTools  []tools.BaseTool            `yaml:"-" json:"-"`
	Compactor     *compact.Compactor          `yaml:"-" json:"-"`
	PolicyService policy.Service              `yaml:"-" json:"-"`
	ModeService   mode.Service                `yaml:"-" json:"-"`
	SkillService  skill.Service               `yaml:"-" json:"-"`
	RefService    reference.Service           `yaml:"-" json:"-"`
	ShareService  share.Service               `yaml:"-" json:"-"`
	SnapService   snapshot.Service            `yaml:"-" json:"-"`
	QuestionSvc   question.Service            `yaml:"-" json:"-"`
	ACPSvc        acp.Service                 `yaml:"-" json:"-"`
	SearchProvider tools.SearchProvider        `yaml:"-" json:"-"`
	LSPService    lsp.Service                 `yaml:"-" json:"-"`
	HookService   hooks.Service               `yaml:"-" json:"-"`
	CtxService    agentctx.Service            `yaml:"-" json:"-"`
	InitService   *projinit.FileService       `yaml:"-" json:"-"`
	DisabledTools []string                    `yaml:"-" json:"-"`
	DisabledSkills []string                   `yaml:"-" json:"-"`

	sessionStore   session.Store             `yaml:"-" json:"-"`
	memoryProvider memory.MemoryProvider     `yaml:"-" json:"-"`
	vectorStore    vector.VectorProvider     `yaml:"-" json:"-"`
}

// ProviderConfig holds LLM provider configuration.
type ProviderConfig struct {
	Type    string            `yaml:"type" json:"type"`
	BaseURL string            `yaml:"base_url" json:"base_url"`
	APIKey  string            `yaml:"api_key" json:"api_key"`
}

// MCPConfig holds MCP server configuration.
type MCPConfig struct {
	Type    string            `yaml:"type" json:"type"`
	Command string            `yaml:"command,omitempty" json:"command,omitempty"`
	URL     string            `yaml:"url,omitempty" json:"url,omitempty"`
	Args    []string          `yaml:"args,omitempty" json:"args,omitempty"`
	Headers map[string]string `yaml:"headers,omitempty" json:"headers,omitempty"`
	Timeout int               `yaml:"timeout,omitempty" json:"timeout,omitempty"`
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

// Load reads a YAML config file and returns a Config.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("thoth: read config: %w", err)
	}

	cfg := defaultConfig()
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("thoth: parse config: %w", err)
	}

	return cfg, nil
}

// LoadFromEnv builds a Config from environment variables.
// Supported env vars: THOTH_PORT, THOTH_MODEL, THOTH_DEFAULT_PROVIDER,
// THOTH_DATABASE_URL, THOTH_JWT_SECRET, THOTH_DEBUG.
func LoadFromEnv() *Config {
	cfg := defaultConfig()

	if v := os.Getenv("THOTH_PORT"); v != "" {
		fmt.Sscanf(v, "%d", &cfg.Port)
	}
	if v := os.Getenv("THOTH_MODEL"); v != "" {
		cfg.DefaultModel = v
	}
	if v := os.Getenv("THOTH_DEFAULT_PROVIDER"); v != "" {
		cfg.DefaultProvider = v
	}
	if v := os.Getenv("THOTH_DATABASE_URL"); v != "" {
		cfg.DatabaseURL = v
	}
	if v := os.Getenv("THOTH_JWT_SECRET"); v != "" {
		cfg.JWTSecret = v
	}
	if v := os.Getenv("THOTH_DEBUG"); v == "true" || v == "1" {
		cfg.Debug = true
	}

	return cfg
}
