package llmiface

import (
	"fmt"
	"sync"
)

type ProviderConfig struct {
	Name    string      `json:"name" jsonschema:"description=Provider display name"`
	Type    string      `json:"type" jsonschema:"description=Provider type (openai-compat, gemini),enum=openai-compat,enum=gemini"`
	BaseURL string      `json:"base_url" jsonschema:"description=API base URL"`
	APIKey  string      `json:"api_key,omitempty" jsonschema:"description=API key"`
	Models  []ModelInfo `json:"models" jsonschema:"description=Available models"`
}

type ModelInfo struct {
	ID            string  `json:"id" jsonschema:"description=Model identifier"`
	Name          string  `json:"name" jsonschema:"description=Model display name"`
	ContextWindow int     `json:"context_window" jsonschema:"description=Maximum context window in tokens"`
	MaxTokens     int     `json:"max_tokens,omitempty" jsonschema:"description=Maximum output tokens"`
	CostPer1MIn   float64 `json:"cost_per_1m_in,omitempty" jsonschema:"description=Cost per 1M input tokens (USD)"`
	CostPer1MOut  float64 `json:"cost_per_1m_out,omitempty" jsonschema:"description=Cost per 1M output tokens (USD)"`
	CanReason     bool    `json:"can_reason,omitempty" jsonschema:"description=Model supports reasoning/thinking"`
}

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
