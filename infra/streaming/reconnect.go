package streaming

import (
	"sync"
)

// ReconnectionHandler manages SSE reconnection with bounded event history
// for gap detection. It retains the most recent events so that a reconnecting
// client can request events since a given ID.
type ReconnectionHandler struct {
	lastEventID string
	history     []Event
	limit       int
	mu          sync.RWMutex
}

// NewReconnectionHandler creates a handler with the given history limit.
// If limit is <= 0, it defaults to 256.
func NewReconnectionHandler(limit int) *ReconnectionHandler {
	if limit <= 0 {
		limit = 256
	}
	return &ReconnectionHandler{
		history: make([]Event, 0, limit),
		limit:   limit,
	}
}

// Push appends an event to the history buffer, evicting the oldest if full.
// It also updates the lastEventID.
func (h *ReconnectionHandler) Push(event Event) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.history = append(h.history, event)
	if len(h.history) > h.limit {
		h.history = h.history[len(h.history)-h.limit:]
	}
	h.lastEventID = event.ID
}

// Since returns all events after the given eventID. If the eventID is not
// found in history (gap detected), it returns nil and true for the gap flag.
// If eventID is empty, all history is returned.
func (h *ReconnectionHandler) Since(eventID string) ([]Event, bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	if eventID == "" {
		out := make([]Event, len(h.history))
		copy(out, h.history)
		return out, false
	}

	for idx, event := range h.history {
		if event.ID == eventID {
			out := make([]Event, len(h.history[idx+1:]))
			copy(out, h.history[idx+1:])
			return out, false
		}
	}

	return nil, len(h.history) > 0
}

// LastEventID returns the most recent event ID.
func (h *ReconnectionHandler) LastEventID() string {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.lastEventID
}
