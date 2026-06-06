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

// LearningMetrics tracks learning system operations.
type LearningMetrics interface {
	RecordConsolidation(units int, duration time.Duration)
	RecordEviction(units int, duration time.Duration)
	RecordStanceExtraction(events int)
	RecordPersonaUpdate(updates int)
	RecordRecall(results int, duration time.Duration)
}

// NoopLearningMetrics is a default no-op implementation.
type NoopLearningMetrics struct{}

func (NoopLearningMetrics) RecordConsolidation(int, time.Duration)  {}
func (NoopLearningMetrics) RecordEviction(int, time.Duration)       {}
func (NoopLearningMetrics) RecordStanceExtraction(int)              {}
func (NoopLearningMetrics) RecordPersonaUpdate(int)                 {}
func (NoopLearningMetrics) RecordRecall(int, time.Duration)         {}

var _ LearningMetrics = NoopLearningMetrics{}
