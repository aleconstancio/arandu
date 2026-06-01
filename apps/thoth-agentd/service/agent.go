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
	"github.com/aleconstancio/thoth/go-libs/gateway"
	"github.com/aleconstancio/thoth/go-libs/llmiface"
	authmw "github.com/aleconstancio/thoth/go-libs/util/middleware/auth"
)

type AgentService struct {
	sessionStore    session.Store
	providers       map[string]llmiface.LLMClient
	defaultModel    string
	defaultProvider string
	logger          *slog.Logger
	mu              sync.RWMutex
	tools           map[string]gateway.Tool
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
		tools:           make(map[string]gateway.Tool),
	}
}

func (s *AgentService) Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	if req.Prompt == "" {
		return nil, fmt.Errorf("prompt is required")
	}

	var sesh *session.Session
	var err error

	tenantID := authmw.GetTenantID(ctx)
	if tenantID == "" {
		return nil, fmt.Errorf("tenant_id not found in context")
	}

	if req.SessionID != "" {
		sesh, err = s.sessionStore.Get(ctx, tenantID, req.SessionID)
		if err != nil {
			sesh, err = s.sessionStore.Create(ctx, tenantID)
			if err != nil {
				return nil, fmt.Errorf("create session: %w", err)
			}
		}
	} else {
		sesh, err = s.sessionStore.Create(ctx, tenantID)
		if err != nil {
			return nil, fmt.Errorf("create session: %w", err)
		}
	}

	providerKey := req.Provider
	if providerKey == "" {
		providerKey = s.defaultProvider
	}

	llm, ok := s.providers[providerKey]
	if !ok {
		return nil, fmt.Errorf("unknown provider: %s", providerKey)
	}

	modelID := req.Model
	if modelID == "" {
		modelID = s.defaultModel
	}

	systemPrompt := s.buildSystemPrompt()

	messages := []llmiface.Message{
		{Role: "system", Content: systemPrompt},
	}

	for _, turn := range sesh.Turns {
		messages = append(messages, llmiface.Message{
			Role:    turn.Role,
			Content: turn.Content,
		})
	}

	messages = append(messages, llmiface.Message{
		Role:    "user",
		Content: req.Prompt,
	})

	toolDefs := s.getToolDefinitions()

	requestOpts := llmiface.RequestOptions{
		Model: modelID,
		Tools: toolDefs,
	}

	maxRounds := 10
	var completion llmiface.Completion
	var toolResults []ToolCallResult

	for round := 0; round < maxRounds; round++ {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("context cancelled before LLM call: %w", err)
		}

		completion, err = llm.Complete(ctx, messages, nil, requestOpts)
		if err != nil {
			return nil, fmt.Errorf("LLM call failed (round %d): %w", round, err)
		}

		if len(completion.ToolCalls) == 0 {
			break
		}

		messages = append(messages, llmiface.Message{
			Role:      "assistant",
			Content:   completion.Text,
			ToolCalls: completion.ToolCalls,
		})

		for _, tc := range completion.ToolCalls {
			if err := ctx.Err(); err != nil {
				return nil, fmt.Errorf("context cancelled before tool execution: %w", err)
			}

			toolCtx, toolCancel := context.WithTimeout(ctx, 30*time.Second)
			result, execErr := s.ExecuteTool(toolCtx, tc)
			toolCancel()

			if execErr != nil {
				result = llmiface.ToolResult{
					Output:  json.RawMessage(fmt.Sprintf(`"tool execution error: %s"`, execErr.Error())),
					IsError: true,
				}
			}

			messages = append(messages, llmiface.Message{
				Role:       "tool",
				Content:    result.Output,
				ToolCallID: tc.ID,
			})

			toolResults = append(toolResults, ToolCallResult{
				Name:   tc.Function.Name,
				Output: result.Output,
				Error:  result.IsError,
			})
		}
	}

	if len(completion.ToolCalls) > 0 {
		completion, err = llm.Complete(ctx, messages, nil, requestOpts)
		if err != nil {
			return nil, fmt.Errorf("LLM call failed after max rounds: %w", err)
		}
	}

	userTurn := session.Turn{
		ID:        uuid.New().String(),
		Role:      "user",
		Content:   req.Prompt,
		Timestamp: time.Now(),
	}
	if err := s.sessionStore.AddTurn(ctx, sesh.TenantID, sesh.ID, userTurn); err != nil {
		s.logger.Error("failed to persist user turn", "error", err)
	}

	if err != nil {
		if e := s.sessionStore.UpdateStatus(ctx, sesh.TenantID, sesh.ID, session.StatusError); e != nil {
			s.logger.Error("failed to update session status to error", "error", e)
		}
		return nil, fmt.Errorf("execute with tools: %w", err)
	}

	assistantTurn := session.Turn{
		ID:        uuid.New().String(),
		Role:      "assistant",
		Content:   completion.Text,
		ToolCalls: completion.ToolCalls,
		Timestamp: time.Now(),
	}
	if err := s.sessionStore.AddTurn(ctx, sesh.TenantID, sesh.ID, assistantTurn); err != nil {
		s.logger.Error("failed to persist assistant turn", "error", err)
	}
	if err := s.sessionStore.UpdateStatus(ctx, sesh.TenantID, sesh.ID, session.StatusCompleted); err != nil {
		s.logger.Error("failed to update session status", "error", err)
	}

	return &ChatResponse{
		SessionID: sesh.ID,
		ReplyText: completion.Text,
		ToolCalls: toolResults,
	}, nil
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

func (s *AgentService) RegisterTool(tool gateway.Tool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tools[tool.Name()] = tool
}

func (s *AgentService) UnregisterTool(name string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.tools[name]; ok {
		delete(s.tools, name)
		return true
	}
	return false
}

func (s *AgentService) ListTools() []llmiface.ToolDefinition {
	s.mu.RLock()
	defer s.mu.RUnlock()
	defs := make([]llmiface.ToolDefinition, 0, len(s.tools))
	for _, tool := range s.tools {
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

func (s *AgentService) ExecuteTool(ctx context.Context, call llmiface.ToolCall) (llmiface.ToolResult, error) {
	s.mu.RLock()
	tool, ok := s.tools[call.Function.Name]
	s.mu.RUnlock()
	if !ok {
		return llmiface.ToolResult{
			Output:  json.RawMessage(fmt.Sprintf(`"tool %q not found"`, call.Function.Name)),
			IsError: true,
		}, nil
	}
	return tool.Execute(ctx, json.RawMessage(call.Function.Arguments))
}

func (s *AgentService) buildSystemPrompt() string {
	return `You are Thoth, a helpful AI assistant. You have access to tools that can help you answer questions. 
Use tools when appropriate to provide accurate, grounded responses. 
When you don't know something, be honest about it. 
Always cite your sources when providing information from retrieved context.`
}

func (s *AgentService) getToolDefinitions() []llmiface.ToolDefinition {
	s.mu.RLock()
	defer s.mu.RUnlock()
	defs := make([]llmiface.ToolDefinition, 0, len(s.tools))
	for _, tool := range s.tools {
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

var _ gateway.ToolExecutor = (*AgentService)(nil)
