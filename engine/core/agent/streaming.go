package agent

import (
	"github.com/aleconstancio/arandu/v2/engine/core/agent/streaming"
)

// StageEventType describes the kind of stage event.
type StageEventType = streaming.StageEventType

const (
	StageEventStarted   = streaming.StageEventStarted
	StageEventCompleted = streaming.StageEventCompleted
	StageEventFailed    = streaming.StageEventFailed
)

// StageEvent is a progress event emitted during pipeline execution.
type StageEvent = streaming.StageEvent

// StageEmitter receives stage lifecycle events.
type StageEmitter = streaming.StageEmitter

// StageEmitterFunc is a convenience adapter.
type StageEmitterFunc = streaming.StageEmitterFunc

// TeeEmitter fans out events to multiple emitters.
type TeeEmitter = streaming.TeeEmitter

// ChannelEmitter sends events to a channel. Non-blocking — drops events if full.
type ChannelEmitter = streaming.ChannelEmitter

// NewChannelEmitter creates a new ChannelEmitter with the given buffer size.
func NewChannelEmitter(bufferSize int) *ChannelEmitter {
	return streaming.NewChannelEmitter(bufferSize)
}
