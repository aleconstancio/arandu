package adapters

import (
	"context"
	"encoding/json"

	"github.com/aleconstancio/arandu/v2/domain"
	"github.com/aleconstancio/arandu/v2/engine/core/agent/tools"
	"github.com/aleconstancio/arandu/v2/engine/core/jsonutil"
)

// BaseToolAdapter adapts tools.BaseTool to gateway.Tool.
type BaseToolAdapter struct {
	Inner tools.BaseTool
}

func (a *BaseToolAdapter) Name() string          { return a.Inner.Info().Name }
func (a *BaseToolAdapter) Description() string    { return a.Inner.Info().Description }
func (a *BaseToolAdapter) Schema() map[string]any { return a.Inner.Info().Parameters }

func (a *BaseToolAdapter) Execute(ctx context.Context, input json.RawMessage) (domain.ToolResult, error) {
	resp, err := a.Inner.Run(ctx, input)
	if err != nil {
		return domain.ToolResult{
			Output:  jsonutil.MarshalOrError(err.Error()),
			IsError: true,
		}, nil
	}
	return domain.ToolResult{
		Output:  jsonutil.MarshalOrError(resp.Content),
		IsError: resp.IsError,
	}, nil
}

