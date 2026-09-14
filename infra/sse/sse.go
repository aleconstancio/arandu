package sse

import (
	"fmt"
	"sync"
	"time"
)

// Event is a single SSE event. Data is the decoded JSON payload.
type Event struct {
	ID   string
	Type string
	Data any
	Seq  int
}

type clientEntry struct {
	ch   chan Event
	done chan struct{}
}

// SSEBroker is a generic server-sent events hub. It manages per-organization client
// subscriptions, broadcasts events with organization-scoped monotonic sequence numbers,
// retains a sliding history for replay on reconnection, and optionally sends
// heartbeats. All methods are safe for concurrent use.
type SSEBroker struct {
	clients                   map[string]map[chan Event]*clientEntry
	history                   map[string][]Event
	seqs                      map[string]int
	historyLimit              int
	heartbeatEvery            time.Duration
	maxClientsPerOrganization int
	maxTotalClients           int
	mu                        sync.RWMutex
}

// SSEBrokerOption configures an SSEBroker.
type SSEBrokerOption func(*SSEBroker)

// WithHistoryLimit sets the maximum number of events retained per organization for
// replay. Default is 256.
func WithHistoryLimit(n int) SSEBrokerOption {
	return func(b *SSEBroker) { b.historyLimit = n }
}

// WithHeartbeat sets the interval at which the broker sends keepalive comment
// lines. Pass 0 to disable heartbeats. Default is 25s.
func WithHeartbeat(d time.Duration) SSEBrokerOption {
	return func(b *SSEBroker) { b.heartbeatEvery = d }
}

// WithMaxClientsPerOrganization limits concurrent subscribers per organization. Default is 50.
func WithMaxClientsPerOrganization(n int) SSEBrokerOption {
	return func(b *SSEBroker) { b.maxClientsPerOrganization = n }
}

// WithMaxTotalClients limits concurrent subscribers across all organizations. Default is 10000.
func WithMaxTotalClients(n int) SSEBrokerOption {
	return func(b *SSEBroker) { b.maxTotalClients = n }
}

// NewSSEBroker creates a broker with default settings.
func NewSSEBroker(opts ...SSEBrokerOption) *SSEBroker {
	b := &SSEBroker{
		clients:                   make(map[string]map[chan Event]*clientEntry),
		history:                   make(map[string][]Event),
		seqs:                      make(map[string]int),
		historyLimit:              256,
		heartbeatEvery:            25 * time.Second,
		maxClientsPerOrganization: 50,
		maxTotalClients:           10000,
	}
	for _, opt := range opts {
		opt(b)
	}
	return b
}

// Subscribe registers a client channel for the given organization. If lastEventID is
// non-empty, the broker replays any events after that ID from its history.
// Returns the message channel, a done channel (closed on unsubscribe), replayed
// events, whether a sequence gap was detected (true when lastEventID was not
// found in history), and any error (connection limits exceeded).
func (b *SSEBroker) Subscribe(organizationID, lastEventID string) (chan Event, chan struct{}, []Event, bool, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if _, ok := b.clients[organizationID]; !ok {
		b.clients[organizationID] = make(map[chan Event]*clientEntry)
	}

	if len(b.clients[organizationID]) >= b.maxClientsPerOrganization {
		return nil, nil, nil, false, fmt.Errorf("organization connection limit reached")
	}

	totalClients := 0
	for _, tc := range b.clients {
		totalClients += len(tc)
	}
	if totalClients >= b.maxTotalClients {
		return nil, nil, nil, false, fmt.Errorf("global connection limit reached")
	}

	replayedEvents, replayGap := b.replayAfterLocked(organizationID, lastEventID)
	ch := make(chan Event, 32)
	done := make(chan struct{})
	b.clients[organizationID][ch] = &clientEntry{ch: ch, done: done}
	return ch, done, replayedEvents, replayGap, nil
}

// Unsubscribe removes a client channel and closes its done signal.
func (b *SSEBroker) Unsubscribe(organizationID string, ch chan Event) {
	b.mu.Lock()
	defer b.mu.Unlock()

	organizationClients, ok := b.clients[organizationID]
	if !ok {
		return
	}

	entry, ok := organizationClients[ch]
	if !ok {
		return
	}

	delete(organizationClients, ch)
	close(entry.done)

	if len(organizationClients) == 0 {
		delete(b.clients, organizationID)
	}
}

// Broadcast sends eventType with the given data to all subscribers of organizationID.
// The event is stamped with a organization-scoped monotonic sequence number and appended
// to the history ring for future replays. Non-blocking sends are used; clients
// with full buffers are considered stale and unsubscribed.
func (b *SSEBroker) Broadcast(organizationID, eventType string, data any) Event {
	return b.broadcast(organizationID, eventType, func(_ int) any { return data })
}

// broadcast is the core dispatch. It increments the organization sequence, builds the
// Event, appends to history, and fans out to all subscriber channels.
func (b *SSEBroker) broadcast(organizationID, eventType string, dataFactory func(seq int) any) Event {
	b.mu.Lock()
	b.seqs[organizationID]++
	organizationSeq := b.seqs[organizationID]

	event := Event{
		ID:   fmt.Sprintf("ev_%s_%d", organizationID, organizationSeq),
		Type: eventType,
		Seq:  organizationSeq,
	}
	event.Data = dataFactory(organizationSeq)

	if _, ok := b.clients[organizationID]; !ok {
		b.clients[organizationID] = make(map[chan Event]*clientEntry)
	}

	type sendTarget struct {
		ch   chan Event
		done chan struct{}
	}
	targets := make([]sendTarget, 0, len(b.clients[organizationID]))
	for ch, entry := range b.clients[organizationID] {
		targets = append(targets, sendTarget{ch: ch, done: entry.done})
	}

	b.history[organizationID] = append(b.history[organizationID], event)
	if len(b.history[organizationID]) > b.historyLimit {
		b.history[organizationID] = b.history[organizationID][len(b.history[organizationID])-b.historyLimit:]
	}
	b.mu.Unlock()

	var stale []chan Event
	for _, t := range targets {
		select {
		case <-t.done:
			stale = append(stale, t.ch)
		case t.ch <- event:
		default:
			stale = append(stale, t.ch)
		}
	}

	for _, ch := range stale {
		b.Unsubscribe(organizationID, ch)
	}

	return event
}

// replayAfterLocked returns all events in history after lastEventID.
// Returns replayGap=true if lastEventID was not found (history was pruned).
// Must be called with b.mu held.
func (b *SSEBroker) replayAfterLocked(organizationID, lastEventID string) ([]Event, bool) {
	if lastEventID == "" {
		return nil, false
	}

	history := b.history[organizationID]
	for idx, event := range history {
		if event.ID == lastEventID {
			replayed := make([]Event, len(history[idx+1:]))
			copy(replayed, history[idx+1:])
			return replayed, false
		}
	}

	return nil, len(history) > 0
}

// ClientCount returns the total number of connected subscribers across all organizations.
func (b *SSEBroker) ClientCount() int {
	b.mu.RLock()
	defer b.mu.RUnlock()

	total := 0
	for _, organizationClients := range b.clients {
		total += len(organizationClients)
	}
	return total
}
