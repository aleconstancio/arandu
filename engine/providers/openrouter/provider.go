package openrouter

import "github.com/urupedev/arandu/v2/engine/providers/llmiface"

func init() {
	llmiface.RegisterProvider("openai-compat", NewClient)
}
