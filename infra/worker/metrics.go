package worker

import (
	"log/slog"
	"time"
)

var _ MetricsCollector = (*LogMetricsCollector)(nil)

// MetricsCollector records pipeline metrics.
type MetricsCollector interface {
	RecordEvent(routeKey string, duration time.Duration, err error)
	RecordLLMCall(model string, inputTokens, outputTokens int, duration time.Duration)
	RecordMemoryOp(op string, duration time.Duration, err error)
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

// RecordLLMCall logs an LLM call result.
func (c *LogMetricsCollector) RecordLLMCall(model string, inputTokens, outputTokens int, duration time.Duration) {
	c.log().Info("llm call",
		"model", model,
		"input_tokens", inputTokens,
		"output_tokens", outputTokens,
		"duration_ms", duration.Milliseconds(),
	)
}

// RecordMemoryOp logs a memory operation result.
func (c *LogMetricsCollector) RecordMemoryOp(op string, duration time.Duration, err error) {
	c.log().Info("memory op",
		"op", op,
		"duration_ms", duration.Milliseconds(),
		"error", err != nil,
	)
}
