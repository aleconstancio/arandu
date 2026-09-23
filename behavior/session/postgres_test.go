package session_test

import (
	"context"
	"testing"

	"github.com/urupedev/arandu/v2/behavior/session"
)

func TestPostgresStore_TableNameValidation(t *testing.T) {
	store := &session.PostgresStore{
		TableName: "invalid table name;",
	}

	err := store.EnsureSchema(context.Background())
	if err == nil {
		t.Fatal("expected error for invalid table name, got nil")
	}
}
