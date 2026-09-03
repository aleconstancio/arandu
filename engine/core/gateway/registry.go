package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"

	"github.com/aleconstancio/arandu/v2/domain"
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

// Unregister removes a tool from the registry by name.
// Returns true if the tool was found and removed, false otherwise.
func (r *DefaultToolRegistry) Unregister(name string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.tools[name]; !ok {
		return false
	}
	delete(r.tools, name)
	r.logger.Debug("unregistered tool", "name", name)
	return true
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
func (r *DefaultToolRegistry) ListTools() []domain.ToolDefinition {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return ToolDefinitions(r.tools)
}

// ToolDefinitions converts a map of tools to LLM tool definitions.
func ToolDefinitions(tools map[string]Tool) []domain.ToolDefinition {
	defs := make([]domain.ToolDefinition, 0, len(tools))
	for _, t := range tools {
		defs = append(defs, domain.ToolDefinition{
			Type: "function",
			Function: domain.Function{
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
func (r *DefaultToolRegistry) Execute(ctx context.Context, call domain.ToolCall) (domain.ToolResult, error) {
	tool, ok := r.Get(call.Function.Name)
	if !ok {
		r.logger.Warn("unknown tool", "name", call.Function.Name)
		return domain.ToolResult{
			Output:  json.RawMessage(fmt.Sprintf(`{"error":"unknown tool: %s"}`, call.Function.Name)),
			IsError: true,
		}, nil
	}

	r.logger.Debug("executing tool", "name", call.Function.Name)
	return tool.Execute(ctx, json.RawMessage(call.Function.Arguments))
}

// ExecuteTool implements the gateway.ToolExecutor interface.
func (r *DefaultToolRegistry) ExecuteTool(ctx context.Context, call domain.ToolCall) (domain.ToolResult, error) {
	return r.Execute(ctx, call)
}
