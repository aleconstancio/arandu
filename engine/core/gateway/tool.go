package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	"github.com/aleconstancio/talos/engine/providers/llmiface"
)

// Tool is a callable function that an LLM can invoke.
type Tool interface {
	// Name returns the unique name of the tool.
	Name() string
	// Description returns a human-readable description of what the tool does.
	Description() string
	// Schema returns the JSON Schema for input parameters.
	Schema() map[string]any
	// Execute runs the tool with the given input and returns the result.
	Execute(ctx context.Context, input json.RawMessage) (llmiface.ToolResult, error)
}

// ToolExecutorMiddleware wraps a ToolExecutor with cross-cutting behavior
// such as logging, metrics, or caching.
type ToolExecutorMiddleware func(ToolExecutor) ToolExecutor

// FuncTool is a type-safe tool implementation backed by a Go function.
// JSON Schema is auto-generated from the struct tags on the input type.
type FuncTool[T any] struct {
	name        string
	description string
	handler     func(ctx context.Context, input T) (any, error)
	schema      map[string]any
}

// NewFuncTool creates a FuncTool from a handler function.
// The JSON Schema for input parameters is derived from the struct tags on T.
func NewFuncTool[T any](
	name string,
	description string,
	handler func(ctx context.Context, input T) (any, error),
) *FuncTool[T] {
	return &FuncTool[T]{
		name:        name,
		description: description,
		handler:     handler,
		schema:      generateSchema[T](),
	}
}

// Name returns the tool's unique name.
func (t *FuncTool[T]) Name() string { return t.name }

// Description returns a human-readable description of the tool.
func (t *FuncTool[T]) Description() string { return t.description }

// Schema returns the JSON Schema for input parameters.
func (t *FuncTool[T]) Schema() map[string]any { return t.schema }

// Execute unmarshals the input into T, calls the handler, and marshals the output.
func (t *FuncTool[T]) Execute(ctx context.Context, input json.RawMessage) (llmiface.ToolResult, error) {
	var typedInput T
	if len(input) > 0 {
		if err := json.Unmarshal(input, &typedInput); err != nil {
			return llmiface.ToolResult{
				Output:  marshalOrError(fmt.Sprintf("invalid input: %s", err.Error())),
				IsError: true,
			}, nil
		}
	}

	output, err := t.handler(ctx, typedInput)
	if err != nil {
		return llmiface.ToolResult{
			Output:  marshalOrError(err.Error()),
			IsError: true,
		}, nil
	}

	raw, err := json.Marshal(output)
	if err != nil {
		return llmiface.ToolResult{
			Output:  marshalOrError(fmt.Sprintf("failed to marshal output: %s", err.Error())),
			IsError: true,
		}, nil
	}

	return llmiface.ToolResult{Output: raw}, nil
}

// generateSchema builds a JSON Schema map from the struct tags and field types of T.
func generateSchema[T any]() map[string]any {
	var zero T
	t := reflect.TypeOf(zero)

	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	schema := map[string]any{
		"type":       "object",
		"properties": map[string]any{},
	}

	if t.Kind() != reflect.Struct {
		return schema
	}

	properties := schema["properties"].(map[string]any)
	var required []string

	for i := range t.NumField() {
		field := t.Field(i)
		if !field.IsExported() {
			continue
		}

		jsonTag := field.Tag.Get("json")
		name, opts := parseJSONTag(jsonTag)

		// Skip fields tagged with "-".
		if name == "-" {
			continue
		}
		if name == "" {
			name = lowerFirst(field.Name)
		}

		prop := fieldToSchema(field.Type)
		if desc := field.Tag.Get("description"); desc != "" {
			prop["description"] = desc
		}

		properties[name] = prop

		if !strings.Contains(opts, "omitempty") {
			required = append(required, name)
		}
	}

	if len(required) > 0 {
		schema["required"] = required
	}

	return schema
}

// fieldToSchema converts a reflect.Type to a JSON Schema fragment.
func fieldToSchema(t reflect.Type) map[string]any {
	// Dereference pointers.
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
		schema := fieldToSchema(t)
		return schema
	}

	switch t.Kind() {
	case reflect.String:
		return map[string]any{"type": "string"}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return map[string]any{"type": "integer"}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return map[string]any{"type": "integer"}
	case reflect.Float32, reflect.Float64:
		return map[string]any{"type": "number"}
	case reflect.Bool:
		return map[string]any{"type": "boolean"}
	case reflect.Slice:
		if t.Elem().Kind() == reflect.Uint8 { // []byte
			return map[string]any{"type": "string"}
		}
		return map[string]any{
			"type":  "array",
			"items": fieldToSchema(t.Elem()),
		}
	case reflect.Map:
		return map[string]any{"type": "object"}
	case reflect.Struct:
		return map[string]any{"type": "object"}
	case reflect.Interface:
		return map[string]any{}
	default:
		return map[string]any{}
	}
}

// parseJSONTag splits a json tag into name and options.
func parseJSONTag(tag string) (string, string) {
	if tag == "" {
		return "", ""
	}
	parts := strings.SplitN(tag, ",", 2)
	if len(parts) == 1 {
		return parts[0], ""
	}
	return parts[0], parts[1]
}

// lowerFirst lowercases the first character of a string.
func lowerFirst(s string) string {
	if s == "" {
		return ""
	}
	return strings.ToLower(s[:1]) + s[1:]
}

// marshalOrError marshals v to json.RawMessage, returning an error message on failure.
func marshalOrError(v any) json.RawMessage {
	raw, err := json.Marshal(v)
	if err != nil {
		errJSON, _ := json.Marshal(fmt.Sprintf("marshal error: %s", err.Error()))
		return errJSON
	}
	return raw
}
