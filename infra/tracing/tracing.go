package tracing

import (
	"context"
	"log/slog"
	"os"
	"sync"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

var (
	tracerProvider    = otel.GetTracerProvider()
	defaultTracerName = "arandu"
	defaultMu         sync.RWMutex
)

// GetTracerProvider returns the current TracerProvider.
func GetTracerProvider() trace.TracerProvider {
	return tracerProvider
}

// SetDefaultTracerName overrides the default tracer name used by StartSpan.
func SetDefaultTracerName(name string) {
	defaultMu.Lock()
	defer defaultMu.Unlock()
	defaultTracerName = name
}

// getDefaultTracerName returns the current default tracer name.
func getDefaultTracerName() string {
	defaultMu.RLock()
	defer defaultMu.RUnlock()
	return defaultTracerName
}

func Tracer(name string) trace.Tracer {
	return otel.Tracer(name)
}

func InitTracerProvider(serviceName string, opts ...TracerOption) func() {
	ctx := context.Background()

	endpoint := os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")

	shutdown, err := InitExporter(ctx, endpoint, serviceName, opts...)
	if err != nil {
		slog.Warn("[tracing] failed to initialize exporter, falling back to noop", "error", err)
		otel.SetTracerProvider(trace.NewNoopTracerProvider())
		return func() {}
	}

	tracerProvider = otel.GetTracerProvider()

	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	return func() {
		if err := shutdown(ctx); err != nil {
			slog.Warn("[tracing] error shutting down", "error", err)
		}
	}
}

func StartSpan(ctx context.Context, name string, opts ...trace.SpanStartOption) (context.Context, trace.Span) {
	tp := otel.GetTracerProvider()
	if tp == nil {
		tp = trace.NewNoopTracerProvider()
	}
	return tp.Tracer(getDefaultTracerName()).Start(ctx, name, opts...)
}

func WithAttributes(span trace.Span, attrs ...attribute.KeyValue) {
	span.SetAttributes(attrs...)
}
