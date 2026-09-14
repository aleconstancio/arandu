package agent

import (
	"context"
	"fmt"
	"sync"
)

// AgentRegistry manages multiple named agents with routing.
type AgentRegistry struct {
	mu       sync.RWMutex
	agents   map[string]*Agent
	router   AgentRouter
	fallback *Agent
}

// AgentRouter determines which agent handles a given input.
type AgentRouter interface {
	Route(ctx context.Context, input *PipelineInput) (string, error)
}

// RegistryOption configures an AgentRegistry.
type RegistryOption func(*AgentRegistry)

// WithRegistryRouter sets the routing strategy for the registry.
func WithRegistryRouter(r AgentRouter) RegistryOption {
	return func(reg *AgentRegistry) {
		reg.router = r
	}
}

// WithFallback sets the default agent when routing fails or no match is found.
func WithFallback(a *Agent) RegistryOption {
	return func(reg *AgentRegistry) {
		reg.fallback = a
	}
}

// NewRegistry creates a new AgentRegistry.
func NewRegistry(opts ...RegistryOption) *AgentRegistry {
	reg := &AgentRegistry{
		agents: make(map[string]*Agent),
	}
	for _, opt := range opts {
		opt(reg)
	}
	return reg
}

// Register adds a named agent to the registry.
func (r *AgentRegistry) Register(name string, agent *Agent) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.agents[name] = agent
}

// Get retrieves a named agent from the registry.
func (r *AgentRegistry) Get(name string) (*Agent, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	a, ok := r.agents[name]
	return a, ok
}

// List returns all registered agent names.
func (r *AgentRegistry) List() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	names := make([]string, 0, len(r.agents))
	for name := range r.agents {
		names = append(names, name)
	}
	return names
}

// Run routes the input to the appropriate agent and executes it.
// If routing fails or no agent is found, uses the fallback agent.
func (r *AgentRegistry) Run(ctx context.Context, input *PipelineInput) (*TurnResult, error) {
	var agentName string

	if r.router != nil {
		name, err := r.router.Route(ctx, input)
		if err != nil {
			// Router failed, try fallback
			if r.fallback != nil {
				return r.fallback.Run(ctx, input)
			}
			return nil, fmt.Errorf("agent registry: routing failed: %w", err)
		}
		agentName = name
	}

	if agentName == "" {
		// No router or empty name, use fallback
		if r.fallback != nil {
			return r.fallback.Run(ctx, input)
		}
		return nil, fmt.Errorf("agent registry: no agent specified and no fallback configured")
	}

	a, ok := r.Get(agentName)
	if !ok {
		if r.fallback != nil {
			return r.fallback.Run(ctx, input)
		}
		return nil, fmt.Errorf("agent registry: agent %q not found", agentName)
	}

	return a.Run(ctx, input)
}

// RunByName executes a specific named agent directly.
func (r *AgentRegistry) RunByName(ctx context.Context, name string, input *PipelineInput) (*TurnResult, error) {
	a, ok := r.Get(name)
	if !ok {
		return nil, fmt.Errorf("agent registry: agent %q not found", name)
	}
	return a.Run(ctx, input)
}

// Len returns the number of registered agents.
func (r *AgentRegistry) Len() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.agents)
}
