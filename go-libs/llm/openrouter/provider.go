package openrouter

import "github.com/aleconstancio/thoth/go-libs/llmiface"

func init() {
	llmiface.RegisterProvider("openai-compat", NewClient)
}
