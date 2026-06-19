// Package session provides session management for agent conversations.
package session

import (
	"context"
	"time"
)

type Store interface {
	Create(ctx context.Context, tenantID string) (*Session, error)
	Get(ctx context.Context, tenantID, sessionID string) (*Session, error)
	List(ctx context.Context, tenantID string) ([]Session, error)
	AddTurn(ctx context.Context, tenantID, sessionID string, turn Turn, maxTurns int) error
	Delete(ctx context.Context, tenantID, sessionID string) error
	UpdateStatus(ctx context.Context, tenantID, sessionID string, status Status) error
	CleanupExpired(ctx context.Context, maxAge time.Duration) (int, error)
}
