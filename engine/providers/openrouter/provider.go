package openrouter

import "github.com/aleconstancio/talos/engine/providers/llmiface"

func init() {
	llmiface.RegisterProvider("openai-compat", NewClient)
}
