// Package jsonutil provides JSON utility functions for the Arandu framework.
package jsonutil

import (
	"encoding/json"
	"fmt"
)

// MarshalOrError marshals a value to JSON, returning a fallback error message on failure.
func MarshalOrError(v any) json.RawMessage {
	raw, err := json.Marshal(v)
	if err != nil {
		return json.RawMessage(fmt.Sprintf(`"marshal error: %s"`, err.Error()))
	}
	return raw
}
