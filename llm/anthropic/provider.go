package anthropic

import (
	"github.com/aleconstancio/arandu"
	"github.com/aleconstancio/arandu/llm"
)

// Register registers the native Anthropic provider factory on reg.
func Register(reg *llm.Registry) {
	if reg == nil {
		return
	}
	reg.RegisterFactory("anthropic", func(cfg llm.ProviderConfig) (arandu.StreamModel, error) {
		return NewClient(cfg)
	})
}
