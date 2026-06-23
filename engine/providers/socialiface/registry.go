package socialiface

import (
	"fmt"
	"sync"
)

var (
	providers = make(map[string]Provider)
	mu        sync.RWMutex
)

// Register adds a provider to the global registry.
func Register(p Provider) {
	mu.Lock()
	defer mu.Unlock()
	providers[p.Name()] = p
}

// Get retrieves a provider by name.
func Get(name string) (Provider, bool) {
	mu.RLock()
	defer mu.RUnlock()
	p, ok := providers[name]
	return p, ok
}

// List returns all registered provider names.
func List() []string {
	mu.RLock()
	defer mu.RUnlock()
	names := make([]string, 0, len(providers))
	for name := range providers {
		names = append(names, name)
	}
	return names
}

// MustGet retrieves a provider by name and panics if not found.
func MustGet(name string) Provider {
	p, ok := Get(name)
	if !ok {
		panic(fmt.Sprintf("social provider not found: %s", name))
	}
	return p
}
