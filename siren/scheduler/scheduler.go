package scheduler

import (
	"context"
	"database/sql"
	"log/slog"
	"time"

	"github.com/aleconstancio/talos/infra/db"
	"github.com/aleconstancio/talos/infra/worker"
)

type PostScheduler struct {
	db     *sql.DB
	worker *worker.Worker
	logger *slog.Logger
}

func NewPostScheduler(db *sql.DB, w *worker.Worker, logger *slog.Logger) *PostScheduler {
	return &PostScheduler{db: db, worker: w, logger: logger}
}

// SchedulePost schedules a post for future publishing via the outbox
func (s *PostScheduler) SchedulePost(ctx context.Context, postID string, publishDate time.Time) error {
	payload := map[string]any{
		"post_id": postID,
	}
	metadata := map[string]any{
		"type": "post.publish",
	}
	return db.ScheduleEvent(ctx, s.db, "post.publish", payload, metadata, publishDate)
}

// CancelPost removes a scheduled post from the outbox
func (s *PostScheduler) CancelPost(ctx context.Context, postID string) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE outbox SET status = 'cancelled' WHERE type = 'post.publish' AND payload->>'post_id' = $1 AND status = 'pending'`,
		postID,
	)
	return err
}

// ReschedulePost updates the scheduled time for a post
func (s *PostScheduler) ReschedulePost(ctx context.Context, postID string, newDate time.Time) error {
	if err := s.CancelPost(ctx, postID); err != nil {
		return err
	}
	return s.SchedulePost(ctx, postID, newDate)
}

// RefreshToken schedules a token refresh before expiry
func (s *PostScheduler) RefreshToken(ctx context.Context, integrationID string, expiresAt time.Time) error {
	refreshAt := expiresAt.Add(-5 * time.Minute)
	if refreshAt.Before(time.Now()) {
		refreshAt = time.Now().Add(1 * time.Minute)
	}

	payload := map[string]any{
		"integration_id": integrationID,
	}
	metadata := map[string]any{
		"type": "integration.refresh_token",
	}
	return db.ScheduleEvent(ctx, s.db, "integration.refresh_token", payload, metadata, refreshAt)
}

// SendEmail queues an email for delivery
func (s *PostScheduler) SendEmail(ctx context.Context, to, subject, html string) error {
	payload := map[string]any{
		"to":      to,
		"subject": subject,
		"html":    html,
	}
	metadata := map[string]any{
		"type": "email.send",
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO outbox (type, payload, metadata) VALUES ($1, $2, $3)`,
		"email.send", payload, metadata,
	)
	return err
}

// CheckMissingPosts scans for posts stuck in QUEUE for more than 3 hours
func (s *PostScheduler) CheckMissingPosts(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE posts SET state = 'ERROR', updated_at = NOW()
		 WHERE state = 'QUEUE' AND publish_date < NOW() - INTERVAL '3 hours' AND deleted_at IS NULL`,
	)
	return err
}
