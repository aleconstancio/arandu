package gemini

import "github.com/aleconstancio/talos/v2/engine/providers/llmiface"

func init() {
	llmiface.RegisterProvider("gemini", NewClient)
}
