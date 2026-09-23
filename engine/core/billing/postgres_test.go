package billing_test

import (
	"context"
	"testing"

	"github.com/urupedev/arandu/v2/engine/core/billing"
)

func TestPostgresTracker_NilDB(t *testing.T) {
	tracker := billing.NewPostgresTracker(nil)

	// Passing nil DB should fail gracefully on Migrate
	err := tracker.Migrate(context.Background())
	if err == nil {
		t.Fatal("expected error on nil DB, got nil")
	}
}
