// Package session provides session management for agent conversations.
package session

import (
	"context"
	"time"
)

type Store interface {
	Create(ctx context.Context, organizationID string) (*Session, error)
	Get(ctx context.Context, organizationID, sessionID string) (*Session, error)
	List(ctx context.Context, organizationID string) ([]Session, error)
	Update(ctx context.Context, organizationID, sessionID string, updates SessionUpdates) (*Session, error)
	AddTurn(ctx context.Context, organizationID, sessionID string, turn Turn, maxTurns int) error
	Delete(ctx context.Context, organizationID, sessionID string) error
	UpdateStatus(ctx context.Context, organizationID, sessionID string, status Status) error
	CleanupExpired(ctx context.Context, maxAge time.Duration) (int, error)
}
