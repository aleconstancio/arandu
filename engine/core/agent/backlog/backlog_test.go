package backlog_test

import (
	"context"
	"testing"
	"time"

	"github.com/aleconstancio/arandu/v2/engine/core/agent/backlog"
	"github.com/stretchr/testify/assert"
)

func TestPendingTurnFields(t *testing.T) {
	now := time.Now()
	turn := &backlog.PendingTurn{
		ID:         42,
		ChannelID:  "ch-abc",
		MessageID:  "msg-xyz",
		Content:    "test message",
		RetryCount: 1,
		MaxRetries: 5,
		Status:     "pending",
		Error:      "timeout",
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	assert.Equal(t, int64(42), turn.ID)
	assert.Equal(t, "ch-abc", turn.ChannelID)
	assert.Equal(t, "msg-xyz", turn.MessageID)
	assert.Equal(t, "test message", turn.Content)
	assert.Equal(t, 1, turn.RetryCount)
	assert.Equal(t, 5, turn.MaxRetries)
	assert.Equal(t, "pending", turn.Status)
	assert.Equal(t, "timeout", turn.Error)
	assert.Equal(t, now, turn.CreatedAt)
}

func TestNoOpBacklogStore_ImplementsInterface(t *testing.T) {
	var _ backlog.BacklogStore = &backlog.NoOpBacklogStore{}
}

func TestNoOpBacklogStore_Methods(t *testing.T) {
	s := &backlog.NoOpBacklogStore{}
	ctx := context.Background()

	tests := []struct {
		name    string
		action  func() error
	}{
		{
			name: "SavePendingTurn returns nil",
			action: func() error {
				return s.SavePendingTurn(ctx, &backlog.PendingTurn{ID: 1})
			},
		},
		{
			name: "MarkCompleted returns nil",
			action: func() error {
				return s.MarkCompleted(ctx, 1)
			},
		},
		{
			name: "MarkFailed returns nil",
			action: func() error {
				return s.MarkFailed(ctx, 1, "some error")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.action()
			assert.NoError(t, err)
		})
	}

	turns, err := s.GetPendingTurns(ctx, 10)
	assert.NoError(t, err)
	assert.Nil(t, turns)
}
