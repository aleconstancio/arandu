package backlog_test

import (
	"context"
	"testing"
	"time"

	"github.com/aleconstancio/talos/engine/core/agent/backlog"
)

func TestNoOpBacklogStore(t *testing.T) {
	s := &backlog.NoOpBacklogStore{}
	ctx := context.Background()

	err := s.SavePendingTurn(ctx, &backlog.PendingTurn{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	turns, err := s.GetPendingTurns(ctx, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if turns != nil {
		t.Errorf("expected nil, got %v", turns)
	}

	err = s.MarkCompleted(ctx, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	err = s.MarkFailed(ctx, 1, "test error")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestPendingTurn(t *testing.T) {
	turn := &backlog.PendingTurn{
		ID:         1,
		ChannelID:  "ch-1",
		MessageID:  "msg-1",
		Content:    "hello",
		RetryCount: 0,
		MaxRetries: 3,
		Status:     "pending",
		CreatedAt:  time.Now(),
	}

	if turn.ID != 1 {
		t.Errorf("expected ID 1, got %d", turn.ID)
	}
	if turn.Status != "pending" {
		t.Errorf("expected status pending, got %s", turn.Status)
	}
}
