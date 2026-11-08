package provider

import (
	"fmt"
	"slices"
	"sync"
)

// Registry holds configured provider instances keyed by InstanceID. Registries
// are independent; creating or populating one never shares state with another.
//
// Register is the install step. It reads only the adapter's descriptor and
// capability declaration: it never starts authentication, opens a connection or
// performs a health check.
type Registry struct {
	mu       sync.RWMutex
	adapters map[InstanceID]Adapter
}

// NewRegistry creates an empty registry.
func NewRegistry() *Registry {
	return &Registry{adapters: make(map[InstanceID]Adapter)}
}

// Register installs one provider instance. A duplicate instance ID is rejected,
// even when the replacement has a different driver kind.
func (r *Registry) Register(adapter Adapter) error {
	if adapter == nil {
		return fmt.Errorf("%w: nil adapter", ErrInvalidInstance)
	}

	desc := adapter.Descriptor()
	if err := desc.validate(); err != nil {
		return err
	}
	if err := adapter.Capabilities().Validate(); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.adapters[desc.ID]; exists {
		return fmt.Errorf("%w: %q", ErrDuplicateInstance, desc.ID)
	}
	r.adapters[desc.ID] = adapter
	return nil
}

// Get returns the adapter for an instance ID without touching its auth state.
func (r *Registry) Get(id InstanceID) (Adapter, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	adapter, ok := r.adapters[id]
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrUnknownInstance, id)
	}
	return adapter, nil
}

// Resolve returns an adapter only when every requested feature is declared
// supported by that instance. It performs no auth work and no network I/O.
func (r *Registry) Resolve(id InstanceID, features ...Feature) (Adapter, error) {
	for _, feature := range features {
		if !feature.Valid() {
			return nil, fmt.Errorf("%w: %q", ErrInvalidFeature, feature)
		}
	}

	adapter, err := r.Get(id)
	if err != nil {
		return nil, err
	}

	caps := adapter.Capabilities()
	for _, feature := range features {
		if !caps.Supports(feature) {
			return nil, &UnsupportedError{Instance: id, Feature: feature}
		}
	}
	return adapter, nil
}

// List returns every adapter ordered by instance ID.
func (r *Registry) List() []Adapter {
	r.mu.RLock()
	defer r.mu.RUnlock()

	ids := make([]string, 0, len(r.adapters))
	for id := range r.adapters {
		ids = append(ids, string(id))
	}
	slices.Sort(ids)

	adapters := make([]Adapter, 0, len(ids))
	for _, id := range ids {
		adapters = append(adapters, r.adapters[InstanceID(id)])
	}
	return adapters
}
