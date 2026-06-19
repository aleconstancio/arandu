package tracing

import (
	"context"
	"log"
	"os"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

var TracerProvider = otel.GetTracerProvider()

func Tracer(name string) trace.Tracer {
	return otel.Tracer(name)
}

func InitTracerProvider(serviceName string) func() {
	ctx := context.Background()

	endpoint := os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")

	shutdown, err := InitExporter(ctx, endpoint, serviceName)
	if err != nil {
		log.Printf("[tracing] failed to initialize exporter: %v, falling back to noop", err)
		otel.SetTracerProvider(trace.NewNoopTracerProvider())
		return func() {}
	}

	TracerProvider = otel.GetTracerProvider()

	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	return func() {
		if err := shutdown(ctx); err != nil {
			log.Printf("[tracing] error shutting down: %v", err)
		}
	}
}

func StartSpan(ctx context.Context, name string, opts ...trace.SpanStartOption) (context.Context, trace.Span) {
	tp := otel.GetTracerProvider()
	if tp == nil {
		tp = trace.NewNoopTracerProvider()
	}
	return tp.Tracer("thoth").Start(ctx, name, opts...)
}

func WithAttributes(span trace.Span, attrs ...attribute.KeyValue) {
	span.SetAttributes(attrs...)
}
