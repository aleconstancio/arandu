package runpg

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/aleconstancio/probat/run"
)

// AppendEvent implements run.Store.
func (s *PostgresStore) AppendEvent(ctx context.Context, tenantID string, ev *run.Event) (run.Event, error) {
	if tenantID == "" {
		return run.Event{}, fmt.Errorf("%w: tenant id is required", run.ErrInvalidRequest)
	}
	if ev == nil {
		return run.Event{}, fmt.Errorf("%w: event is required", run.ErrInvalidEvent)
	}
	if ev.RunID == "" {
		return run.Event{}, fmt.Errorf("%w: run id is required", run.ErrInvalidEvent)
	}
	if ev.Type == "" {
		return run.Event{}, fmt.Errorf("%w: type is required", run.ErrInvalidEvent)
	}
	if err := validateJSON("payload", ev.Payload); err != nil {
		return run.Event{}, err
	}

	var event run.Event
	err := s.withTenantTx(ctx, tenantID, func(tx *sql.Tx) error {
		if _, err := s.lockRun(ctx, tx, tenantID, ev.RunID); err != nil {
			return err
		}
		now := s.nowTime()
		var err error
		event, err = s.insertEvent(ctx, tx, tenantID, ev.RunID, ev.Type, ev.Payload, now)
		if err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, queryTouchRun, tenantID, ev.RunID, now); err != nil {
			return fmt.Errorf("touch run: %w", err)
		}
		return nil
	})
	if err != nil {
		return run.Event{}, err
	}
	return event, nil
}

// Events implements run.Store.
func (s *PostgresStore) Events(ctx context.Context, tenantID, runID string, afterSequence int64) ([]run.Event, error) {
	if err := validateScope(tenantID, runID); err != nil {
		return nil, err
	}
	if afterSequence < 0 {
		return nil, fmt.Errorf("%w: sequence cannot be negative", run.ErrInvalidRequest)
	}

	events := make([]run.Event, 0)
	err := s.withTenantTx(ctx, tenantID, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx, queryListEvents, tenantID, runID, afterSequence)
		if err != nil {
			return fmt.Errorf("list events: %w", err)
		}
		defer func() { _ = rows.Close() }()

		for rows.Next() {
			event, scanErr := scanEvent(rows)
			if scanErr != nil {
				return fmt.Errorf("scan event: %w", scanErr)
			}
			events = append(events, event)
		}
		if err = rows.Err(); err != nil {
			return fmt.Errorf("list events: %w", err)
		}
		if err = rows.Close(); err != nil {
			return fmt.Errorf("list events: %w", err)
		}
		if len(events) == 0 {
			var marker int
			err = tx.QueryRowContext(ctx, queryRunExists, tenantID, runID).Scan(&marker)
			if errors.Is(err, sql.ErrNoRows) {
				return run.ErrRunNotFound
			}
			if err != nil {
				return fmt.Errorf("check run: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return events, nil
}

// SaveCheckpoint implements run.Store.

func (s *PostgresStore) insertEvent(
	ctx context.Context,
	tx *sql.Tx,
	tenantID, runID, eventType string,
	payload json.RawMessage,
	now time.Time,
) (run.Event, error) {
	var sequence int64
	if err := tx.QueryRowContext(ctx, queryNextEventSequence, tenantID, runID).Scan(&sequence); err != nil {
		return run.Event{}, fmt.Errorf("next event sequence: %w", err)
	}
	id, err := randomID("evt_")
	if err != nil {
		return run.Event{}, err
	}
	event := run.Event{
		ID:        id,
		RunID:     runID,
		Sequence:  sequence,
		Type:      eventType,
		Payload:   cloneRaw(payload),
		CreatedAt: now,
	}
	if _, err = tx.ExecContext(ctx, queryInsertEvent,
		tenantID, runID, sequence, id, eventType, jsonValue(event.Payload), now,
	); err != nil {
		return run.Event{}, fmt.Errorf("insert event: %w", err)
	}
	return event, nil
}

func scanEvent(row interface{ Scan(dest ...any) error }) (run.Event, error) {
	var (
		event   run.Event
		payload []byte
	)
	if err := row.Scan(
		&event.ID,
		&event.RunID,
		&event.Sequence,
		&event.Type,
		&payload,
		&event.CreatedAt,
	); err != nil {
		return run.Event{}, err
	}
	event.Payload = cloneRaw(payload)
	return event, nil
}
