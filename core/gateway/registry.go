package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"

	"github.com/aleconstancio/thoth/providers/llmiface"
)

// DefaultToolRegistry manages registered tools and executes tool calls.
type DefaultToolRegistry struct {
	tools  map[string]Tool
	mu     sync.RWMutex
	logger *slog.Logger
}

// NewToolRegistry creates a new tool registry.
func NewToolRegistry(logger *slog.Logger) *DefaultToolRegistry {
	return &DefaultToolRegistry{
		tools:  make(map[string]Tool),
		logger: logger,
	}
}

// Register adds a tool to the registry, keyed by its name.
func (r *DefaultToolRegistry) Register(tool Tool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tools[tool.Name()] = tool
	r.logger.Debug("registered tool", "name", tool.Name())
}

// Get returns a tool by name.
func (r *DefaultToolRegistry) Get(name string) (Tool, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	t, ok := r.tools[name]
	return t, ok
}

// List returns all registered tools.
func (r *DefaultToolRegistry) List() []Tool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	tools := make([]Tool, 0, len(r.tools))
	for _, t := range r.tools {
		tools = append(tools, t)
	}
	return tools
}

// ListTools returns all registered tools as ToolDefinitions for the ToolProvider interface.
func (r *DefaultToolRegistry) ListTools() []llmiface.ToolDefinition {
	r.mu.RLock()
	defer r.mu.RUnlock()
	defs := make([]llmiface.ToolDefinition, 0, len(r.tools))
	for _, t := range r.tools {
		defs = append(defs, llmiface.ToolDefinition{
			Type: "function",
			Function: llmiface.Function{
				Name:        t.Name(),
				Description: t.Description(),
				Parameters:  t.Schema(),
			},
		})
	}
	return defs
}

// Execute looks up the tool by the call's function name and runs it.
// Unknown tools return an error result (IsError: true).
func (r *DefaultToolRegistry) Execute(ctx context.Context, call llmiface.ToolCall) (llmiface.ToolResult, error) {
	tool, ok := r.Get(call.Function.Name)
	if !ok {
		r.logger.Warn("unknown tool", "name", call.Function.Name)
		return llmiface.ToolResult{
			Output:  json.RawMessage(fmt.Sprintf(`{"error":"unknown tool: %s"}`, call.Function.Name)),
			IsError: true,
		}, nil
	}

	r.logger.Debug("executing tool", "name", call.Function.Name)
	return tool.Execute(ctx, json.RawMessage(call.Function.Arguments))
}
