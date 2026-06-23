package gemini

import "github.com/aleconstancio/talos/engine/providers/llmiface"

func init() {
	llmiface.RegisterProvider("gemini", NewClient)
}
