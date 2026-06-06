package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/aleconstancio/thoth/go-libs/intelligence"
)

// memCheckpointer is a test in-memory checkpointer.
type memCheckpointer struct {
	store map[string]*Checkpoint
}

func newMemCheckpointer() *memCheckpointer {
	return &memCheckpointer{store: make(map[string]*Checkpoint)}
}

func (m *memCheckpointer) Save(_ context.Context, state *PipelineState) (*Checkpoint, error) {
	raw, err := json.Marshal(state)
	if err != nil {
		return nil, err
	}
	cp := &Checkpoint{
		ID:        fmt.Sprintf("cp_%d", len(m.store)),
		TurnID:    state.TurnID,
		State:     raw,
		CreatedAt: time.Now(),
	}
	m.store[cp.ID] = cp
	state.CheckpointID = cp.ID
	return cp, nil
}

func (m *memCheckpointer) Load(_ context.Context, id string) (*PipelineState, error) {
	cp, ok := m.store[id]
	if !ok {
		return nil, fmt.Errorf("checkpoint %q not found", id)
	}
	var state PipelineState
	if err := json.Unmarshal(cp.State, &state); err != nil {
		return nil, err
	}
	return &state, nil
}

func TestCheckpointSaveAndLoad(t *testing.T) {
	cp := newMemCheckpointer()
	state := &PipelineState{
		TurnID:  "turn-1",
		Metrics: map[string]any{"raw": "hello"},
	}

	saved, err := cp.Save(context.Background(), state)
	if err != nil {
		t.Fatalf("Save() error: %v", err)
	}
	if saved.ID == "" {
		t.Error("expected checkpoint ID to be set")
	}
	if state.CheckpointID != saved.ID {
		t.Errorf("state.CheckpointID = %q, want %q", state.CheckpointID, saved.ID)
	}

	loaded, err := cp.Load(context.Background(), saved.ID)
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if loaded.TurnID != "turn-1" {
		t.Errorf("loaded.TurnID = %q, want %q", loaded.TurnID, "turn-1")
	}
}

func TestCheckpointLoadNotFound(t *testing.T) {
	cp := newMemCheckpointer()
	_, err := cp.Load(context.Background(), "nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent checkpoint")
	}
}

func TestNoopCheckpointerSaveReturnsNil(t *testing.T) {
	cp := NoopCheckpointer{}
	result, err := cp.Save(context.Background(), &PipelineState{})
	if err != nil {
		t.Fatalf("Save() error: %v", err)
	}
	if result != nil {
		t.Error("expected nil checkpoint from noop")
	}
}

func TestNoopCheckpointerLoadReturnsError(t *testing.T) {
	cp := NoopCheckpointer{}
	_, err := cp.Load(context.Background(), "any")
	if err == nil {
		t.Fatal("expected error from noop Load")
	}
}

func TestPipelineStateClone(t *testing.T) {
	original := &PipelineState{
		TurnID:  "t1",
		Metrics: map[string]any{"key": "value"},
		Audit:   []StageAudit{{Stage: "s1"}},
	}

	clone := original.Clone()
	clone.TurnID = "t2"
	clone.Metrics["key"] = "changed"
	clone.Audit = append(clone.Audit, StageAudit{Stage: "s2"})

	if original.TurnID != "t1" {
		t.Error("Clone mutated original TurnID")
	}
	if original.Metrics["key"] != "value" {
		t.Error("Clone mutated original Metrics")
	}
	if len(original.Audit) != 1 {
		t.Error("Clone mutated original Audit")
	}
}

// Integration tests: Checkpointer + Pipeline

func TestPipelineCheckpointsAfterEachStage(t *testing.T) {
	cp := newMemCheckpointer()
	cls := &mockClassifier{result: intelligence.DetailedClassification{Primary: "test"}}
	gen := &mockGenerator{result: &GatewayTurnResult{ReplyText: "ok"}}

	p := NewPipeline(
		WithStage(ClassifyStage(cls)),
		WithStage(GenerateStage(gen)),
		WithCheckpointer(cp),
	)

	_, err := p.Run(context.Background(), "raw")
	if err != nil {
		t.Fatalf("Run() error: %v", err)
	}

	// Should have 2 checkpoints (one per stage)
	if len(cp.store) != 2 {
		t.Errorf("expected 2 checkpoints, got %d", len(cp.store))
	}

	// Verify checkpoints have IDs and timestamps
	for id, ck := range cp.store {
		if ck.ID != id {
			t.Errorf("checkpoint key %q != ID %q", id, ck.ID)
		}
		if ck.CreatedAt.IsZero() {
			t.Error("checkpoint CreatedAt should be set")
		}
		if ck.State == nil {
			t.Error("checkpoint State should not be nil")
		}
	}
}

func TestPipelineCheckpointErrorLoggedNotFatal(t *testing.T) {
	cp := &errorCheckpointer{saveErr: fmt.Errorf("disk full")}
	cls := &mockClassifier{result: intelligence.DetailedClassification{Primary: "test"}}
	gen := &mockGenerator{result: &GatewayTurnResult{ReplyText: "ok"}}

	p := NewPipeline(
		WithStage(ClassifyStage(cls)),
		WithStage(GenerateStage(gen)),
		WithCheckpointer(cp),
	)

	result, err := p.Run(context.Background(), "raw")
	if err != nil {
		t.Fatalf("Run() error: %v — checkpoint errors should not fail pipeline", err)
	}
	if result.Generated.ReplyText != "ok" {
		t.Errorf("reply = %q, want %q", result.Generated.ReplyText, "ok")
	}
}

// errorCheckpointer always fails on Save.
type errorCheckpointer struct {
	saveErr error
}

func (e *errorCheckpointer) Save(_ context.Context, _ *PipelineState) (*Checkpoint, error) {
	return nil, e.saveErr
}

func (e *errorCheckpointer) Load(_ context.Context, _ string) (*PipelineState, error) {
	return nil, fmt.Errorf("not implemented")
}
