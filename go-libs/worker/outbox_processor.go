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
func (op *OutboxProcessor) ProcessPending(ctx context.Context) error {
	rows, err := op.db.QueryContext(ctx,
		`SELECT id, type, payload, metadata, attempts 
		 FROM outbox 
		 WHERE status = 'pending' AND attempts < $1
		 ORDER BY created_at ASC LIMIT 50`, op.maxAttempts)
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

	for _, ev := range events {
		var payloadMap any
		if err := json.Unmarshal(ev.Payload, &payloadMap); err != nil {
			op.markFailed(ctx, ev.ID, fmt.Sprintf("json unmarshal payload: %s", err.Error()), ev.Attempts+1)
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
			op.markFailed(ctx, ev.ID, err.Error(), ev.Attempts+1)
		} else {
			op.markProcessed(ctx, ev.ID)
		}
	}

	return nil
}

func (op *OutboxProcessor) markProcessed(ctx context.Context, id string) {
	_, err := op.db.ExecContext(ctx,
		`UPDATE outbox SET status = 'processed', processed_at = NOW() WHERE id = $1`, id)
	if err != nil {
		op.logger.Error("failed to mark outbox event processed", "id", id, "error", err)
	}
}

func (op *OutboxProcessor) markFailed(ctx context.Context, id string, reason string, attempts int) {
	status := "pending"
	if attempts >= op.maxAttempts {
		status = "failed"
	}
	_, err := op.db.ExecContext(ctx,
		`UPDATE outbox SET status = $1, attempts = $2, last_error = $3, processed_at = CASE WHEN $1 = 'failed' THEN NOW() ELSE NULL END WHERE id = $4`,
		status, attempts, reason, id)
	if err != nil {
		op.logger.Error("failed to update failed outbox event status", "id", id, "error", err)
	}
}
