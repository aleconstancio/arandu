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

// ProcessPending queries, dispatches, and marks pending outbox events.
// Events are claimed inside a short transaction (FOR UPDATE SKIP LOCKED),
// then dispatched outside the transaction so that slow dispatchers
// do not hold row locks and block other processor instances.
func (op *OutboxProcessor) ProcessPending(ctx context.Context) error {
	events, err := op.claimEvents(ctx)
	if err != nil {
		return err
	}
	if len(events) == 0 {
		return nil
	}

	for _, ev := range events {
		op.dispatchAndMark(ctx, ev)
	}
	return nil
}

// claimEvents opens a transaction, locks pending rows with FOR UPDATE SKIP LOCKED,
// marks them as "processing", commits, and returns the claimed events.
func (op *OutboxProcessor) claimEvents(ctx context.Context) ([]dbOutboxEvent, error) {
	tx, err := op.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("outbox begin tx: %w", err)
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
		return nil, fmt.Errorf("outbox list pending: %w", err)
	}
	defer rows.Close()

	var events []dbOutboxEvent
	for rows.Next() {
		var ev dbOutboxEvent
		var meta []byte
		if err := rows.Scan(&ev.ID, &ev.Type, &ev.Payload, &meta, &ev.Attempts); err != nil {
			return nil, fmt.Errorf("scan outbox event: %w", err)
		}
		ev.Metadata = meta
		events = append(events, ev)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("outbox rows: %w", err)
	}
	rows.Close()

	if len(events) == 0 {
		return nil, tx.Commit()
	}

	ids := make([]any, len(events))
	placeholders := ""
	for i, ev := range events {
		if i > 0 {
			placeholders += ", "
		}
		placeholders += fmt.Sprintf("$%d", i+1)
		ids[i] = ev.ID
	}
	_, err = tx.ExecContext(ctx,
		fmt.Sprintf(`UPDATE outbox SET status = 'processing' WHERE id IN (%s)`, placeholders),
		ids...)
	if err != nil {
		return nil, fmt.Errorf("outbox mark processing: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("outbox commit claim: %w", err)
	}
	return events, nil
}

// dispatchAndMark dispatches a single event outside any transaction,
// then updates its status in a fresh transaction.
func (op *OutboxProcessor) dispatchAndMark(ctx context.Context, ev dbOutboxEvent) {
	var payloadMap any
	if err := json.Unmarshal(ev.Payload, &payloadMap); err != nil {
		op.scheduleRetry(ctx, ev.ID, fmt.Sprintf("json unmarshal payload: %s", err.Error()), ev.Attempts+1)
		return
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
		op.scheduleRetry(ctx, ev.ID, err.Error(), ev.Attempts+1)
	} else {
		op.markProcessed(ctx, ev.ID)
	}
}

func (op *OutboxProcessor) markProcessed(ctx context.Context, id string) {
	_, err := op.db.ExecContext(ctx,
		`UPDATE outbox SET status = 'processed', processed_at = NOW() WHERE id = $1`, id)
	if err != nil {
		op.logger.Error("failed to mark outbox event processed", "id", id, "error", err)
	}
}

// scheduleRetry applies exponential backoff: 30s, 60s, 120s, ...
// and marks the event as permanently failed once maxAttempts is exceeded.
func (op *OutboxProcessor) scheduleRetry(ctx context.Context, id string, reason string, attempts int) {
	if attempts >= op.maxAttempts {
		_, err := op.db.ExecContext(ctx,
			`UPDATE outbox SET status = 'failed', attempts = $1, last_error = $2, processed_at = NOW() WHERE id = $3`,
			attempts, reason, id)
		if err != nil {
			op.logger.Error("failed to mark outbox event failed", "id", id, "error", err)
		}
		return
	}

	shift := attempts - 1
	if shift < 0 {
		shift = 0
	}
	if shift > 20 { // cap backoff at ~347 days and keep the shift bounded for uint conversion
		shift = 20
	}
	backoff := time.Duration(1<<shift) * 30 * time.Second
	nextRun := time.Now().Add(backoff)
	_, err := op.db.ExecContext(ctx,
		`UPDATE outbox SET status = 'pending', attempts = $1, last_error = $2, scheduled_for = $3, processed_at = NULL WHERE id = $4`,
		attempts, reason, nextRun, id)
	if err != nil {
		op.logger.Error("failed to schedule outbox retry", "id", id, "error", err)
	}
}
