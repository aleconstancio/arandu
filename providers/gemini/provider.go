package gemini

import "github.com/aleconstancio/thoth/providers/llmiface"

func init() {
	llmiface.RegisterProvider("gemini", NewClient)
}
