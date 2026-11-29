// Package jsonx provides internal JSON marshaling helpers.
package jsonx

import (
	"encoding/json"
	"fmt"
)

// MarshalOrError marshals v to JSON or returns a JSON string describing the error.
func MarshalOrError(v any) json.RawMessage {
	raw, err := json.Marshal(v)
	if err != nil {
		return json.RawMessage(fmt.Sprintf(`"marshal error: %s"`, err.Error()))
	}
	return raw
}
