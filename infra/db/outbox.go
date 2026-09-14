package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"
)

// OutboxEvent represents a pending outbound event that must be processed
// in a transactionally consistent manner.
type OutboxEvent struct {
	ID          string          `json:"id"`
	Type        string          `json:"type"`
	Payload     json.RawMessage `json:"payload"`
	Metadata    json.RawMessage `json:"metadata,omitempty"`
	Status      string          `json:"status"` // pending, processed, failed
	Attempts    int             `json:"attempts"`
	LastError   sql.NullString  `json:"last_error,omitempty"`
	CreatedAt   time.Time       `json:"created_at"`
	ProcessedAt sql.NullTime    `json:"processed_at,omitempty"`
}

// EnqueueOutbox serializes the payload and metadata, inserting a new
// event record into the outbox table inside the current transaction.
// If runAt is non-nil the event is deferred until that time.
func EnqueueOutbox(
	ctx context.Context,
	tx *sql.Tx,
	eventType string,
	payload any,
	metadata any,
	runAt *time.Time,
) error {
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	var metadataBytes []byte
	if metadata != nil {
		metadataBytes, err = json.Marshal(metadata)
		if err != nil {
			return err
		}
	}

	query := `
		INSERT INTO outbox (type, payload, metadata, scheduled_for, status)
		VALUES ($1, $2, $3, $4, 'pending')
	`
	_, err = tx.ExecContext(ctx, query, eventType, payloadBytes, metadataBytes, runAt)
	return err
}

// ScheduleEvent inserts a new outbox event outside a transaction,
// scheduled to run at the given time.
func ScheduleEvent(ctx context.Context, db *sql.DB, eventType string, payload any, metadata map[string]any, runAt time.Time) error {
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	var metadataBytes []byte
	if metadata != nil {
		metadataBytes, err = json.Marshal(metadata)
		if err != nil {
			return err
		}
	}

	_, err = db.ExecContext(ctx,
		`INSERT INTO outbox (type, payload, metadata, scheduled_for) VALUES ($1, $2, $3, $4)`,
		eventType, payloadBytes, metadataBytes, runAt,
	)
	return err
}
