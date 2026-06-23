package tool

import (
	"context"
	"encoding/json"

	"github.com/aleconstancio/talos/engine/core/agent/tools"
)

// BaseToolAdapter wraps the existing BaseTool interface.
type BaseToolAdapter struct {
	inner tools.BaseTool
}

// NewBaseToolAdapter creates a new BaseToolAdapter wrapping the given BaseTool.
func NewBaseToolAdapter(t tools.BaseTool) *BaseToolAdapter {
	return &BaseToolAdapter{inner: t}
}

// Execute runs the inner tool and maps its response to the canonical Result.
func (a *BaseToolAdapter) Execute(ctx context.Context, params json.RawMessage) (Result, error) {
	resp, err := a.inner.Run(ctx, params)
	if err != nil {
		return Result{Error: err.Error()}, err
	}
	return Result{Content: resp.Content}, nil
}

// Name returns the tool's name from its Info.
func (a *BaseToolAdapter) Name() string {
	return a.inner.Info().Name
}

// Description returns the tool's description from its Info.
func (a *BaseToolAdapter) Description() string {
	return a.inner.Info().Description
}
