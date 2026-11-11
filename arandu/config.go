package arandu

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/urupedev/arandu/v2/behavior/compact"
	"github.com/urupedev/arandu/v2/behavior/session"
	"github.com/urupedev/arandu/v2/behavior/share"
	"github.com/urupedev/arandu/v2/domain"
	"github.com/urupedev/arandu/v2/engine/core/agent/acp"
	"github.com/urupedev/arandu/v2/engine/core/agent/lsp"
	"github.com/urupedev/arandu/v2/engine/core/agent/mode"
	"github.com/urupedev/arandu/v2/engine/core/agent/orchestrate"
	"github.com/urupedev/arandu/v2/engine/core/agent/policy"
	"github.com/urupedev/arandu/v2/engine/core/agent/projinit"
	"github.com/urupedev/arandu/v2/engine/core/agent/question"
	"github.com/urupedev/arandu/v2/engine/core/agent/reference"
	"github.com/urupedev/arandu/v2/engine/core/agent/skill"
	"github.com/urupedev/arandu/v2/engine/core/agent/snapshot"
	"github.com/urupedev/arandu/v2/engine/core/agent/tools"
	"github.com/urupedev/arandu/v2/engine/core/billing"
	"github.com/urupedev/arandu/v2/engine/core/gateway"
	"github.com/urupedev/arandu/v2/engine/core/gateway/mcp"
	"github.com/urupedev/arandu/v2/engine/core/prompt"
	"github.com/urupedev/arandu/v2/engine/memory/vector"
	"github.com/urupedev/arandu/v2/infra/auth/permission"
	agentctx "github.com/urupedev/arandu/v2/infra/context"
	"github.com/urupedev/arandu/v2/infra/hooks"
	"gopkg.in/yaml.v3"
)

// ApprovalGate controls whether an action is approved.
type ApprovalGate interface {
	Approve(ctx context.Context, action string) (approved bool, reason string)
}

// DefaultOrganizationID is the default organization ID for single-tenant deployments.
const DefaultOrganizationID = "default"

// Config holds server configuration. Fields set via With* options are unexported
// (sessionStore, memoryProvider, etc.). Fields set directly are exported
// (Port, DefaultModel, etc.).
type Config struct {
	Port              int                       `yaml:"port" json:"port"`
	DefaultModel      string                    `yaml:"default_model" json:"default_model"`
	DefaultProvider   string                    `yaml:"default_provider" json:"default_provider"`
	Providers         map[string]ProviderConfig `yaml:"providers" json:"providers"`
	MCP               map[string]MCPConfig      `yaml:"mcp" json:"mcp"`
	PackPath          string                    `yaml:"pack_path" json:"pack_path"`
	DatabaseURL       string                    `yaml:"database_url" json:"-"`
	JWTSecret         string                    `yaml:"jwt_secret" json:"-"`
	CORSOrigins       []string                  `yaml:"cors_origins" json:"cors_origins"`
	RateLimitRPM      int                       `yaml:"rate_limit_rpm" json:"rate_limit_rpm"`
	SessionMaxAge     time.Duration             `yaml:"session_max_age" json:"session_max_age"`
	SessionMaxTurns   int                       `yaml:"session_max_turns" json:"session_max_turns"`
	Debug             bool                      `yaml:"debug" json:"debug"`
	SystemPrompt      string                    `yaml:"system_prompt" json:"system_prompt"`
	ComplianceProfile string                    `yaml:"compliance_profile" json:"compliance_profile"`
	LearningEnabled   bool                      `yaml:"learning_enabled" json:"learning_enabled"`

	Orchestrator   orchestrate.Orchestrator  `yaml:"-" json:"-"`
	CostTracker    billing.Tracker           `yaml:"-" json:"-"`
	ApprovalGate   ApprovalGate              `yaml:"-" json:"-"`
	BudgetLimit    *billing.BudgetLimit      `yaml:"-" json:"-"`
	PermMode       permission.PermissionMode `yaml:"-" json:"-"`
	PermApprover   permission.Approver       `yaml:"-" json:"-"`
	BuiltinTools   []tools.BaseTool          `yaml:"-" json:"-"`
	Compactor      *compact.Compactor        `yaml:"-" json:"-"`
	PolicyService  policy.Service            `yaml:"-" json:"-"`
	ModeService    mode.Service              `yaml:"-" json:"-"`
	SkillService   skill.Service             `yaml:"-" json:"-"`
	RefService     reference.Service         `yaml:"-" json:"-"`
	ShareService   share.Service             `yaml:"-" json:"-"`
	SnapService    snapshot.Service          `yaml:"-" json:"-"`
	QuestionSvc    question.Service          `yaml:"-" json:"-"`
	ACPSvc         acp.Service               `yaml:"-" json:"-"`
	SearchProvider tools.SearchProvider      `yaml:"-" json:"-"`
	LSPService     lsp.Service               `yaml:"-" json:"-"`
	HookService    hooks.Service             `yaml:"-" json:"-"`
	CtxService     agentctx.Service          `yaml:"-" json:"-"`
	InitService    *projinit.FileService     `yaml:"-" json:"-"`
	DisabledTools  []string                  `yaml:"-" json:"-"`
	DisabledSkills []string                  `yaml:"-" json:"-"`
	DomainRoutes   []DomainRouter            `yaml:"-" json:"-"`

	sessionStore    session.Store           `yaml:"-" json:"-"`
	memoryProvider  domain.MemoryProvider   `yaml:"-" json:"-"`
	vectorStore     vector.VectorProvider   `yaml:"-" json:"-"`
	mcpRegistry     *mcp.MCPRegistry        `yaml:"-" json:"-"`
	promptEngine    *prompt.Engine          `yaml:"-" json:"-"`
	personaResolver domain.Resolver         `yaml:"-" json:"-"`
	gatewayOptions  []gateway.GatewayOption `yaml:"-" json:"-"`
}

// DomainRouter is the interface that products implement to register their routes.
// This decouples the framework from specific product implementations.
type DomainRouter interface {
	RegisterRoutes(mux *http.ServeMux, db *sql.DB)
}

// ProviderConfig holds LLM provider configuration.
// It is an alias for domain.ProviderConfig for backward compatibility.
type ProviderConfig = domain.ProviderConfig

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
		Port:            8060,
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
		return nil, fmt.Errorf("arandu: read config: %w", err)
	}

	cfg := defaultConfig()
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("arandu: parse config: %w", err)
	}

	return cfg, nil
}

// LoadFromEnv builds a Config from environment variables.
// Supported env vars: ARANDU_PORT, ARANDU_MODEL, ARANDU_DEFAULT_PROVIDER,
// ARANDU_DATABASE_URL, ARANDU_JWT_SECRET, ARANDU_DEBUG.
func LoadFromEnv() *Config {
	cfg := defaultConfig()

	if v := os.Getenv("ARANDU_PORT"); v != "" {
		fmt.Sscanf(v, "%d", &cfg.Port)
	}
	if v := os.Getenv("ARANDU_MODEL"); v != "" {
		cfg.DefaultModel = v
	}
	if v := os.Getenv("ARANDU_DEFAULT_PROVIDER"); v != "" {
		cfg.DefaultProvider = v
	}
	if v := os.Getenv("ARANDU_DATABASE_URL"); v != "" {
		cfg.DatabaseURL = v
	}
	if v := os.Getenv("ARANDU_JWT_SECRET"); v != "" {
		cfg.JWTSecret = v
	}
	if v := os.Getenv("ARANDU_DEBUG"); v == "true" || v == "1" {
		cfg.Debug = true
	}

	return cfg
}
