package openrouter

import "github.com/aleconstancio/arandu/v2/engine/providers/llmiface"

func init() {
	llmiface.RegisterProvider("openai-compat", NewClient)
}
