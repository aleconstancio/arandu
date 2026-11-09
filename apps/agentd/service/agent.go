// Package service implements business logic for the agentd agent runtime.
package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/urupedev/arandu/v2/apps/agentd/config"
	"github.com/urupedev/arandu/v2/behavior/session"
	"github.com/urupedev/arandu/v2/domain"
	"github.com/urupedev/arandu/v2/engine/core/agent"
	"github.com/urupedev/arandu/v2/engine/core/agent/adapters"
	"github.com/urupedev/arandu/v2/engine/core/agent/control"
	"github.com/urupedev/arandu/v2/engine/core/gateway"
	"github.com/urupedev/arandu/v2/engine/core/gateway/mcp"
	"github.com/urupedev/arandu/v2/engine/core/jsonutil"
	"github.com/urupedev/arandu/v2/engine/core/prompt"
	"github.com/urupedev/arandu/v2/extensions/packs"
	"github.com/urupedev/arandu/v2/infra/sse"
)

type AgentService struct {
	sessionStore    session.Store
	providers       map[string]domain.LLMClient
	defaultModel    string
	defaultProvider string
	logger          *slog.Logger
	mu              sync.RWMutex
	tools           map[string]map[string]gateway.Tool // organizationID → toolName → tool
	dispatcher      *domain.LearningDispatcher

	// Optional dependencies for full pipeline wiring
	promptEngine    *prompt.Engine
	personaResolver domain.Resolver
	memStore        domain.MemoryProvider
	blueprint       *prompt.Blueprint
	packPersona     *domain.ResolvedPersona
	broker          *sse.SSEBroker
	maxTurns        int
	mcpRegistry     *mcp.MCPRegistry
	control         *control.Service
}

func NewAgentService(
	sessionStore session.Store,
	providers map[string]domain.LLMClient,
	defaultModel string,
	defaultProvider string,
	logger *slog.Logger,
) *AgentService {
	if logger == nil {
		logger = slog.Default()
	}
	return &AgentService{
		sessionStore:    sessionStore,
		providers:       providers,
		defaultModel:    defaultModel,
		defaultProvider: defaultProvider,
		logger:          logger,
		tools:           make(map[string]map[string]gateway.Tool),
	}
}

// WithLearningDispatcher sets the learning dispatcher for post-chat learning.
func (s *AgentService) WithLearningDispatcher(d *domain.LearningDispatcher) *AgentService {
	s.dispatcher = d
	return s
}

// WithPromptEngine sets the prompt context engine for budgeted context assembly.
func (s *AgentService) WithPromptEngine(e *prompt.Engine) *AgentService {
	s.promptEngine = e
	return s
}

// WithPersonaResolver sets the persona resolver for identity/overlay selection.
func (s *AgentService) WithPersonaResolver(r domain.Resolver) *AgentService {
	s.personaResolver = r
	return s
}

// WithMemoryStore sets the memory provider for recall and learning.
func (s *AgentService) WithMemoryStore(m domain.MemoryProvider) *AgentService {
	s.memStore = m
	return s
}

// WithBlueprint sets a custom Blueprint for context assembly.
func (s *AgentService) WithBlueprint(bp *prompt.Blueprint) *AgentService {
	s.blueprint = bp
	return s
}

// WithPackPersona sets a persona loaded from a Domain Pack.
func (s *AgentService) WithPackPersona(p *domain.ResolvedPersona) *AgentService {
	s.packPersona = p
	return s
}

// WithBroker sets the SSE broker for pipeline event streaming.
func (s *AgentService) WithBroker(b *sse.SSEBroker) *AgentService {
	s.broker = b
	return s
}

// WithMaxTurns sets the max turns per session.
func (s *AgentService) WithMaxTurns(n int) *AgentService {
	s.maxTurns = n
	return s
}

// WithMCPRegistry sets the MCP registry for external tool discovery.
func (s *AgentService) WithMCPRegistry(r *mcp.MCPRegistry) *AgentService {
	s.mcpRegistry = r
	return s
}

// WithControl exposes the bounded control tools to the agent. The tools are
// agent-callable only; agentd never mounts them as HTTP endpoints. A nil
// service leaves the registry unchanged.
func (s *AgentService) WithControl(c *control.Service) *AgentService {
	s.mu.Lock()
	defer s.mu.Unlock()
	if c != nil {
		s.control = c
	}
	return s
}

// ListProviders returns the names of configured LLM providers.
func (s *AgentService) ListProviders() []string {
	names := make([]string, 0, len(s.providers))
	for name := range s.providers {
		names = append(names, name)
	}
	return names
}

// LoadPack loads a Domain Pack and configures the pipeline with its
// blueprint, persona, and tool definitions. Call this at startup after
// creating the AgentService.
func (s *AgentService) LoadPack(ctx context.Context, packPath string) error {
	p, err := pack.LoadFromDir(ctx, packPath)
	if err != nil {
		return fmt.Errorf("load pack: %w", err)
	}

	// Set default blueprint
	if bp := p.DefaultBlueprint(); bp != nil {
		s.blueprint = bp
		s.logger.Info("pack blueprint loaded", "name", bp.Name)
	}

	// Set default persona
	if packPersona := p.DefaultPersona(); packPersona != nil {
		s.packPersona = personaFromPack(&packPersona.CoreIdentityProfile, packPersona.Overlays)
		s.logger.Info("pack persona loaded", "id", packPersona.CoreIdentityProfile.ID)
	}

	// Register pack tools (built-in type only — MCP tools need separate wiring)
	for _, t := range p.Tools {
		if t.BuiltIn != nil {
			s.logger.Info("pack tool registered", "name", t.Name, "handler", t.BuiltIn.Handler)
		}
		if t.MCP != nil {
			s.logger.Info("pack MCP tool declared", "name", t.Name, "server", t.MCP.Server)
		}
	}

	return nil
}

// LoadMCP connects to configured MCP servers and registers their tools.
// Call this at startup after creating the AgentService and setting the registry.
func (s *AgentService) LoadMCP(ctx context.Context, servers map[string]config.MCPServerConfig) error {
	if s.mcpRegistry == nil {
		s.logger.Info("MCP registry not set, skipping MCP tool loading")
		return nil
	}

	for name, srv := range servers {
		adapter, err := mcp.NewMCPAdapter(mcp.ServerConfig{
			Name:    srv.Name,
			Type:    srv.Type,
			Command: srv.Command,
			URL:     srv.URL,
			Timeout: time.Duration(srv.Timeout) * time.Second,
			Env:     srv.Env,
		})
		if err != nil {
			s.logger.Error("failed to create MCP adapter", "name", name, "error", err)
			continue
		}

		if err := adapter.Connect(ctx); err != nil {
			s.logger.Error("failed to connect MCP server", "name", name, "error", err)
			continue
		}

		s.mcpRegistry.AddAdapter(name, adapter)
		tools := adapter.ListTools()
		s.logger.Info("MCP server connected", "name", name, "tools", len(tools))
	}

	return nil
}

func (s *AgentService) Chat(ctx context.Context, organizationID string, req ChatRequest) (*ChatResponse, error) {
	if req.Prompt == "" {
		return nil, fmt.Errorf("prompt is required")
	}
	if organizationID == "" {
		return nil, fmt.Errorf("organization_id is required")
	}

	// 1. Get or create session
	sesh, err := s.getOrCreateSession(ctx, organizationID, req.SessionID)
	if err != nil {
		return nil, fmt.Errorf("session: %w", err)
	}

	// 2. Resolve provider and model
	llm, modelID, err := s.resolveProvider(req)
	if err != nil {
		return nil, err
	}

	// 3. Build tool definitions from registered tools
	organizationTools := s.getOrganizationTools(organizationID)
	toolDefs := compileToolDefinitions(organizationTools)
	if s.mcpRegistry != nil {
		toolDefs = append(toolDefs, s.mcpRegistry.ListAllTools()...)
	}

	// 4. Build session history for context
	turns := make([]sessionTurn, 0, len(sesh.Turns))
	for _, t := range sesh.Turns {
		turns = append(turns, sessionTurn{Role: t.Role, Content: t.Content})
	}

	// 5. Create pipeline stages
	gw := gateway.NewGateway(llm)
	toolExec := &toolExecutorAdapter{agentSvc: s, organizationID: organizationID}

	ingester := newChatIngester(turns, req, organizationID)
	classifier := agent.NewDefaultIntelligenceClassifier()

	// Context assembler: use prompt engine if available, else simple fallback
	var assembler agent.ContextAssembler
	if s.promptEngine != nil {
		bp := s.resolveBlueprint(turns)
		// Estimate tool definition tokens (~4 chars per token per def)
		externalTokens := estimateToolDefTokens(toolDefs)
		assembler = &adapters.PromptAssembler{
			Engine:             s.promptEngine,
			Blueprint:          *bp,
			MemStore:           s.memStore,
			Logger:             s.logger,
			ModelContextWindow: 128000,
			ResponseReserve:    8000,
			ExternalTokens:     externalTokens,
		}
	} else {
		assembler = &adapters.SimplePromptAssembler{SystemPrompt: buildSystemPrompt()}
	}

	// Persona selector: use resolver if available, else pack persona, else static
	var ps agent.PersonaSelector
	if s.personaResolver != nil {
		ps = &adapters.PersonaAdapter{Resolver: s.personaResolver}
	} else if s.packPersona != nil {
		ps = &agent.StaticPersonaSelector{Persona: s.packPersona}
	} else {
		ps = &agent.StaticPersonaSelector{Persona: &domain.ResolvedPersona{}}
	}

	gater := agent.PermissiveGater{}
	generator := &adapters.GatewayGenerator{
		Gateway:   gw,
		Model:     modelID,
		ToolExec:  toolExec,
		ToolDefs:  toolDefs,
		MaxRounds: 10,
		Logger:    s.logger,
	}
	validator := agent.NoOpValidator{}

	// 6. Build pipeline options
	pipelineOpts := []agent.PipelineOption{
		agent.WithStage(agent.IngestStage(ingester)),
		agent.WithStage(agent.ClassifyStage(classifier)),
		agent.WithStage(agent.RetrieveStage(assembler)),
		agent.WithStage(agent.PersonaStage(ps)),
		agent.WithStage(agent.GateStage(gater)),
		agent.WithStage(agent.GenerateStage(generator)),
		agent.WithStage(agent.ValidateStage(validator)),
		agent.WithLogger(s.logger),
		agent.WithStageTimeout("generate", 60*time.Second),
		agent.WithStageTimeout("retrieve", 5*time.Second),
	}

	// Wire SSE emitter if broker is available
	if s.broker != nil {
		pipelineOpts = append(pipelineOpts, agent.WithEmitter(&brokerEmitter{
			broker:         s.broker,
			organizationID: organizationID,
		}))
	}

	// 7. Build and run pipeline
	p := agent.NewPipeline(pipelineOpts...)

	result, err := p.Run(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("pipeline: %w", err)
	}

	// 7. Extract response
	replyText := ""
	var toolCalls []domain.ToolCall
	var toolResults []ToolCallResult
	if result.Generated != nil {
		replyText = result.Generated.ReplyText
		toolCalls = result.Generated.Completion.ToolCalls
		for _, tc := range toolCalls {
			toolResults = append(toolResults, ToolCallResult{
				Name:   tc.Function.Name,
				Output: json.RawMessage(tc.Function.Arguments),
			})
		}
	}

	// 8. Persist turns (including tool calls for conversation history)
	if err := s.persistTurns(ctx, sesh, organizationID, req.Prompt, replyText, toolCalls); err != nil {
		s.logger.Error("failed to persist turns", "error", err)
	}

	// 9. Dispatch learning in background
	if s.dispatcher != nil && result.Learning != nil {
		s.dispatcher.Dispatch(ctx, *result.Learning)
	}

	return &ChatResponse{
		SessionID: sesh.ID,
		ReplyText: replyText,
		ToolCalls: toolResults,
	}, nil
}

// resolveBlueprint returns the configured Blueprint, or creates a default one.
func (s *AgentService) resolveBlueprint(turns []sessionTurn) *prompt.Blueprint {
	if s.blueprint != nil {
		return blueprintFromPack(s.blueprint, s.memStore, turns)
	}
	bp := defaultBlueprint(s.memStore, turns)
	return &bp
}

// getOrCreateSession retrieves an existing session or creates a new one.
// Only falls through to Create on "not found" errors; other errors are propagated.
func (s *AgentService) getOrCreateSession(ctx context.Context, organizationID, sessionID string) (*session.Session, error) {
	if sessionID != "" {
		sesh, err := s.sessionStore.Get(ctx, organizationID, sessionID)
		if err == nil {
			return sesh, nil
		}
		// Only create new session if the error is "not found" (session doesn't exist).
		// Propagate all other errors (timeout, DB error, context cancelled).
		if errors.Is(err, session.ErrSessionNotFound) {
			return s.sessionStore.Create(ctx, organizationID)
		}
		return nil, fmt.Errorf("get session: %w", err)
	}
	return s.sessionStore.Create(ctx, organizationID)
}

// resolveProvider selects the LLM client and model ID for a request.
func (s *AgentService) resolveProvider(req ChatRequest) (domain.LLMClient, string, error) {
	providerKey := req.Provider
	if providerKey == "" {
		providerKey = s.defaultProvider
	}
	llm, ok := s.providers[providerKey]
	if !ok {
		return nil, "", fmt.Errorf("unknown provider: %s", providerKey)
	}
	modelID := req.Model
	if modelID == "" {
		modelID = s.defaultModel
	}
	return llm, modelID, nil
}

// getOrganizationTools returns registered tools for a organization, including
// the bounded control tools when a control service is injected. The returned
// map is a copy so callers never observe later registrations.
func (s *AgentService) getOrganizationTools(organizationID string) map[string]gateway.Tool {
	s.mu.RLock()
	controlService := s.control
	organizationTools := s.tools[organizationID]
	merged := make(map[string]gateway.Tool, len(organizationTools))
	for name, tool := range organizationTools {
		merged[name] = tool
	}
	s.mu.RUnlock()

	if controlService != nil {
		for _, tool := range controlService.Tools() {
			merged[tool.Name()] = tool
		}
	}
	return merged
}

// persistTurns saves user and assistant turns to the session store.
// Tool calls from the assistant turn are persisted so they appear in
// subsequent conversation history.
func (s *AgentService) persistTurns(ctx context.Context, sesh *session.Session, organizationID, prompt, reply string, toolCalls []domain.ToolCall) error {
	userTurn := session.Turn{
		ID:        uuid.New().String(),
		Role:      "user",
		Content:   prompt,
		Timestamp: time.Now(),
	}
	if err := s.sessionStore.AddTurn(ctx, organizationID, sesh.ID, userTurn, s.maxTurns); err != nil {
		return err
	}

	assistantTurn := session.Turn{
		ID:        uuid.New().String(),
		Role:      "assistant",
		Content:   reply,
		Timestamp: time.Now(),
	}
	// Note: Tool calls are not persisted here because session.Turn uses domain.ToolCall
	// while the agent pipeline uses domain.ToolCall. This is a known limitation that will
	// be addressed when the session package is updated to use domain types.
	if err := s.sessionStore.AddTurn(ctx, organizationID, sesh.ID, assistantTurn, s.maxTurns); err != nil {
		return err
	}

	return nil
}

func (s *AgentService) GetSession(ctx context.Context, organizationID, sessionID string) (*SessionInfo, error) {
	sesh, err := s.sessionStore.Get(ctx, organizationID, sessionID)
	if err != nil {
		return nil, err
	}
	return &SessionInfo{
		ID:        sesh.ID,
		TurnCount: len(sesh.Turns),
		CreatedAt: sesh.CreatedAt,
		UpdatedAt: sesh.UpdatedAt,
	}, nil
}

func (s *AgentService) ListSessions(ctx context.Context, organizationID string) ([]SessionInfo, error) {
	sessions, err := s.sessionStore.List(ctx, organizationID)
	if err != nil {
		return nil, err
	}
	infos := make([]SessionInfo, 0, len(sessions))
	for _, sesh := range sessions {
		infos = append(infos, SessionInfo{
			ID:        sesh.ID,
			TurnCount: len(sesh.Turns),
			CreatedAt: sesh.CreatedAt,
			UpdatedAt: sesh.UpdatedAt,
		})
	}
	return infos, nil
}

func (s *AgentService) RegisterTool(organizationID string, tool gateway.Tool) {
	if tool == nil || tool.Name() == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.tools[organizationID] == nil {
		s.tools[organizationID] = make(map[string]gateway.Tool)
	}
	s.tools[organizationID][tool.Name()] = tool
}

func (s *AgentService) UnregisterTool(organizationID, name string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if organizationTools, ok := s.tools[organizationID]; ok {
		if _, ok := organizationTools[name]; ok {
			delete(organizationTools, name)
			return true
		}
	}
	return false
}

func (s *AgentService) ListTools(organizationID string) []domain.ToolDefinition {
	return gateway.ToolDefinitions(s.getOrganizationTools(organizationID))
}

func (s *AgentService) ExecuteTool(ctx context.Context, organizationID string, call domain.ToolCall) (domain.ToolResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	// Control tools read the tenant from the execution context, never from
	// model-supplied arguments.
	ctx = control.WithTenant(ctx, organizationID)

	// Check MCP registry first
	if s.mcpRegistry != nil {
		for _, tool := range s.mcpRegistry.ListAllTools() {
			if tool.Function.Name == call.Function.Name {
				return s.mcpRegistry.ExecuteTool(ctx, call)
			}
		}
	}

	tool, ok := s.getOrganizationTools(organizationID)[call.Function.Name]
	if !ok {
		return domain.ToolResult{
			Output:  jsonutil.MarshalOrError(fmt.Sprintf("tool %q not found", call.Function.Name)),
			IsError: true,
		}, gateway.ErrToolNotFound
	}
	result, err := tool.Execute(ctx, json.RawMessage(call.Function.Arguments))
	if err != nil {
		return domain.ToolResult{
			Output:  jsonutil.MarshalOrError(fmt.Sprintf("tool execution error: %s", err.Error())),
			IsError: true,
		}, fmt.Errorf("%w: %s", gateway.ErrToolExecutionFailed, err.Error())
	}
	return domain.ToolResult{Output: result.Output}, nil
}
