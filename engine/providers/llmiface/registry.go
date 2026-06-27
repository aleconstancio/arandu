package llmiface

import (
	"fmt"
	"sync"
)

type ProviderFactory func(cfg ProviderConfig) (LLMClient, error)

var (
	registryMu sync.RWMutex
	registry   = make(map[string]ProviderFactory)
)

func RegisterProvider(typ string, factory ProviderFactory) {
	registryMu.Lock()
	defer registryMu.Unlock()
	registry[typ] = factory
}

func NewProvider(cfg ProviderConfig) (LLMClient, error) {
	registryMu.RLock()
	factory, ok := registry[cfg.Type]
	registryMu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("unknown provider type: %s", cfg.Type)
	}
	return factory(cfg)
}
