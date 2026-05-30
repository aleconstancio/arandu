package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/aleconstancio/thoth/go-libs/llmiface"
)

// DefaultToolRegistry manages registered tools and executes tool calls.
type DefaultToolRegistry struct {
	tools  map[string]Tool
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
	r.tools[tool.Name()] = tool
	r.logger.Debug("registered tool", "name", tool.Name())
}

// Get returns a tool by name.
func (r *DefaultToolRegistry) Get(name string) (Tool, bool) {
	t, ok := r.tools[name]
	return t, ok
}

// List returns all registered tools.
func (r *DefaultToolRegistry) List() []Tool {
	tools := make([]Tool, 0, len(r.tools))
	for _, t := range r.tools {
		tools = append(tools, t)
	}
	return tools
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
