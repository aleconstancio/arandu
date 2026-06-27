// Package service implements business logic for the talos-agentd agent runtime.
// This file contains pipeline stage implementations that wire the agent library
// to talos-agentd's specific concerns (sessions, LLM gateway, tool execution).
package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/aleconstancio/talos/domain"
	"github.com/aleconstancio/talos/engine/core/agent"
	"github.com/aleconstancio/talos/engine/core/gateway"
	"github.com/aleconstancio/talos/engine/core/prompt"
	personaimpl "github.com/aleconstancio/talos/behavior/persona"
	"github.com/aleconstancio/minos/sse"
)

// chatIngester converts a ChatRequest + session history into PipelineInput.
type chatIngester struct {
	turns    []sessionTurn
	req      ChatRequest
	organizationID string
}

type sessionTurn struct {
	Role    string
	Content string
}

func newChatIngester(turns []sessionTurn, req ChatRequest, organizationID string) *chatIngester {
	return &chatIngester{turns: turns, req: req, organizationID: organizationID}
}

func (i *chatIngester) Ingest(_ context.Context, _ any) (*agent.PipelineInput, error) {
	return &agent.PipelineInput{
		TurnID:    fmt.Sprintf("chat-%s-%d", i.req.SessionID, len(i.turns)),
		ChannelID: i.req.ChannelID,
		Content:   i.req.Prompt,
		Metadata: map[string]string{
			"organization_id":  i.organizationID,
			"session_id": i.req.SessionID,
			"model":      i.req.Model,
			"provider":   i.req.Provider,
			"query":      i.req.Prompt,
		},
	}, nil
}

// sessionRetriever implements prompt.Retriever for session history turns.
// Returns turns in reverse chronological order (most recent first) so that
// budget pressure cuts older turns, not recent ones.
type sessionRetriever struct {
	turns []sessionTurn
}

func (r *sessionRetriever) Retrieve(_ context.Context, _ map[string]string, budgetHint int) ([]prompt.ContextItem, error) {
	if len(r.turns) == 0 {
		return nil, nil
	}

	// Iterate in reverse — most recent turns first
	items := make([]prompt.ContextItem, 0, len(r.turns))
	usedTokens := 0
	for i := len(r.turns) - 1; i >= 0; i-- {
		t := r.turns[i]
		content := fmt.Sprintf("[%s]: %s", t.Role, t.Content)
		// Leave TokenCount at 0 so the engine re-measures with its own
		// tokenizer, avoiding formula mismatches between retriever and engine.
		if budgetHint > 0 && usedTokens+len(content)/4 > budgetHint {
			break
		}
		items = append(items, prompt.ContextItem{
			ID:        fmt.Sprintf("turn-%d-%s", i, t.Role),
			Content:   content,
			Relevance: 0.5,
		})
		usedTokens += len(content) / 4
	}
	return items, nil
}

// toolExecutorAdapter adapts AgentService's tool registry to gateway.ToolExecutor.
type toolExecutorAdapter struct {
	agentSvc       *AgentService
	organizationID string
}

func (a *toolExecutorAdapter) ExecuteTool(ctx context.Context, call domain.ToolCall) (domain.ToolResult, error) {
	return a.agentSvc.ExecuteTool(ctx, a.organizationID, call)
}

// defaultBlueprint creates a general-purpose Blueprint for talos-agentd.
func defaultBlueprint(memStore domain.MemoryProvider, turns []sessionTurn) prompt.Blueprint {
	layers := []prompt.Layer{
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
		layers = append(layers, prompt.Layer{
			Name:        "memory",
			Priority:    40,
			MaxTokens:   2000,
			MinTokens:   0,
			Usage:       "recalled_memory",
			IsKnowledge: false,
			Retriever: &prompt.MemoryRetriever{
				Provider: memStore,
				MaxItems: 10,
			},
		})
	}

	return prompt.Blueprint{
		Name: "talos-default",
		Preamble: prompt.Preamble{
			Role:     "assistant",
			Audience: "user",
			Style:    "helpful, concise, evidence-grounded",
			Instructions: []string{
				"Cite sources using the format [layer:id] when providing information from retrieved context.",
				"Use tools when appropriate to provide accurate, grounded responses.",
				"When you don't know something, be honest about it.",
			},
		},
		Layers: layers,
		Grounding: &prompt.GroundingRule{
			AnchorFormat:    "\\[([^\\]]+)\\]",
			RequiredAnchors: []string{},
			MinAnchors:      0,
			Strict:          false,
		},
		Gates: []prompt.Gate{
			func() prompt.Gate {
				g, err := prompt.NewRegexGate("injection-guard", prompt.GateBlock, nil)
				if err != nil {
					return nil
				}
				return g
			}(),
		},
	}
}

// buildSystemPrompt constructs the system prompt for the agent.
func buildSystemPrompt() string {
	return `You are Talos, a helpful AI assistant. You have access to tools that can help you answer questions.
Use tools when appropriate to provide accurate, grounded responses.
When you don't know something, be honest about it.
Always cite your sources when providing information from retrieved context.`
}

// compileToolDefinitions converts registered tools to LLM tool definitions.
func compileToolDefinitions(tools map[string]gateway.Tool) []domain.ToolDefinition {
	return gateway.ToolDefinitions(tools)
}

// toolDefsFromPack converts pack tool definitions to LLM tool definitions.
func toolDefsFromPack(packTools []packToolDef) []domain.ToolDefinition {
	defs := make([]domain.ToolDefinition, 0, len(packTools))
	for _, t := range packTools {
		defs = append(defs, domain.ToolDefinition{
			Type: "function",
			Function: domain.Function{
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
// It builds the system prompt from the identity and overlays.
func personaFromPack(packPersona *personaimpl.CoreIdentityProfile, overlays []personaimpl.PersonaOverlay) *domain.ResolvedPersona {
	if packPersona == nil {
		return &domain.ResolvedPersona{}
	}
	// Build system prompt from identity and overlays
	resolved := personaimpl.ResolvedPersona{
		Identity: *packPersona,
		Overlays: overlays,
	}
	systemPrompt := resolved.BuildSystemPrompt()
	return &domain.ResolvedPersona{
		ID:           packPersona.ID,
		Name:         packPersona.Name,
		SystemPrompt: systemPrompt,
	}
}

// blueprintFromPack converts a pack blueprint to a prompt blueprint with retrievers attached.
func blueprintFromPack(bp *prompt.Blueprint, memStore domain.MemoryProvider, turns []sessionTurn) *prompt.Blueprint {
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
				layer.Retriever = &prompt.MemoryRetriever{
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
	organizationID string
}

func (e *brokerEmitter) Emit(event agent.StageEvent) {
	if e.broker == nil {
		return
	}
	e.broker.Broadcast(e.organizationID, string(event.Type), map[string]any{
		"turn_id":  event.TurnID,
		"stage":    event.Stage,
		"type":     string(event.Type),
		"duration": event.Duration.Milliseconds(),
		"error":    event.Error,
	})
}

// estimateToolDefTokens rough-estimates the token count of tool definitions.
// Uses ~4 chars per token as a conservative heuristic.
func estimateToolDefTokens(defs []domain.ToolDefinition) int {
	total := 0
	for _, d := range defs {
		total += len(d.Function.Name)/4 + len(d.Function.Description)/4 + 20 // base overhead
		if schema, ok := d.Function.Parameters.(map[string]any); ok {
			if props, ok := schema["properties"].(map[string]any); ok {
				for k, v := range props {
					total += len(k)/4 + 10
					if m, ok := v.(map[string]any); ok {
						if desc, ok := m["description"].(string); ok {
							total += len(desc) / 4
						}
					}
				}
			}
		}
	}
	return total
}
