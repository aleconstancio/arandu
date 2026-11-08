package sessionimport

import (
	"fmt"
	"slices"
	"sync"
)

// Registry holds provider session sources keyed by provider instance ID. A
// registry is independent; registering a source performs no I/O and starts no
// provider process.
type Registry struct {
	mu      sync.RWMutex
	sources map[Provider]Source
}

// NewRegistry creates an empty source registry.
func NewRegistry() *Registry {
	return &Registry{sources: make(map[Provider]Source)}
}

// Register installs one provider source. Empty IDs and duplicate providers are
// rejected.
func (r *Registry) Register(provider Provider, source Source) error {
	if provider == "" {
		return fmt.Errorf("%w: empty provider id", ErrInvalidRequest)
	}
	if source == nil {
		return fmt.Errorf("%w: nil source for %q", ErrInvalidRequest, provider)
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.sources[provider]; exists {
		return fmt.Errorf("%w: %q", ErrDuplicateProvider, provider)
	}
	r.sources[provider] = source
	return nil
}

// Source returns the source registered for provider.
func (r *Registry) Source(provider Provider) (Source, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	source, ok := r.sources[provider]
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrUnknownProvider, provider)
	}
	return source, nil
}

// Providers returns registered provider IDs in deterministic order.
func (r *Registry) Providers() []Provider {
	r.mu.RLock()
	defer r.mu.RUnlock()

	providers := make([]Provider, 0, len(r.sources))
	for provider := range r.sources {
		providers = append(providers, provider)
	}
	slices.Sort(providers)
	return providers
}
