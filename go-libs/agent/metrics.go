package agent

import "time"

type MetricsCollector interface {
	RecordStage(stage string, duration time.Duration)
	RecordTurn(duration time.Duration, err error)
	RecordLLMCall(model string, inputTokens, outputTokens int, duration time.Duration)
	RecordMemoryOp(op string, duration time.Duration, err error)
}

type NoopMetricsCollector struct{}

func (NoopMetricsCollector) RecordStage(string, time.Duration)            {}
func (NoopMetricsCollector) RecordTurn(time.Duration, error)               {}
func (NoopMetricsCollector) RecordLLMCall(string, int, int, time.Duration) {}
func (NoopMetricsCollector) RecordMemoryOp(string, time.Duration, error)   {}

var _ MetricsCollector = NoopMetricsCollector{}
