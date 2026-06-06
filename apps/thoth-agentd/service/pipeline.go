// Package service implements business logic for the thoth-agentd agent runtime.
// This file contains pipeline stage implementations that wire the agent library
// to thoth-agentd's specific concerns (sessions, LLM gateway, tool execution).
package service

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/aleconstancio/thoth/go-libs/agent"
	"github.com/aleconstancio/thoth/go-libs/gateway"
	"github.com/aleconstancio/thoth/go-libs/llmiface"
	"github.com/aleconstancio/thoth/go-libs/maat"
	"github.com/aleconstancio/thoth/go-libs/persona"
)

// chatIngester converts a ChatRequest + session history into PipelineInput.
type chatIngester struct {
	turns []sessionTurn
	req   ChatRequest
}

type sessionTurn struct {
	Role    string
	Content string
}

func newChatIngester(turns []sessionTurn, req ChatRequest) *chatIngester {
	return &chatIngester{turns: turns, req: req}
}

func (i *chatIngester) Ingest(_ context.Context, _ any) (*agent.PipelineInput, error) {
	return &agent.PipelineInput{
		TurnID:    fmt.Sprintf("chat-%s-%d", i.req.SessionID, len(i.turns)),
		ChannelID: i.req.ChannelID,
		Content:   i.req.Prompt,
		Metadata: map[string]string{
			"session_id": i.req.SessionID,
			"model":      i.req.Model,
			"provider":   i.req.Provider,
		},
	}, nil
}

// simpleAssembler returns a minimal AssembledContext.
// In production, this would wrap maat.Engine.Assemble() with a Blueprint.
type simpleAssembler struct {
	systemPrompt string
}

func (s *simpleAssembler) Assemble(_ context.Context, input *agent.PipelineInput) (*maat.AssembledContext, error) {
	return &maat.AssembledContext{
		Preamble: s.systemPrompt,
		Prompt:   input.Content,
		Blocked:  false,
	}, nil
}

// gatewayGenerator wraps gateway.ExecuteWithTools() as a pipeline Generator stage.
type gatewayGenerator struct {
	gw        *gateway.Gateway
	model     string
	toolExec  gateway.ToolExecutor
	toolDefs  []llmiface.ToolDefinition
	maxRounds int
	logger    *slog.Logger
}

func (g *gatewayGenerator) Generate(
	ctx context.Context,
	input *agent.PipelineInput,
	assembledCtx *maat.AssembledContext,
	p *persona.ResolvedPersona,
	gateResult *agent.GaterResult,
) (*agent.GatewayTurnResult, error) {
	systemPrompt := ""
	if assembledCtx != nil {
		systemPrompt = assembledCtx.Preamble
	}
	if systemPrompt == "" {
		systemPrompt = "You are Thoth, a helpful AI assistant."
	}

	userPrompt := input.Content
	if assembledCtx != nil && assembledCtx.Prompt != "" {
		userPrompt = assembledCtx.Prompt
	}

	completion, err := g.gw.ExecuteWithTools(
		ctx,
		g.model,
		systemPrompt,
		userPrompt,
		g.toolDefs,
		g.toolExec,
		g.maxRounds,
	)
	if err != nil {
		return nil, fmt.Errorf("gateway generate: %w", err)
	}

	return &agent.GatewayTurnResult{
		ReplyText:     completion.Text,
		LLMCompletion: completion,
	}, nil
}

// toolExecutorAdapter adapts AgentService's tool registry to gateway.ToolExecutor.
type toolExecutorAdapter struct {
	agentSvc *AgentService
	tenantID string
}

func (a *toolExecutorAdapter) ExecuteTool(ctx context.Context, call llmiface.ToolCall) (llmiface.ToolResult, error) {
	return a.agentSvc.ExecuteTool(ctx, a.tenantID, call)
}

// staticPersonaSelector returns a fixed persona for the pipeline.
type staticPersonaSelector struct {
	persona *persona.ResolvedPersona
}

func (s *staticPersonaSelector) Select(_ context.Context, _ *agent.PipelineInput) (*persona.ResolvedPersona, error) {
	return s.persona, nil
}

// buildSystemPrompt constructs the system prompt for the agent.
func buildSystemPrompt() string {
	return `You are Thoth, a helpful AI assistant. You have access to tools that can help you answer questions.
Use tools when appropriate to provide accurate, grounded responses.
When you don't know something, be honest about it.
Always cite your sources when providing information from retrieved context.`
}

// compileToolDefinitions converts registered tools to LLM tool definitions.
func compileToolDefinitions(tools map[string]gateway.Tool) []llmiface.ToolDefinition {
	defs := make([]llmiface.ToolDefinition, 0, len(tools))
	for _, tool := range tools {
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
