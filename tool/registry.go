package tool

import (
	"fmt"
	"sort"
	"sync"

	"github.com/aleconstancio/arandu"
)

// Registry stores named arandu.Tool implementations.
type Registry struct {
	mu    sync.RWMutex
	tools map[string]arandu.Tool
}

// NewRegistry creates an empty Registry.
func NewRegistry() *Registry {
	return &Registry{tools: make(map[string]arandu.Tool)}
}

// Register adds or replaces a tool by its Definition().Name.
func (r *Registry) Register(t arandu.Tool) {
	if t == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tools[t.Definition().Name] = t
}

// Get retrieves a tool by name.
func (r *Registry) Get(name string) (arandu.Tool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	t, ok := r.tools[name]
	if !ok {
		return nil, fmt.Errorf("tool: %q not registered: %w", name, arandu.ErrNotFound)
	}
	return t, nil
}

// Definitions returns sorted tool definitions for model requests.
func (r *Registry) Definitions() []arandu.ToolDefinition {
	r.mu.RLock()
	defer r.mu.RUnlock()
	names := make([]string, 0, len(r.tools))
	for name := range r.tools {
		names = append(names, name)
	}
	sort.Strings(names)
	defs := make([]arandu.ToolDefinition, 0, len(names))
	for _, name := range names {
		defs = append(defs, r.tools[name].Definition())
	}
	return defs
}
