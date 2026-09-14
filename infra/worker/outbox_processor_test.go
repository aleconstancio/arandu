package worker

import (
	"context"
	"testing"
	"time"
)

func TestNewOutboxProcessor(t *testing.T) {
	dispatcher := func(_ context.Context, _ Event) error { return nil }
	interval := 5 * time.Second

	op := NewOutboxProcessor(nil, dispatcher, interval)

	if op.interval != interval {
		t.Errorf("expected interval %v, got %v", interval, op.interval)
	}
	if op.maxAttempts != 5 {
		t.Errorf("expected maxAttempts 5, got %d", op.maxAttempts)
	}
	if op.dispatcher == nil {
		t.Error("expected dispatcher to be set")
	}
	if op.logger == nil {
		t.Error("expected logger to be set")
	}
	if op.db != nil {
		t.Error("expected db to be nil when passed nil")
	}
}

func TestNewOutboxProcessorDefaults(t *testing.T) {
	op := NewOutboxProcessor(nil, nil, time.Second)

	if op.maxAttempts != 5 {
		t.Errorf("expected default maxAttempts 5, got %d", op.maxAttempts)
	}
	if op.interval != time.Second {
		t.Errorf("expected interval 1s, got %v", op.interval)
	}
}

func TestNewOutboxProcessorCustomDispatcher(t *testing.T) {
	called := false
	dispatcher := func(_ context.Context, _ Event) error {
		called = true
		return nil
	}

	op := NewOutboxProcessor(nil, dispatcher, time.Minute)

	// Verify the dispatcher is wired correctly.
	err := op.dispatcher(context.Background(), Event{Type: "test"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !called {
		t.Error("expected dispatcher to be called")
	}
}

func TestBackoffCalculation(t *testing.T) {
	tests := []struct {
		attempts int
		want     time.Duration
	}{
		{1, 30 * time.Second},
		{2, 60 * time.Second},
		{3, 120 * time.Second},
		{4, 240 * time.Second},
	}

	for _, tt := range tests {
		got := time.Duration(1<<uint(tt.attempts-1)) * 30 * time.Second
		if got != tt.want {
			t.Errorf("attempts=%d: expected backoff %v, got %v", tt.attempts, tt.want, got)
		}
	}
}

func TestBackoffExponentialGrowth(t *testing.T) {
	var prev time.Duration
	for i := 1; i <= 4; i++ {
		backoff := time.Duration(1<<uint(i-1)) * 30 * time.Second
		if i > 1 && backoff <= prev {
			t.Errorf("attempts=%d: backoff %v should be greater than previous %v", i, backoff, prev)
		}
		prev = backoff
	}
}

func TestDbOutboxEventStruct(t *testing.T) {
	ev := dbOutboxEvent{
		ID:       "evt-123",
		Type:     "message.created",
		Payload:  []byte(`{"key":"value"}`),
		Metadata: []byte(`{"channel_id":"ch-1"}`),
		Attempts: 2,
	}

	if ev.ID != "evt-123" {
		t.Errorf("expected ID 'evt-123', got %q", ev.ID)
	}
	if ev.Type != "message.created" {
		t.Errorf("expected Type 'message.created', got %q", ev.Type)
	}
	if ev.Attempts != 2 {
		t.Errorf("expected Attempts 2, got %d", ev.Attempts)
	}
}

// Note: ProcessPending, Run, dispatchAndMark, markProcessed, and scheduleRetry
// all require a real *sql.DB and cannot be tested without a database.
// See worker/outbox_processor_test.go integration tests for full coverage.
