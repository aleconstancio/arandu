package worker

import (
	"log/slog"
	"time"
)

var _ MetricsCollector = (*LogMetricsCollector)(nil)

// MetricsCollector records pipeline metrics.
type MetricsCollector interface {
	RecordEvent(routeKey string, duration time.Duration, err error)
}

// LogMetricsCollector logs metrics via slog.
type LogMetricsCollector struct {
	Logger *slog.Logger
}

func (c *LogMetricsCollector) log() *slog.Logger {
	if c.Logger != nil {
		return c.Logger
	}
	return slog.Default()
}

// RecordEvent logs an event processing result.
func (c *LogMetricsCollector) RecordEvent(routeKey string, duration time.Duration, err error) {
	c.log().Info("event processed",
		"route", routeKey,
		"duration_ms", duration.Milliseconds(),
		"error", err != nil,
	)
}
