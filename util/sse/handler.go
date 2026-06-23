package sse

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

// ServeStream is an HTTP handler that streams SSE events for the given organizationID
// to a connected client. It sets standard SSE headers, subscribes via the broker,
// replays any catch-up events, sends heartbeats, and cleans up on disconnect.
//
// Usage:
//
//	broker := sse.NewSSEBroker()
//	http.HandleFunc("/api/v1/realtime/stream", func(w http.ResponseWriter, r *http.Request) {
//	    organizationID := extractOrganizationFromContext(r.Context())
//	    sse.ServeStream(broker, w, r, organizationID)
//	})
func ServeStream(broker *SSEBroker, w http.ResponseWriter, r *http.Request, organizationID string) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	flusher.Flush()

	messageChan, doneChan, replayedEvents, replayGap, err := broker.Subscribe(organizationID, r.Header.Get("Last-Event-ID"))
	if err != nil {
		slog.Error("sse subscribe failed", "organization_id", organizationID, "error", err)
		http.Error(w, "Service Unavailable", http.StatusServiceUnavailable)
		return
	}
	defer broker.Unsubscribe(organizationID, messageChan)

	for _, event := range replayedEvents {
		if err := writeEvent(w, event); err != nil {
			return
		}
		flusher.Flush()
	}

	if replayGap {
		gapEvent := Event{
			Type: "SYNC_GAP",
			Data: map[string]string{"reason": "last_event_id_not_replayable"},
			Seq:  -1,
		}
		if err := writeEvent(w, gapEvent); err != nil {
			return
		}
		flusher.Flush()
	}

	heartbeatTicker := time.NewTicker(broker.heartbeatEvery)
	defer heartbeatTicker.Stop()

	for {
		select {
		case msg, ok := <-messageChan:
			if !ok {
				return
			}
			if err := writeEvent(w, msg); err != nil {
				return
			}
			flusher.Flush()
		case <-doneChan:
			return
		case <-heartbeatTicker.C:
			if _, err := fmt.Fprint(w, ": heartbeat\n\n"); err != nil {
				return
			}
			flusher.Flush()
		case <-r.Context().Done():
			return
		}
	}
}

// writeEvent serializes an Event to SSE wire format and writes it to w.
func writeEvent(w http.ResponseWriter, event Event) error {
	data, err := json.Marshal(event.Data)
	if err != nil {
		return err
	}

	if event.ID != "" {
		if _, err := fmt.Fprintf(w, "id: %s\n", event.ID); err != nil {
			return err
		}
	}

	if event.Type != "" {
		if _, err := fmt.Fprintf(w, "event: %s\n", event.Type); err != nil {
			return err
		}
	}

	_, err = fmt.Fprintf(w, "data: %s\n\n", data)
	return err
}
