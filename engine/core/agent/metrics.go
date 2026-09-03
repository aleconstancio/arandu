package agent

import (
	"github.com/aleconstancio/arandu/v2/engine/core/agent/metrics"
)

// MetricsCollector records pipeline telemetry.
type MetricsCollector = metrics.MetricsCollector

// NoOpMetricsCollector discards all metrics.
type NoOpMetricsCollector = metrics.NoOpMetricsCollector

// LogMetricsCollector prints metrics to a logger function.
type LogMetricsCollector = metrics.LogMetricsCollector
