package agent

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestPipeline_StageTimeout(t *testing.T) {
	slowStage := &mockStage{
		name: "slow",
		runFunc: func(ctx context.Context, state *PipelineState) error {
			select {
			case <-time.After(2 * time.Second):
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		},
	}

	pipeline := NewPipeline(
		WithStage(slowStage),
		WithStageTimeout("slow", 100*time.Millisecond),
	)

	_, err := pipeline.Run(context.Background(), nil)

	if !errors.Is(err, ErrStageTimeout) {
		t.Errorf("expected ErrStageTimeout, got: %v", err)
	}
}

// mockStage implements Stage with a configurable run function.
type mockStage struct {
	name    string
	runFunc func(ctx context.Context, state *PipelineState) error
}

func (m *mockStage) Name() string { return m.name }

func (m *mockStage) Run(ctx context.Context, state *PipelineState) error {
	return m.runFunc(ctx, state)
}
