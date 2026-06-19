package sentry

import (
	"context"
	"log/slog"
	"testing"
)

func TestInit_EmptyDSN(t *testing.T) {
	err := Init(Config{DSN: ""})
	if err != nil {
		t.Fatalf("expected nil error for empty DSN, got %v", err)
	}
}

func TestNewSlogErrorHandler(t *testing.T) {
	inner := slog.Default().Handler()
	h := NewSlogErrorHandler(inner)
	if h == nil {
		t.Fatal("expected non-nil handler")
	}

	if !h.Enabled(context.Background(), slog.LevelInfo) {
		t.Error("expected handler to be enabled for Info level")
	}
}

func TestSlogErrorHandler_WithAttrs(t *testing.T) {
	inner := slog.Default().Handler()
	h := NewSlogErrorHandler(inner)

	h2 := h.WithAttrs([]slog.Attr{slog.String("key", "value")})
	if h2 == nil {
		t.Fatal("expected non-nil handler from WithAttrs")
	}
}

func TestSlogErrorHandler_WithGroup(t *testing.T) {
	inner := slog.Default().Handler()
	h := NewSlogErrorHandler(inner)

	h2 := h.WithGroup("group")
	if h2 == nil {
		t.Fatal("expected non-nil handler from WithGroup")
	}
}

func TestRecover_NoPanic(t *testing.T) {
	Recover(context.Background())
}

func TestRecover_WithPanic(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("expected panic to be re-raised")
		}
		if r != "test panic" {
			t.Fatalf("expected 'test panic', got %v", r)
		}
	}()

	Recover(context.Background())
	panic("test panic")
}

func TestFlush(t *testing.T) {
	// Should not panic even without a initialized sentry client
	Flush()
}
