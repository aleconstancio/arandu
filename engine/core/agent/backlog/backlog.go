// Package backlog provides persistence for failed turns awaiting retry.
package backlog

import (
	"context"
	"time"
)

// BacklogStore persists failed turns for retry.
type BacklogStore interface {
	SavePendingTurn(ctx context.Context, turn *PendingTurn) error
	GetPendingTurns(ctx context.Context, limit int) ([]*PendingTurn, error)
	MarkCompleted(ctx context.Context, turnID int64) error
	MarkFailed(ctx context.Context, turnID int64, errMsg string) error
}

// PendingTurn represents a failed turn queued for retry.
type PendingTurn struct {
	ID         int64
	ChannelID  string
	MessageID  string
	Content    string
	RetryCount int
	MaxRetries int
	Status     string // "pending", "processing", "completed", "failed"
	Error      string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// NoOpBacklogStore does nothing (in-memory only).
type NoOpBacklogStore struct{}

func (s *NoOpBacklogStore) SavePendingTurn(_ context.Context, _ *PendingTurn) error { return nil }
func (s *NoOpBacklogStore) GetPendingTurns(_ context.Context, _ int) ([]*PendingTurn, error) {
	return nil, nil
}
func (s *NoOpBacklogStore) MarkCompleted(_ context.Context, _ int64) error        { return nil }
func (s *NoOpBacklogStore) MarkFailed(_ context.Context, _ int64, _ string) error { return nil }
