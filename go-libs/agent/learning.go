package agent

import "context"

// LearningExecutor processes learning results in the background.
// Implementations should be non-blocking and idempotent.
// The context passed to Execute is detached from the request —
// learning should never be cancelled when the client disconnects.
type LearningExecutor interface {
	Execute(ctx context.Context, result LearningResult)
}

// RecallFunc retrieves relevant memories for a channel and query.
// Returns string summaries of recalled memories.
// Nil-safe: if not set, recall is skipped.
type RecallFunc func(ctx context.Context, channelID, query string, limit int) ([]string, error)
