package gemini

import "github.com/urupedev/arandu/v2/engine/providers/llmiface"

func init() {
	llmiface.RegisterProvider("gemini", NewClient)
}
