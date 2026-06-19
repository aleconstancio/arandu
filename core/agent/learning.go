package agent

import (
	"context"
	"time"
)

// LearningExecutor processes learning results in the background.
// Implementations should be non-blocking and idempotent.
// The context passed to Execute is detached from the request —
// learning should never be cancelled when the client disconnects.
type LearningExecutor interface {
	Execute(ctx context.Context, result LearningResult)
}

// LearningMetrics records learning pipeline telemetry.
type LearningMetrics interface {
	RecordEviction(evicted int, duration time.Duration)
	RecordConsolidation(consolidated int, duration time.Duration)
	RecordStanceExtraction(count int)
	RecordPersonaUpdate(count int)
}
