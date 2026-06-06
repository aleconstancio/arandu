// Package service implements business logic for the thoth-agentd agent runtime.
package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/aleconstancio/thoth/apps/thoth-agentd/session"
	"github.com/aleconstancio/thoth/go-libs/agent"
	"github.com/aleconstancio/thoth/go-libs/gateway"
	"github.com/aleconstancio/thoth/go-libs/llmiface"
	"github.com/aleconstancio/thoth/go-libs/persona"
)

type AgentService struct {
	sessionStore    session.Store
	providers       map[string]llmiface.LLMClient
	defaultModel    string
	defaultProvider string
	logger          *slog.Logger
	mu              sync.RWMutex
	tools           map[string]map[string]gateway.Tool // tenantID → toolName → tool
	dispatcher      *agent.LearningDispatcher
}

func NewAgentService(
	sessionStore session.Store,
	providers map[string]llmiface.LLMClient,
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
func (s *AgentService) WithLearningDispatcher(d *agent.LearningDispatcher) *AgentService {
	s.dispatcher = d
	return s
}

func (s *AgentService) Chat(ctx context.Context, tenantID string, req ChatRequest) (*ChatResponse, error) {
	if req.Prompt == "" {
		return nil, fmt.Errorf("prompt is required")
	}
	if tenantID == "" {
		return nil, fmt.Errorf("tenant_id is required")
	}

	// 1. Get or create session
	sesh, err := s.getOrCreateSession(ctx, tenantID, req.SessionID)
	if err != nil {
		return nil, fmt.Errorf("session: %w", err)
	}

	// 2. Resolve provider and model
	llm, modelID, err := s.resolveProvider(req)
	if err != nil {
		return nil, err
	}

	// 3. Build tool definitions from registered tools
	tenantTools := s.getTenantTools(tenantID)
	toolDefs := compileToolDefinitions(tenantTools)

	// 4. Build session history for context
	turns := make([]sessionTurn, 0, len(sesh.Turns))
	for _, t := range sesh.Turns {
		turns = append(turns, sessionTurn{Role: t.Role, Content: t.Content})
	}

	// 5. Create gateway and pipeline stages
	gw := gateway.NewGateway(llm)
	toolExec := &toolExecutorAdapter{agentSvc: s, tenantID: tenantID}

	ingester := newChatIngester(turns, req)
	classifier := agent.NewDefaultIntelligenceClassifier()
	assembler := &simpleAssembler{systemPrompt: buildSystemPrompt()}
	ps := &staticPersonaSelector{persona: &persona.ResolvedPersona{}}
	gater := agent.PermissiveGater{}
	generator := &gatewayGenerator{
		gw:        gw,
		model:     modelID,
		toolExec:  toolExec,
		toolDefs:  toolDefs,
		maxRounds: 10,
		logger:    s.logger,
	}
	validator := agent.NoOpValidator{}

	// 6. Build and run pipeline
	p := agent.NewPipeline(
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
	)

	result, err := p.Run(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("pipeline: %w", err)
	}

	// 7. Extract response
	replyText := ""
	var toolResults []ToolCallResult
	if result.Generated != nil {
		replyText = result.Generated.ReplyText
		for _, tc := range result.Generated.LLMCompletion.ToolCalls {
			toolResults = append(toolResults, ToolCallResult{
				Name:   tc.Function.Name,
				Output: json.RawMessage(tc.Function.Arguments),
			})
		}
	}

	// 8. Persist turns
	if err := s.persistTurns(ctx, sesh, tenantID, req.Prompt, replyText); err != nil {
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

// getOrCreateSession retrieves an existing session or creates a new one.
func (s *AgentService) getOrCreateSession(ctx context.Context, tenantID, sessionID string) (*session.Session, error) {
	if sessionID != "" {
		sesh, err := s.sessionStore.Get(ctx, tenantID, sessionID)
		if err == nil {
			return sesh, nil
		}
	}
	return s.sessionStore.Create(ctx, tenantID)
}

// resolveProvider selects the LLM client and model ID for a request.
func (s *AgentService) resolveProvider(req ChatRequest) (llmiface.LLMClient, string, error) {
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

// getTenantTools returns registered tools for a tenant.
func (s *AgentService) getTenantTools(tenantID string) map[string]gateway.Tool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.tools[tenantID]
}

// persistTurns saves user and assistant turns to the session store.
func (s *AgentService) persistTurns(ctx context.Context, sesh *session.Session, tenantID, prompt, reply string) error {
	userTurn := session.Turn{
		ID:        uuid.New().String(),
		Role:      "user",
		Content:   prompt,
		Timestamp: time.Now(),
	}
	if err := s.sessionStore.AddTurn(ctx, tenantID, sesh.ID, userTurn); err != nil {
		return err
	}

	assistantTurn := session.Turn{
		ID:        uuid.New().String(),
		Role:      "assistant",
		Content:   reply,
		Timestamp: time.Now(),
	}
	if err := s.sessionStore.AddTurn(ctx, tenantID, sesh.ID, assistantTurn); err != nil {
		return err
	}

	return s.sessionStore.UpdateStatus(ctx, tenantID, sesh.ID, session.StatusCompleted)
}

func (s *AgentService) GetSession(ctx context.Context, tenantID, sessionID string) (*SessionInfo, error) {
	sesh, err := s.sessionStore.Get(ctx, tenantID, sessionID)
	if err != nil {
		return nil, err
	}
	return &SessionInfo{
		ID:        sesh.ID,
		Status:    string(sesh.Status),
		TurnCount: len(sesh.Turns),
		CreatedAt: sesh.CreatedAt,
		UpdatedAt: sesh.UpdatedAt,
	}, nil
}

func (s *AgentService) ListSessions(ctx context.Context, tenantID string) ([]SessionInfo, error) {
	sessions, err := s.sessionStore.List(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	infos := make([]SessionInfo, 0, len(sessions))
	for _, sesh := range sessions {
		infos = append(infos, SessionInfo{
			ID:        sesh.ID,
			Status:    string(sesh.Status),
			TurnCount: len(sesh.Turns),
			CreatedAt: sesh.CreatedAt,
			UpdatedAt: sesh.UpdatedAt,
		})
	}
	return infos, nil
}

func (s *AgentService) RegisterTool(tenantID string, tool gateway.Tool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.tools[tenantID] == nil {
		s.tools[tenantID] = make(map[string]gateway.Tool)
	}
	s.tools[tenantID][tool.Name()] = tool
}

func (s *AgentService) UnregisterTool(tenantID, name string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if tenantTools, ok := s.tools[tenantID]; ok {
		if _, ok := tenantTools[name]; ok {
			delete(tenantTools, name)
			return true
		}
	}
	return false
}

func (s *AgentService) ListTools(tenantID string) []llmiface.ToolDefinition {
	s.mu.RLock()
	defer s.mu.RUnlock()
	tenantTools := s.tools[tenantID]
	defs := make([]llmiface.ToolDefinition, 0, len(tenantTools))
	for _, tool := range tenantTools {
		defs = append(defs, llmiface.ToolDefinition{
			Type: "function",
			Function: llmiface.Function{
				Name:        tool.Name(),
				Description: tool.Description(),
				Parameters:  tool.Schema(),
			},
		})
	}
	return defs
}

func (s *AgentService) ExecuteTool(ctx context.Context, tenantID string, call llmiface.ToolCall) (llmiface.ToolResult, error) {
	s.mu.RLock()
	tenantTools := s.tools[tenantID]
	tool, ok := tenantTools[call.Function.Name]
	s.mu.RUnlock()
	if !ok {
		return llmiface.ToolResult{
			Output:  json.RawMessage(fmt.Sprintf(`"tool %q not found"`, call.Function.Name)),
			IsError: true,
		}, nil
	}
	return tool.Execute(ctx, json.RawMessage(call.Function.Arguments))
}
