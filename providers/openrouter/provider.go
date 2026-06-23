package openrouter

import "github.com/aleconstancio/talos/providers/llmiface"

func init() {
	llmiface.RegisterProvider("openai-compat", NewClient)
}
