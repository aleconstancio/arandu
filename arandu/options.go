package arandu

import (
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
)

// Option configures a Arandu server.
type Option func(*Config)

// WithPort sets the HTTP listen port.
func WithPort(port int) Option {
	return func(c *Config) { c.Port = port }
}

// WithModel sets the default LLM model.
func WithModel(model string) Option {
	return func(c *Config) { c.DefaultModel = model }
}

// WithSystemPrompt sets the system prompt for the agent.
func WithSystemPrompt(prompt string) Option {
	return func(c *Config) { c.SystemPrompt = prompt }
}

// addProvider registers a provider and sets it as default.
func addProvider(c *Config, name string, cfg ProviderConfig) {
	if c.Providers == nil {
		c.Providers = make(map[string]ProviderConfig)
	}
	c.Providers[name] = cfg
	c.DefaultProvider = name
}

// WithProvider adds an LLM provider configuration.
func WithProvider(name string, cfg ProviderConfig) Option {
	return func(c *Config) { addProvider(c, name, cfg) }
}

// WithOpenRouter configures an OpenRouter provider and sets it as default.
func WithOpenRouter(apiKey string) Option {
	return func(c *Config) {
		addProvider(c, "openrouter", ProviderConfig{
			Type:    "openai-compat",
			BaseURL: "https://openrouter.ai/api/v1",
			APIKey:  apiKey,
		})
	}
}

// WithGemini configures a Google Gemini provider and sets it as default.
func WithGemini(apiKey string) Option {
	return func(c *Config) {
		addProvider(c, "gemini", ProviderConfig{
			Type:    "gemini",
			BaseURL: "https://generativelanguage.googleapis.com/v1beta",
			APIKey:  apiKey,
		})
	}
}

// WithPack sets the Domain Pack path to load at startup.
//
// Deprecated: accepted but ignored by the SDK pipeline; use apps/agentd to load
// packs. Removed in v3.
func WithPack(path string) Option {
	return func(c *Config) { c.PackPath = path }
}

// WithDatabase sets the PostgreSQL connection URL.
func WithDatabase(url string) Option {
	return func(c *Config) { c.DatabaseURL = url }
}

// Deprecated: use WithAuth instead.
// WithJWTSecret sets the JWT signing secret.
func WithJWTSecret(secret string) Option {
	return func(c *Config) { c.JWTSecret = secret }
}

// WithSessionMaxAge sets the session expiration duration.
func WithSessionMaxAge(d time.Duration) Option {
	return func(c *Config) { c.SessionMaxAge = d }
}

// WithSessionMaxTurns sets the max turns per session before FIFO eviction.
func WithSessionMaxTurns(n int) Option {
	return func(c *Config) { c.SessionMaxTurns = n }
}

// WithMCP adds an MCP server configuration.
//
// Deprecated: accepted but ignored by the SDK pipeline; use apps/agentd to
// configure MCP servers. Removed in v3.
func WithMCP(name string, cfg MCPConfig) Option {
	return func(c *Config) {
		if c.MCP == nil {
			c.MCP = make(map[string]MCPConfig)
		}
		c.MCP[name] = cfg
	}
}

// WithObscura adds Obscura as an MCP server for headless browser automation.
// Requires the `obscura` binary to be installed and available on PATH.
func WithObscura(cfg mcp.ObscuraConfig) Option {
	return func(c *Config) {
		if c.MCP == nil {
			c.MCP = make(map[string]MCPConfig)
		}
		serverCfg := mcp.ObscuraServerConfig(cfg)
		c.MCP["obscura"] = MCPConfig{
			Type:    serverCfg.Type,
			Command: serverCfg.Command,
			Timeout: int(serverCfg.Timeout.Seconds()),
		}
	}
}

// WithAuth enables JWT authentication middleware.
func WithAuth(secret string) Option {
	return func(c *Config) { c.JWTSecret = secret }
}

// WithSessionStore sets a custom session store backend.
func WithSessionStore(store session.Store) Option {
	return func(c *Config) { c.sessionStore = store }
}

// WithMemoryStore sets a custom memory provider backend.
func WithMemoryStore(store domain.MemoryProvider) Option {
	return func(c *Config) { c.memoryProvider = store }
}

// WithCompliance enables PII anonymization with the given profile.
// Supported profile: "lgpd". Empty string disables compliance.
// Product-specific profiles belong to the product pack (see ADR 0002); they are
// rejected here rather than silently ignored.
func WithCompliance(profile string) Option {
	return func(c *Config) { c.ComplianceProfile = profile }
}

// WithLearning enables the background learning system.
func WithLearning() Option {
	return func(c *Config) { c.LearningEnabled = true }
}

// WithOrchestrator sets a multi-agent orchestrator.
func WithOrchestrator(orch orchestrate.Orchestrator) Option {
	return func(c *Config) { c.Orchestrator = orch }
}

// WithCostTracker sets the cost tracking system.
func WithCostTracker(tracker billing.Tracker) Option {
	return func(c *Config) { c.CostTracker = tracker }
}

// WithBudgetLimit sets a spending limit for the default organization.
func WithBudgetLimit(maxCost float64, period time.Duration) Option {
	return func(c *Config) {
		c.BudgetLimit = &billing.BudgetLimit{
			Key:        DefaultOrganizationID,
			MaxCostUSD: maxCost,
			Period:     period,
		}
	}
}

// WithBudgetLimitForOrganization sets a spending limit for a specific organization.
func WithBudgetLimitForOrganization(orgID string, maxCost float64, period time.Duration) Option {
	return func(c *Config) {
		c.BudgetLimit = &billing.BudgetLimit{
			Key:        orgID,
			MaxCostUSD: maxCost,
			Period:     period,
		}
	}
}

// WithVectorStore sets a vector store for semantic memory recall.
//
// Deprecated: accepted but ignored by the SDK pipeline; use engine/memory/vector
// directly. Removed in v3.
func WithVectorStore(store vector.VectorProvider) Option {
	return func(c *Config) { c.vectorStore = store }
}

// WithPermissionMode sets the permission mode for tool execution.
func WithPermissionMode(mode permission.PermissionMode) Option {
	return func(c *Config) { c.PermMode = mode }
}

// WithPermissionApprover sets a custom approver callback for permission requests.
func WithPermissionApprover(approver permission.Approver) Option {
	return func(c *Config) { c.PermApprover = approver }
}

// WithBuiltinTools enables built-in agent tools (bash, file read/write/edit, glob, grep).
func WithBuiltinTools(toolList ...tools.BaseTool) Option {
	return func(c *Config) {
		if len(toolList) == 0 {
			toolList = tools.BuiltinTools()
		}
		c.BuiltinTools = toolList
	}
}

// WithAutoCompact enables automatic session compaction when approaching context limits.
func WithAutoCompact(compactor *compact.Compactor) Option {
	return func(c *Config) { c.Compactor = compactor }
}

// WithApprovalGate enables human-in-the-loop approval.
func WithApprovalGate(gate ApprovalGate) Option {
	return func(c *Config) { c.ApprovalGate = gate }
}

// WithDebug enables debug logging.
func WithDebug() Option {
	return func(c *Config) { c.Debug = true }
}

// WithPolicy sets the policy service for agent action control.
func WithPolicy(svc policy.Service) Option {
	return func(c *Config) { c.PolicyService = svc }
}

// WithMode sets the mode service for plan/build mode switching.
func WithMode(svc mode.Service) Option {
	return func(c *Config) { c.ModeService = svc }
}

// WithSkills sets the skill discovery service.
func WithSkills(svc skill.Service) Option {
	return func(c *Config) { c.SkillService = svc }
}

// WithReferences sets the reference management service.
func WithReferences(svc reference.Service) Option {
	return func(c *Config) { c.RefService = svc }
}

// WithShare sets the conversation sharing service.
func WithShare(svc share.Service) Option {
	return func(c *Config) { c.ShareService = svc }
}

// WithSnapshot sets the file snapshot/undo service.
func WithSnapshot(svc snapshot.Service) Option {
	return func(c *Config) { c.SnapService = svc }
}

// WithQuestions sets the interactive question service.
func WithQuestions(svc question.Service) Option {
	return func(c *Config) { c.QuestionSvc = svc }
}

// WithACP enables the Agent Communication Protocol endpoint.
func WithACP(svc acp.Service) Option {
	return func(c *Config) { c.ACPSvc = svc }
}

// WithSearchProvider sets the web search provider.
func WithSearchProvider(provider tools.SearchProvider) Option {
	return func(c *Config) { c.SearchProvider = provider }
}

// WithLSP sets the LSP service for code diagnostics.
func WithLSP(svc lsp.Service) Option {
	return func(c *Config) { c.LSPService = svc }
}

// WithHooks sets the lifecycle hooks service.
func WithHooks(svc hooks.Service) Option {
	return func(c *Config) { c.HookService = svc }
}

// WithContext sets the global/project context service.
func WithContext(svc agentctx.Service) Option {
	return func(c *Config) { c.CtxService = svc }
}

// WithInit sets the project initialization service.
func WithInit(svc *projinit.FileService) Option {
	return func(c *Config) { c.InitService = svc }
}

// WithDisabledTools disables specific tools.
func WithDisabledTools(tools ...string) Option {
	return func(c *Config) { c.DisabledTools = tools }
}

// WithDisabledSkills disables specific skills.
func WithDisabledSkills(skills ...string) Option {
	return func(c *Config) { c.DisabledSkills = skills }
}

// WithDomainRoutes adds domain-specific route registrars.
// Products implement DomainRouter to register their routes with the framework.
func WithDomainRoutes(routers ...DomainRouter) Option {
	return func(c *Config) { c.DomainRoutes = append(c.DomainRoutes, routers...) }
}

// WithMCPRegistry sets a pre-built MCP registry for external tool discovery.
func WithMCPRegistry(registry *mcp.MCPRegistry) Option {
	return func(c *Config) { c.mcpRegistry = registry }
}

// WithPromptEngine sets the prompt context engine for budgeted context assembly.
func WithPromptEngine(engine *prompt.Engine) Option {
	return func(c *Config) { c.promptEngine = engine }
}

// WithPersonaResolver sets the persona resolver for identity/overlay selection.
func WithPersonaResolver(resolver domain.Resolver) Option {
	return func(c *Config) { c.personaResolver = resolver }
}

// WithGatewayOptions passes options to the internal gateway construction.
func WithGatewayOptions(opts ...gateway.GatewayOption) Option {
	return func(c *Config) { c.gatewayOptions = append(c.gatewayOptions, opts...) }
}

// unsupportedOptions returns the options wire() accepts but does not act on.
// They are logged once at wire time so a host cannot mistake a silently inert
// option for a wired one.
func (c *Config) unsupportedOptions() []string {
	var opts []string
	if len(c.MCP) > 0 {
		opts = append(opts, "WithMCP")
	}
	if c.PackPath != "" {
		opts = append(opts, "WithPack")
	}
	if c.vectorStore != nil {
		opts = append(opts, "WithVectorStore")
	}
	return opts
}

// unsupportedOptionUse names the supported path for each inert option. Every
// entry returned by unsupportedOptions must have one.
var unsupportedOptionUse = map[string]string{
	"WithMCP":         "apps/agentd",
	"WithPack":        "apps/agentd",
	"WithVectorStore": "engine/memory/vector used directly",
}
