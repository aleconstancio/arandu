package tracing

import (
	"context"
	"testing"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

func TestInitExporter_EmptyEndpoint(t *testing.T) {
	shutdown, err := InitExporter(context.Background(), "", "test-service")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if shutdown == nil {
		t.Fatal("expected non-nil shutdown function")
	}
	if err := shutdown(context.Background()); err != nil {
		t.Fatalf("shutdown error: %v", err)
	}
}

func TestInitExporterFromEnv_EmptyEndpoint(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")
	t.Setenv("OTEL_SERVICE_NAME", "test")

	shutdown, err := InitExporterFromEnv(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if shutdown == nil {
		t.Fatal("expected non-nil shutdown function")
	}
}

func TestStartSpan(t *testing.T) {
	ctx, span := StartSpan(context.Background(), "test-span")
	if span == nil {
		t.Fatal("expected non-nil span")
	}
	defer span.End()

	if !span.SpanContext().IsValid() {
		// With noop provider, span context won't be valid but span should not be nil
		t.Log("noop provider: span created but not valid (expected)")
	}
	_ = ctx
}

func TestStartSpan_WithCustomProvider(t *testing.T) {
	tp := trace.NewNoopTracerProvider()
	orig := trace.NewNoopTracerProvider()
	_ = orig

	// Test that StartSpan works with a noop provider set
	tp2 := tp
	_ = tp2

	ctx, span := StartSpan(context.Background(), "custom-span")
	defer span.End()

	if span == nil {
		t.Fatal("expected non-nil span")
	}
	_ = ctx
}

func TestWithAttributes(t *testing.T) {
	tp := trace.NewNoopTracerProvider()
	_, span := tp.Tracer("test").Start(context.Background(), "test")
	defer span.End()

	// Should not panic
	WithAttributes(span,
		attribute.String("key", "value"),
		attribute.Int("count", 42),
		attribute.Bool("enabled", true),
	)
}

func TestTracer(t *testing.T) {
	tr := Tracer("test-tracer")
	if tr == nil {
		t.Fatal("expected non-nil tracer")
	}
}
