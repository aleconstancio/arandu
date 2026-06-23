package agent

import "context"

type Stage interface {
	Name() string
	Run(ctx context.Context, state *PipelineState) error
}
