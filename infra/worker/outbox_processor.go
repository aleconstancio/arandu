package worker

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"
)

type dbOutboxEvent struct {
	ID       string
	Type     string
	Payload  []byte
	Metadata []byte
	Attempts int
}

// OutboxProcessor periodically polls the database outbox table,
// routes pending events, and updates status accordingly.
type OutboxProcessor struct {
	db          *sql.DB
	dispatcher  func(ctx context.Context, event Event) error
	interval    time.Duration
	maxAttempts int
	logger      *slog.Logger
}

// NewOutboxProcessor creates a processor using the database connection,
// a dispatcher function, and polling interval.
func NewOutboxProcessor(
	db *sql.DB,
	dispatcher func(ctx context.Context, event Event) error,
	interval time.Duration,
) *OutboxProcessor {
	return &OutboxProcessor{
		db:          db,
		dispatcher:  dispatcher,
		interval:    interval,
		maxAttempts: 5,
		logger:      slog.Default().With("component", "outbox_processor"),
	}
}

// Run starts the processing loop, blocking until context cancellation.
func (op *OutboxProcessor) Run(ctx context.Context) {
	ticker := time.NewTicker(op.interval)
	defer ticker.Stop()

	op.logger.Info("outbox processor started")
	for {
		select {
		case <-ctx.Done():
			op.logger.Info("outbox processor stopped")
			return
		case <-ticker.C:
			if err := op.ProcessPending(ctx); err != nil {
				op.logger.Error("failed to process pending outbox events", "error", err)
			}
		}
	}
}

// ProcessPending queries, parses, dispatches, and marks pending outbox events.
// It uses FOR UPDATE SKIP LOCKED to guarantee safety across multiple processor
// instances. Events whose scheduled_for is in the future are skipped.
func (op *OutboxProcessor) ProcessPending(ctx context.Context) error {
	tx, err := op.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("outbox begin tx: %w", err)
	}
	defer tx.Rollback()

	rows, err := tx.QueryContext(ctx,
		`SELECT id, type, payload, metadata, attempts 
		 FROM outbox 
		 WHERE status = 'pending' AND attempts < $1
		   AND (scheduled_for IS NULL OR scheduled_for <= NOW())
		 ORDER BY created_at ASC LIMIT 50
		 FOR UPDATE SKIP LOCKED`, op.maxAttempts)
	if err != nil {
		return fmt.Errorf("outbox list pending: %w", err)
	}
	defer rows.Close()

	var events []dbOutboxEvent
	for rows.Next() {
		var ev dbOutboxEvent
		var meta []byte
		if err := rows.Scan(&ev.ID, &ev.Type, &ev.Payload, &meta, &ev.Attempts); err != nil {
			return fmt.Errorf("scan outbox event: %w", err)
		}
		ev.Metadata = meta
		events = append(events, ev)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("outbox rows: %w", err)
	}
	rows.Close()

	for _, ev := range events {
		var payloadMap any
		if err := json.Unmarshal(ev.Payload, &payloadMap); err != nil {
			op.scheduleRetry(ctx, tx, ev.ID, fmt.Sprintf("json unmarshal payload: %s", err.Error()), ev.Attempts+1)
			continue
		}

		var metadataMap map[string]any
		if len(ev.Metadata) > 0 {
			_ = json.Unmarshal(ev.Metadata, &metadataMap)
		}

		var channelID string
		if metadataMap != nil {
			if cid, ok := metadataMap["channel_id"].(string); ok {
				channelID = cid
			}
		}

		workEvent := Event{
			Type:      ev.Type,
			ChannelID: channelID,
			Payload:   payloadMap,
			Metadata:  metadataMap,
		}

		if err := op.dispatcher(ctx, workEvent); err != nil {
			op.scheduleRetry(ctx, tx, ev.ID, err.Error(), ev.Attempts+1)
		} else {
			op.markProcessed(ctx, tx, ev.ID)
		}
	}

	return tx.Commit()
}

func (op *OutboxProcessor) markProcessed(ctx context.Context, tx *sql.Tx, id string) {
	_, err := tx.ExecContext(ctx,
		`UPDATE outbox SET status = 'processed', processed_at = NOW() WHERE id = $1`, id)
	if err != nil {
		op.logger.Error("failed to mark outbox event processed", "id", id, "error", err)
	}
}

// scheduleRetry applies exponential backoff: 30s, 60s, 120s, ...
// and marks the event as permanently failed once maxAttempts is exceeded.
func (op *OutboxProcessor) scheduleRetry(ctx context.Context, tx *sql.Tx, id string, reason string, attempts int) {
	if attempts >= op.maxAttempts {
		_, err := tx.ExecContext(ctx,
			`UPDATE outbox SET status = 'failed', attempts = $1, last_error = $2, processed_at = NOW() WHERE id = $3`,
			attempts, reason, id)
		if err != nil {
			op.logger.Error("failed to mark outbox event failed", "id", id, "error", err)
		}
		return
	}

	backoff := time.Duration(1<<uint(attempts-1)) * 30 * time.Second
	nextRun := time.Now().Add(backoff)
	_, err := tx.ExecContext(ctx,
		`UPDATE outbox SET status = 'pending', attempts = $1, last_error = $2, scheduled_for = $3, processed_at = NULL WHERE id = $4`,
		attempts, reason, nextRun, id)
	if err != nil {
		op.logger.Error("failed to schedule outbox retry", "id", id, "error", err)
	}
}
