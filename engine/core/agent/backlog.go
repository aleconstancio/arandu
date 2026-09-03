package agent

import (
	"github.com/aleconstancio/arandu/v2/engine/core/agent/backlog"
)

// BacklogStore persists failed turns for retry.
type BacklogStore = backlog.BacklogStore

// PendingTurn represents a failed turn queued for retry.
type PendingTurn = backlog.PendingTurn

// NoOpBacklogStore does nothing (in-memory only).
type NoOpBacklogStore = backlog.NoOpBacklogStore
