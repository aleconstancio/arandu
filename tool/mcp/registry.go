package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/aleconstancio/arandu"
	"github.com/aleconstancio/arandu/tool"
)

var _ tool.Executor = (*Registry)(nil)

// Registry manages multiple named MCP Adapters and routes tool calls to them.
type Registry struct {
	mu            sync.RWMutex
	adapters      map[string]*Adapter
	nameToAdapter map[string]*Adapter
}

// NewRegistry creates an empty MCP Registry.
func NewRegistry() *Registry {
	return &Registry{
		adapters:      make(map[string]*Adapter),
		nameToAdapter: make(map[string]*Adapter),
	}
}

// AddAdapter registers an Adapter and indexes its enabled tools.
func (r *Registry) AddAdapter(name string, adapter *Adapter) {
	if adapter == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.adapters[name] = adapter
	for _, t := range adapter.ListTools() {
		if _, exists := r.nameToAdapter[t.Name]; !exists {
			r.nameToAdapter[t.Name] = adapter
		}
	}
}

// RemoveAdapter disconnects and removes a named Adapter, failing over any shared tool names.
func (r *Registry) RemoveAdapter(name string) {
	r.mu.Lock()
	adapter, ok := r.adapters[name]
	if ok {
		delete(r.adapters, name)
		r.rebuildIndexLocked()
	}
	r.mu.Unlock()
	if ok && adapter != nil {
		_ = adapter.Disconnect()
	}
}

func (r *Registry) rebuildIndexLocked() {
	r.nameToAdapter = make(map[string]*Adapter)
	for _, adapter := range r.adapters {
		for _, t := range adapter.ListTools() {
			if _, exists := r.nameToAdapter[t.Name]; !exists {
				r.nameToAdapter[t.Name] = adapter
			}
		}
	}
}

// Execute implements tool.Executor by routing the call to the owning Adapter.
func (r *Registry) Execute(ctx context.Context, call arandu.ToolCall) (arandu.ToolResult, error) {
	r.mu.RLock()
	adapter, ok := r.nameToAdapter[call.Name]
	r.mu.RUnlock()
	if ok {
		return adapter.Execute(ctx, call)
	}

	errPayload, _ := json.Marshal(map[string]string{"error": "unknown tool: " + call.Name})
	return arandu.ToolResult{
		CallID:  call.ID,
		Name:    call.Name,
		Output:  errPayload,
		IsError: true,
		Trust:   arandu.TrustUntrustedExternal,
	}, nil
}

// ListAllTools returns all enabled tool definitions across registered adapters.
func (r *Registry) ListAllTools() []arandu.ToolDefinition {
	r.mu.RLock()
	defer r.mu.RUnlock()
	seen := make(map[string]bool)
	tools := make([]arandu.ToolDefinition, 0)

	for _, adapter := range r.adapters {
		for _, t := range adapter.ListTools() {
			if seen[t.Name] {
				continue
			}
			seen[t.Name] = true
			tools = append(tools, t)
		}
	}

	return tools
}

// RegisterTo registers all enabled MCP tools into a tool.Registry so tool.Runner can invoke them.
func (r *Registry) RegisterTo(reg *tool.Registry) {
	if reg == nil {
		return
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, adapter := range r.adapters {
		adapter.RegisterTo(reg)
	}
}

// RefreshAll refreshes tool lists on all adapters and rebuilds the tool index.
func (r *Registry) RefreshAll(ctx context.Context) error {
	r.mu.RLock()
	snapshot := make(map[string]*Adapter, len(r.adapters))
	for k, v := range r.adapters {
		snapshot[k] = v
	}
	r.mu.RUnlock()

	for name, adapter := range snapshot {
		if err := adapter.RefreshTools(ctx); err != nil {
			return fmt.Errorf("refresh adapter %q: %w", name, err)
		}
	}
	r.mu.Lock()
	r.rebuildIndexLocked()
	r.mu.Unlock()
	return nil
}

// DisconnectAll disconnects all registered adapters.
func (r *Registry) DisconnectAll() error {
	r.mu.Lock()
	snapshot := make(map[string]*Adapter, len(r.adapters))
	for k, v := range r.adapters {
		snapshot[k] = v
	}
	r.adapters = make(map[string]*Adapter)
	r.nameToAdapter = make(map[string]*Adapter)
	r.mu.Unlock()

	for name, adapter := range snapshot {
		if err := adapter.Disconnect(); err != nil {
			return fmt.Errorf("disconnect adapter %q: %w", name, err)
		}
	}
	return nil
}
