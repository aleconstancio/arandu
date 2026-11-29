package gemini

import (
	"github.com/aleconstancio/arandu"
	"github.com/aleconstancio/arandu/llm"
)

// Register registers the Gemini provider factory on reg.
func Register(reg *llm.Registry) {
	reg.RegisterFactory("gemini", func(cfg llm.ProviderConfig) (arandu.StreamModel, error) {
		return NewClient(cfg)
	})
}
