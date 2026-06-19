# tracing - OpenTelemetry Integration

Package `tracing` provides OpenTelemetry tracer initialization and span utilities.

## Quick Usage

```go
import "github.com/aleconstancio/thoth/go-libs/util/tracing"

// Initialize tracer from environment
shutdown := tracing.InitTracerProvider("my-service")
defer shutdown(ctx)

// Start a span
ctx, span := tracing.StartSpan(ctx, "operation-name")
defer span.End()

// Add attributes
tracing.WithAttributes(span, attribute.String("key", "value"))
```

## Features

- OTLP gRPC exporter configuration
- Automatic fallback to noop provider
- Text map propagation (TraceContext + Baggage)
- Span creation and attribute helpers
