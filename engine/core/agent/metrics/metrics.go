// Package metrics provides pipeline telemetry collection interfaces
// and default implementations.
package metrics

import "time"

// MetricsCollector records pipeline telemetry.
type MetricsCollector interface {
	RecordLLMCall(model string, inputTokens, outputTokens int, duration time.Duration)
	RecordStage(name string, duration time.Duration, err error)
	RecordTurn(turnID string, duration time.Duration, success bool)
}

// NoOpMetricsCollector discards all metrics.
type NoOpMetricsCollector struct{}

func (c *NoOpMetricsCollector) RecordLLMCall(_ string, _, _ int, _ time.Duration) {}
func (c *NoOpMetricsCollector) RecordStage(_ string, _ time.Duration, _ error)    {}
func (c *NoOpMetricsCollector) RecordTurn(_ string, _ time.Duration, _ bool)      {}

// LogMetricsCollector prints metrics to a logger function.
type LogMetricsCollector struct {
	Log func(string, ...any)
}

func (c *LogMetricsCollector) RecordLLMCall(model string, in, out int, d time.Duration) {
	c.Log("LLM call: model=%s in=%d out=%d duration=%v", model, in, out, d)
}

func (c *LogMetricsCollector) RecordStage(name string, d time.Duration, err error) {
	if err != nil {
		c.Log("Stage %s failed: %v (duration=%v)", name, err, d)
	} else {
		c.Log("Stage %s completed (duration=%v)", name, d)
	}
}

func (c *LogMetricsCollector) RecordTurn(turnID string, d time.Duration, ok bool) {
	c.Log("Turn %s: success=%v duration=%v", turnID, ok, d)
}
