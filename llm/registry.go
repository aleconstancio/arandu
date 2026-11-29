package llm

import (
	"fmt"
	"sync"

	"github.com/aleconstancio/arandu"
)

// Registry stores provider factories and instantiated models.
type Registry struct {
	mu        sync.RWMutex
	factories map[string]Factory
	models    map[string]RoutedModel
}

// NewRegistry creates an empty Registry.
func NewRegistry() *Registry {
	return &Registry{
		factories: make(map[string]Factory),
		models:    make(map[string]RoutedModel),
	}
}

// RegisterFactory registers a provider constructor (e.g. "gemini", "openai-compat").
func (r *Registry) RegisterFactory(providerType string, fn Factory) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.factories[providerType] = fn
}

// Create builds and registers a StreamModel using a registered provider factory.
func (r *Registry) Create(cfg ProviderConfig) (arandu.StreamModel, error) {
	r.mu.RLock()
	fn, ok := r.factories[cfg.Type]
	r.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("llm: unknown provider type %q: %w", cfg.Type, arandu.ErrNotFound)
	}
	m, err := fn(cfg)
	if err != nil {
		return nil, err
	}
	for _, spec := range cfg.Models {
		if spec.Provider == "" {
			spec.Provider = cfg.Name
		}
		r.RegisterModel(spec, m)
	}
	return m, nil
}

// RegisterModel registers an instantiated model under spec.ID.
func (r *Registry) RegisterModel(spec ModelSpec, m arandu.StreamModel) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.models[spec.ID] = RoutedModel{Spec: spec, Model: m}
}

// Get retrieves a registered model by ID.
func (r *Registry) Get(modelID string) (RoutedModel, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	rm, ok := r.models[modelID]
	return rm, ok
}

// List returns all registered model specs.
func (r *Registry) List() []ModelSpec {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]ModelSpec, 0, len(r.models))
	for _, rm := range r.models {
		out = append(out, rm.Spec)
	}
	return out
}
