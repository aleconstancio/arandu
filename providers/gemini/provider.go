package gemini

import "github.com/aleconstancio/thoth/go-libs/llmiface"

func init() {
	llmiface.RegisterProvider("gemini", NewClient)
}
