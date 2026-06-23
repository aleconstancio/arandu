package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// Checkpoint is a serialized snapshot of pipeline state after a stage completes.
type Checkpoint struct {
	ID        string          `json:"id"`
	TurnID    string          `json:"turn_id"`
	StageName string          `json:"stage_name"`
	State     json.RawMessage `json:"state"`
	CreatedAt time.Time       `json:"created_at"`
}

// Checkpointer saves and loads pipeline state snapshots.
type Checkpointer interface {
	Save(ctx context.Context, state *PipelineState) (*Checkpoint, error)
	Load(ctx context.Context, checkpointID string) (*PipelineState, error)
}

// NoopCheckpointer discards checkpoints (default when none configured).
type NoopCheckpointer struct{}

func (NoopCheckpointer) Save(_ context.Context, _ *PipelineState) (*Checkpoint, error) {
	return nil, nil
}

func (NoopCheckpointer) Load(_ context.Context, _ string) (*PipelineState, error) {
	return nil, fmt.Errorf("noop checkpointer: load not supported")
}

var _ Checkpointer = NoopCheckpointer{}
