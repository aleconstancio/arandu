package mcp

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/aleconstancio/talos/domain"
	"github.com/aleconstancio/talos/engine/core/gateway"
	"github.com/aleconstancio/talos/engine/providers/llmiface"
)

var _ gateway.ToolExecutor = (*MCPRegistry)(nil)

type MCPRegistry struct {
	adapters      map[string]*MCPAdapter
	nameToAdapter map[string]*MCPAdapter
}

func NewMCPRegistry() *MCPRegistry {
	return &MCPRegistry{
		adapters:      make(map[string]*MCPAdapter),
		nameToAdapter: make(map[string]*MCPAdapter),
	}
}

func (r *MCPRegistry) AddAdapter(name string, adapter *MCPAdapter) {
	r.adapters[name] = adapter
	for _, tool := range adapter.ListTools() {
		if _, exists := r.nameToAdapter[tool.Function.Name]; !exists {
			r.nameToAdapter[tool.Function.Name] = adapter
		}
	}
}

func (r *MCPRegistry) RemoveAdapter(name string) {
	if adapter, ok := r.adapters[name]; ok {
		for _, tool := range adapter.ListTools() {
			delete(r.nameToAdapter, tool.Function.Name)
		}
		adapter.Disconnect()
		delete(r.adapters, name)
	}
}

func (r *MCPRegistry) ExecuteTool(ctx context.Context, call domain.ToolCall) (domain.ToolResult, error) {
	if adapter, ok := r.nameToAdapter[call.Function.Name]; ok {
		return adapter.ExecuteTool(ctx, call)
	}

	return domain.ToolResult{
		Content: json.RawMessage(fmt.Sprintf(`{"error":"unknown tool: %s"}`, call.Function.Name)),
		IsError: true,
	}, nil
}

func (r *MCPRegistry) ListAllTools() []llmiface.ToolDefinition {
	seen := make(map[string]bool)
	tools := make([]llmiface.ToolDefinition, 0)

	for _, adapter := range r.adapters {
		for _, tool := range adapter.ListTools() {
			if seen[tool.Function.Name] {
				continue
			}
			seen[tool.Function.Name] = true
			tools = append(tools, tool)
		}
	}

	return tools
}

func (r *MCPRegistry) RefreshAll(ctx context.Context) error {
	for name, adapter := range r.adapters {
		if err := adapter.RefreshTools(ctx); err != nil {
			return fmt.Errorf("refresh adapter %q: %w", name, err)
		}
	}
	// Rebuild the nameToAdapter index after refresh.
	r.nameToAdapter = make(map[string]*MCPAdapter)
	for _, adapter := range r.adapters {
		for _, tool := range adapter.ListTools() {
			r.nameToAdapter[tool.Function.Name] = adapter
		}
	}
	return nil
}

func (r *MCPRegistry) DisconnectAll() error {
	for name, adapter := range r.adapters {
		if err := adapter.Disconnect(); err != nil {
			return fmt.Errorf("disconnect adapter %q: %w", name, err)
		}
	}
	return nil
}
