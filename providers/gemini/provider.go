package gemini

import "github.com/aleconstancio/talos/providers/llmiface"

func init() {
	llmiface.RegisterProvider("gemini", NewClient)
}
