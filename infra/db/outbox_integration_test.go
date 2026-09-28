//go:build integration

package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"

	"github.com/urupedev/arandu/v2/infra/db/dbtest"
)

const createOutboxTable = `
	CREATE TABLE IF NOT EXISTS outbox (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		type TEXT NOT NULL,
		payload JSONB NOT NULL,
		metadata JSONB,
		status TEXT NOT NULL DEFAULT 'pending',
		attempts INTEGER NOT NULL DEFAULT 0,
		last_error TEXT,
		scheduled_for TIMESTAMPTZ,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		processed_at TIMESTAMPTZ
	)
`

func TestEnqueueOutbox_Integration(t *testing.T) {
	conn, cleanup := dbtest.StartPostgres(t)
	defer cleanup()

	if _, err := conn.Exec(createOutboxTable); err != nil {
		t.Fatalf("create outbox table: %v", err)
	}

	tx, err := conn.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatalf("begin tx: %v", err)
	}
	defer tx.Rollback()

	payload := map[string]string{"item_id": "test-123"}
	metadata := map[string]string{"organization_id": "t-1"}

	if err := EnqueueOutbox(context.Background(), tx, "ITEM_TRANSITIONED", payload, metadata, nil); err != nil {
		t.Fatalf("EnqueueOutbox: %v", err)
	}

	if err := tx.Commit(); err != nil {
		t.Fatalf("commit: %v", err)
	}

	var count int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM outbox WHERE type = 'ITEM_TRANSITIONED'`).Scan(&count); err != nil {
		t.Fatalf("query outbox: %v", err)
	}
	if count != 1 {
		t.Errorf("expected 1 outbox event, got %d", count)
	}

	var rawPayload []byte
	if err := conn.QueryRow(`SELECT payload FROM outbox WHERE type = 'ITEM_TRANSITIONED'`).Scan(&rawPayload); err != nil {
		t.Fatalf("query payload: %v", err)
	}
	var decoded map[string]string
	if err := json.Unmarshal(rawPayload, &decoded); err != nil {
		t.Fatalf("unmarshal payload: %v", err)
	}
	if decoded["item_id"] != "test-123" {
		t.Errorf("expected item_id=test-123, got %s", decoded["item_id"])
	}
}

func TestEnqueueOutbox_RollbackDiscards(t *testing.T) {
	conn, cleanup := dbtest.StartPostgres(t)
	defer cleanup()

	if _, err := conn.Exec(createOutboxTable); err != nil {
		t.Fatalf("create outbox table: %v", err)
	}

	tx, err := conn.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatalf("begin tx: %v", err)
	}

	if err := EnqueueOutbox(context.Background(), tx, "TEST_EVENT", map[string]string{"key": "val"}, nil, nil); err != nil {
		t.Fatalf("EnqueueOutbox: %v", err)
	}

	tx.Rollback()

	var count int
	conn.QueryRow(`SELECT COUNT(*) FROM outbox WHERE type = 'TEST_EVENT'`).Scan(&count)
	if count != 0 {
		t.Errorf("expected 0 events after rollback, got %d", count)
	}
}

func TestEnqueueOutbox_NilMetadata(t *testing.T) {
	conn, cleanup := dbtest.StartPostgres(t)
	defer cleanup()

	if _, err := conn.Exec(createOutboxTable); err != nil {
		t.Fatalf("create outbox table: %v", err)
	}

	tx, err := conn.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatalf("begin tx: %v", err)
	}
	defer tx.Rollback()

	if err := EnqueueOutbox(context.Background(), tx, "NO_METADATA", struct{}{}, nil, nil); err != nil {
		t.Fatalf("EnqueueOutbox with nil metadata: %v", err)
	}

	if err := tx.Commit(); err != nil {
		t.Fatalf("commit: %v", err)
	}

	var metadata sql.NullString
	conn.QueryRow(`SELECT metadata FROM outbox WHERE type = 'NO_METADATA'`).Scan(&metadata)
	if metadata.Valid {
		t.Errorf("expected nil metadata, got %s", metadata.String)
	}
}
