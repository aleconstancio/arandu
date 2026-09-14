package tracing

import (
	"context"
	"fmt"
	"os"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
	"go.opentelemetry.io/otel/trace"
)

type TracerOption func(*tracerConfig)

type tracerConfig struct {
	sampleRate float64
	insecure   bool
}

func WithSampleRate(rate float64) TracerOption {
	return func(c *tracerConfig) {
		c.sampleRate = rate
	}
}

func WithInsecure(insecure bool) TracerOption {
	return func(c *tracerConfig) {
		c.insecure = insecure
	}
}

func InitExporter(ctx context.Context, endpoint string, serviceName string, opts ...TracerOption) (func(context.Context) error, error) {
	cfg := &tracerConfig{
		sampleRate: 1.0,
		insecure:   true,
	}
	for _, opt := range opts {
		opt(cfg)
	}

	if endpoint == "" {
		otel.SetTracerProvider(trace.NewNoopTracerProvider())
		return func(ctx context.Context) error { return nil }, nil
	}

	exporterOpts := []otlptracegrpc.Option{
		otlptracegrpc.WithEndpoint(endpoint),
	}
	if cfg.insecure {
		exporterOpts = append(exporterOpts, otlptracegrpc.WithInsecure())
	}

	exporter, err := otlptracegrpc.New(ctx, exporterOpts...)
	if err != nil {
		return nil, fmt.Errorf("create OTLP exporter: %w", err)
	}

	res, err := InitResource(ctx, serviceName)
	if err != nil {
		return nil, fmt.Errorf("init resource: %w", err)
	}

	tp, err := InitProvider(ctx, exporter, res, opts...)
	if err != nil {
		return nil, fmt.Errorf("init provider: %w", err)
	}
	otel.SetTracerProvider(tp)

	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	shutdown := func(ctx context.Context) error {
		if tp != nil {
			if err := tp.Shutdown(ctx); err != nil {
				return fmt.Errorf("shutdown tracer provider: %w", err)
			}
		}
		return nil
	}

	return shutdown, nil
}

func InitExporterFromEnv(ctx context.Context, opts ...TracerOption) (func(context.Context) error, error) {
	endpoint := os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")
	serviceName := os.Getenv("OTEL_SERVICE_NAME")
	if serviceName == "" {
		serviceName = "arandu"
	}

	return InitExporter(ctx, endpoint, serviceName, opts...)
}

func InitResource(ctx context.Context, serviceName string) (*resource.Resource, error) {
	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceName(serviceName),
			semconv.DeploymentEnvironment(os.Getenv("ENV")),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("create resource: %w", err)
	}
	return res, nil
}

func InitProvider(ctx context.Context, exporter sdktrace.SpanExporter, res *resource.Resource, opts ...TracerOption) (*sdktrace.TracerProvider, error) {
	cfg := &tracerConfig{
		sampleRate: 1.0,
	}
	for _, opt := range opts {
		opt(cfg)
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
		sdktrace.WithSampler(sdktrace.TraceIDRatioBased(cfg.sampleRate)),
	)

	otel.SetTracerProvider(tp)
	return tp, nil
}
