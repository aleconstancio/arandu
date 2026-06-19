package openrouter

import "github.com/aleconstancio/thoth/providers/llmiface"

func init() {
	llmiface.RegisterProvider("openai-compat", NewClient)
}
