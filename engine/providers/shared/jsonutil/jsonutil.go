// Package jsonutil provides JSON utility functions for the Talos framework.
package jsonutil

import "encoding/json"

// MarshalOrError marshals a value to JSON, returning a fallback error message on failure.
func MarshalOrError(v any) json.RawMessage {
	raw, err := json.Marshal(v)
	if err != nil {
		return json.RawMessage(`"marshal error"`)
	}
	return raw
}
