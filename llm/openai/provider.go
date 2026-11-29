package openai

import (
	"github.com/aleconstancio/arandu"
	"github.com/aleconstancio/arandu/llm"
)

// Register registers OpenAI and OpenAI-compatible provider factories on reg.
func Register(reg *llm.Registry) {
	if reg == nil {
		return
	}
	reg.RegisterFactory("openai", func(cfg llm.ProviderConfig) (arandu.StreamModel, error) {
		return NewClient(cfg)
	})
	reg.RegisterFactory("openai-compat", func(cfg llm.ProviderConfig) (arandu.StreamModel, error) {
		return NewClient(cfg)
	})
	reg.RegisterFactory("kronk", func(cfg llm.ProviderConfig) (arandu.StreamModel, error) {
		if cfg.BaseURL == "" {
			cfg.BaseURL = KronkBaseURL
		}
		return NewClient(cfg)
	})
	reg.RegisterFactory("ollama", func(cfg llm.ProviderConfig) (arandu.StreamModel, error) {
		if cfg.BaseURL == "" {
			cfg.BaseURL = OllamaBaseURL
		}
		return NewClient(cfg)
	})
}
