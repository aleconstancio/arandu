package tool

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/aleconstancio/arandu"
	"github.com/aleconstancio/arandu/internal/jsonx"
)

// DefaultMaxInlineBytes is the threshold above which tool output is spilled to Tier 0 EvidenceRef.
const DefaultMaxInlineBytes = 16 * 1024

// Spec configures a strongly typed tool.
type Spec struct {
	Name           string
	Description    string
	Privilege      arandu.Privilege
	TaintsSession  bool
	MaxInlineBytes int
}

type funcTool[In any, Out any] struct {
	spec   Spec
	schema json.RawMessage
	fn     func(ctx context.Context, in In) (Out, error)
}

// New creates an arandu.Tool with JSON Schema derived automatically from In.
func New[In any, Out any](spec Spec, fn func(ctx context.Context, in In) (Out, error)) arandu.Tool {
	if spec.Privilege == 0 {
		spec.Privilege = arandu.PrivilegeReadOnly
	}
	if spec.MaxInlineBytes <= 0 {
		spec.MaxInlineBytes = DefaultMaxInlineBytes
	}

	var zero In
	rawSchema := reflectSchema(zero)

	return &funcTool[In, Out]{
		spec:   spec,
		schema: rawSchema,
		fn:     fn,
	}
}

func (t *funcTool[In, Out]) Definition() arandu.ToolDefinition {
	return arandu.ToolDefinition{
		Name:        t.spec.Name,
		Description: t.spec.Description,
		Parameters:  t.schema,
		Privilege:   t.spec.Privilege,
	}
}

func (t *funcTool[In, Out]) Execute(ctx context.Context, call arandu.ToolCall) (arandu.ToolResult, error) {
	var input In
	if len(call.Arguments) > 0 {
		if err := json.Unmarshal(call.Arguments, &input); err != nil {
			return arandu.ToolResult{
				CallID:  call.ID,
				Name:    t.spec.Name,
				Output:  jsonx.MarshalOrError(map[string]string{"error": fmt.Sprintf("invalid arguments: %v", err)}),
				IsError: true,
			}, nil
		}
	}

	out, err := t.fn(ctx, input)
	if err != nil {
		return arandu.ToolResult{
			CallID:  call.ID,
			Name:    t.spec.Name,
			Output:  jsonx.MarshalOrError(map[string]string{"error": err.Error()}),
			IsError: true,
		}, nil
	}

	trust := arandu.TrustUserAssertion
	if t.spec.TaintsSession {
		trust = arandu.TrustUntrustedExternal
	}

	return arandu.ToolResult{
		CallID: call.ID,
		Name:   t.spec.Name,
		Output: jsonx.MarshalOrError(out),
		Trust:  trust,
	}, nil
}
