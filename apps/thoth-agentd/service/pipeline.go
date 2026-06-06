// Package service implements business logic for the thoth-agentd agent runtime.
// This file contains pipeline stage implementations that wire the agent library
// to thoth-agentd's specific concerns (sessions, LLM gateway, tool execution).
package service

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/aleconstancio/thoth/go-libs/agent"
	"github.com/aleconstancio/thoth/go-libs/gateway"
	"github.com/aleconstancio/thoth/go-libs/llmiface"
	"github.com/aleconstancio/thoth/go-libs/maat"
	"github.com/aleconstancio/thoth/go-libs/memory"
	"github.com/aleconstancio/thoth/go-libs/persona"
	"github.com/aleconstancio/thoth/go-libs/util/sse"
)

// chatIngester converts a ChatRequest + session history into PipelineInput.
type chatIngester struct {
	turns    []sessionTurn
	req      ChatRequest
	tenantID string
}

type sessionTurn struct {
	Role    string
	Content string
}

func newChatIngester(turns []sessionTurn, req ChatRequest, tenantID string) *chatIngester {
	return &chatIngester{turns: turns, req: req, tenantID: tenantID}
}

func (i *chatIngester) Ingest(_ context.Context, _ any) (*agent.PipelineInput, error) {
	return &agent.PipelineInput{
		TurnID:    fmt.Sprintf("chat-%s-%d", i.req.SessionID, len(i.turns)),
		ChannelID: i.req.ChannelID,
		Content:   i.req.Prompt,
		Metadata: map[string]string{
			"tenant_id":  i.tenantID,
			"session_id": i.req.SessionID,
			"model":      i.req.Model,
			"provider":   i.req.Provider,
			"query":      i.req.Prompt,
		},
	}, nil
}

// maatAssembler wraps maat.Engine to assemble budgeted, grounded context.
type maatAssembler struct {
	engine     *maat.Engine
	blueprint  maat.Blueprint
	memStore   memory.MemoryProvider
	logger     *slog.Logger
}

func (a *maatAssembler) Assemble(ctx context.Context, input *agent.PipelineInput) (*maat.AssembledContext, error) {
	params := input.Metadata
	if params == nil {
		params = make(map[string]string)
	}
	params["query"] = input.Content
	params["text"] = input.Content

	opts := maat.AssembleOptions{
		ModelContextWindow: 128000,
		ResponseReserve:    8000,
	}

	assembled, err := a.engine.Assemble(ctx, a.blueprint, params, opts)
	if err != nil {
		return nil, fmt.Errorf("maat assemble: %w", err)
	}
	return assembled, nil
}

// sessionRetriever implements maat.Retriever for session history turns.
type sessionRetriever struct {
	turns []sessionTurn
}

func (r *sessionRetriever) Retrieve(_ context.Context, _ map[string]string, budgetHint int) ([]maat.ContextItem, error) {
	if len(r.turns) == 0 {
		return nil, nil
	}

	items := make([]maat.ContextItem, 0, len(r.turns))
	usedTokens := 0
	for _, t := range r.turns {
		content := fmt.Sprintf("[%s]: %s", t.Role, t.Content)
		tokens := len(content) / 4 // rough estimate
		if budgetHint > 0 && usedTokens+tokens > budgetHint {
			break
		}
		items = append(items, maat.ContextItem{
			ID:         fmt.Sprintf("turn-%s", t.Role),
			Content:    content,
			Relevance:  0.5,
			TokenCount: tokens,
		})
		usedTokens += tokens
	}
	return items, nil
}

// personaResolverAdapter wraps persona.Resolver as an agent.PersonaSelector.
type personaResolverAdapter struct {
	resolver *persona.Resolver
}

func (a *personaResolverAdapter) Select(ctx context.Context, input *agent.PipelineInput) (*persona.ResolvedPersona, error) {
	channelID := ""
	intent := ""
	if input != nil {
		channelID = input.ChannelID
		if input.Metadata != nil {
			intent = input.Metadata["intent"]
		}
	}
	p, err := a.resolver.Resolve(ctx, channelID, intent, "")
	if err != nil {
		return nil, fmt.Errorf("persona resolve: %w", err)
	}
	return &p, nil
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
	if p != nil {
		personaPrompt := p.BuildSystemPrompt()
		if personaPrompt != "" {
			if systemPrompt != "" {
				systemPrompt = systemPrompt + "\n\n" + personaPrompt
			} else {
				systemPrompt = personaPrompt
			}
		}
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

// defaultBlueprint creates a general-purpose Blueprint for thoth-agentd.
func defaultBlueprint(memStore memory.MemoryProvider, turns []sessionTurn) maat.Blueprint {
	layers := []maat.Layer{
		{
			Name:        "history",
			Priority:    60,
			MaxTokens:   4000,
			MinTokens:   0,
			Usage:       "chat_history",
			IsKnowledge: false,
			Retriever:   &sessionRetriever{turns: turns},
		},
	}

	if memStore != nil {
		layers = append(layers, maat.Layer{
			Name:        "memory",
			Priority:    40,
			MaxTokens:   2000,
			MinTokens:   0,
			Usage:       "recalled_memory",
			IsKnowledge: false,
			Retriever: &maat.MemoryRetriever{
				Provider: memStore,
				MaxItems: 10,
			},
		})
	}

	return maat.Blueprint{
		Name: "thoth-default",
		Preamble: maat.Preamble{
			Role:     "assistant",
			Audience: "user",
			Style:    "helpful, concise, evidence-grounded",
			Instructions: []string{
				"Cite sources when providing information from retrieved context.",
				"Use tools when appropriate to provide accurate, grounded responses.",
				"When you don't know something, be honest about it.",
			},
		},
		Layers:    layers,
		RendererName: "simple",
	}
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

// toolDefsFromPack converts pack tool definitions to LLM tool definitions.
func toolDefsFromPack(packTools []packToolDef) []llmiface.ToolDefinition {
	defs := make([]llmiface.ToolDefinition, 0, len(packTools))
	for _, t := range packTools {
		defs = append(defs, llmiface.ToolDefinition{
			Type: "function",
			Function: llmiface.Function{
				Name:        t.Name,
				Description: t.Description,
				Parameters:  t.Parameters,
			},
		})
	}
	return defs
}

// packToolDef is a minimal tool definition from a Domain Pack.
type packToolDef struct {
	Name        string
	Description string
	Parameters  map[string]any
}

// personaFromPack extracts a ResolvedPersona from pack persona data.
func personaFromPack(packPersona *persona.CoreIdentityProfile, overlays []persona.PersonaOverlay) *persona.ResolvedPersona {
	if packPersona == nil {
		return &persona.ResolvedPersona{}
	}
	return &persona.ResolvedPersona{
		Identity: *packPersona,
		Overlays: overlays,
	}
}

// blueprintFromPack converts a pack blueprint to a maat blueprint with retrievers attached.
func blueprintFromPack(bp *maat.Blueprint, memStore memory.MemoryProvider, turns []sessionTurn) *maat.Blueprint {
	if bp == nil {
		bp2 := defaultBlueprint(memStore, turns)
		return &bp2
	}

	// Attach retrievers to layers that don't have one
	for i := range bp.Layers {
		layer := &bp.Layers[i]
		if layer.Retriever != nil {
			continue
		}
		switch {
		case strings.Contains(layer.Usage, "history") || layer.Name == "history":
			layer.Retriever = &sessionRetriever{turns: turns}
		case strings.Contains(layer.Usage, "memory") || layer.Name == "recall":
			if memStore != nil {
				layer.Retriever = &maat.MemoryRetriever{
					Provider: memStore,
					MaxItems: 10,
				}
			}
		}
	}

	return bp
}

// brokerEmitter forwards pipeline stage events to the SSE broker.
type brokerEmitter struct {
	broker   *sse.SSEBroker
	tenantID string
}

func (e *brokerEmitter) Emit(event agent.StageEvent) {
	if e.broker == nil {
		return
	}
	e.broker.Broadcast(e.tenantID, string(event.Type), map[string]any{
		"turn_id":  event.TurnID,
		"stage":    event.Stage,
		"type":     string(event.Type),
		"duration": event.Duration.Milliseconds(),
		"error":    event.Error,
	})
}
