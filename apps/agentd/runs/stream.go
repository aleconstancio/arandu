package runs

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/urupedev/arandu/v2/behavior/run"
	"github.com/urupedev/arandu/v2/infra/httperror"
)

const (
	codeInvalidSequence = "INVALID_SEQUENCE"
	defaultEventLimit   = 100
	maxEventLimit       = 1000
)

// EventPage is the cursor response for GET /v1/runs/{id}/events.
type EventPage struct {
	RunID        string         `json:"run_id"`
	Events       []run.RunEvent `json:"events"`
	NextSequence int64          `json:"next_sequence"`
	HasMore      bool           `json:"has_more"`
}

// Events handles GET /v1/runs/{id}/events.
//
// SSE is the default representation. Send Accept: application/json (or
// format=json) to receive an EventPage cursor instead. SSE streams replay from
// after_sequence or Last-Event-ID, skip already-sent sequences and close when
// the client disconnects or the run reaches a terminal status.
func (h *Handler) Events(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := h.requireTenant(w, r)
	if !ok {
		return
	}
	runID, ok := h.requireRunID(w, r)
	if !ok {
		return
	}
	after, err := parseAfterSequence(r)
	if err != nil {
		httperror.SendErrorContext(r.Context(), w, codeInvalidSequence,
			"after_sequence and Last-Event-ID must be non-negative integers", http.StatusBadRequest)
		return
	}
	follow, err := parseFollow(r)
	if err != nil {
		httperror.SendErrorContext(r.Context(), w, codeValidation,
			"follow must be a boolean", http.StatusBadRequest)
		return
	}

	// Validate tenant and run before committing to an SSE response.
	if _, err := h.service.Get(r.Context(), tenantID, runID); err != nil {
		h.sendRunError(w, r, err)
		return
	}

	if wantsSSE(r) {
		h.streamEvents(w, r, tenantID, runID, after, follow)
		return
	}
	h.pageEvents(w, r, tenantID, runID, after)
}

func (h *Handler) pageEvents(w http.ResponseWriter, r *http.Request, tenantID, runID string, after int64) {
	limit, err := parseLimit(r)
	if err != nil {
		httperror.SendErrorContext(r.Context(), w, codeValidation,
			"limit must be between 1 and 1000", http.StatusBadRequest)
		return
	}

	events, err := h.service.Events(r.Context(), tenantID, runID, after)
	if err != nil {
		h.sendRunError(w, r, err)
		return
	}
	hasMore := len(events) > limit
	if hasMore {
		events = events[:limit]
	}
	if events == nil {
		events = []run.RunEvent{}
	}
	next := after
	if len(events) > 0 {
		next = events[len(events)-1].Sequence
	}
	writeJSON(w, http.StatusOK, EventPage{
		RunID:        runID,
		Events:       events,
		NextSequence: next,
		HasMore:      hasMore,
	})
}

func (h *Handler) streamEvents(
	w http.ResponseWriter,
	r *http.Request,
	tenantID, runID string,
	after int64,
	follow bool,
) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		httperror.SendErrorContext(r.Context(), w, codeInternal,
			"streaming unsupported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()

	last := after
	if _, err := h.replayEvents(r.Context(), w, tenantID, runID, &last); err != nil {
		return
	}
	flusher.Flush()

	if !follow {
		return
	}
	current, err := h.service.Get(r.Context(), tenantID, runID)
	if err != nil || current.Status.Terminal() {
		return
	}

	pollInterval := h.service.PollInterval()
	if pollInterval <= 0 {
		pollInterval = 250 * time.Millisecond
	}
	pollTicker := time.NewTicker(pollInterval)
	defer pollTicker.Stop()

	var heartbeat <-chan time.Time
	if interval := h.service.HeartbeatInterval(); interval > 0 {
		heartbeatTicker := time.NewTicker(interval)
		defer heartbeatTicker.Stop()
		heartbeat = heartbeatTicker.C
	}

	for {
		select {
		case <-r.Context().Done():
			return
		case <-heartbeat:
			if _, err := io.WriteString(w, ": heartbeat\n\n"); err != nil {
				return
			}
			flusher.Flush()
		case <-pollTicker.C:
			wrote, err := h.replayEvents(r.Context(), w, tenantID, runID, &last)
			if err != nil {
				if r.Context().Err() != nil {
					return
				}
				continue
			}
			if wrote {
				flusher.Flush()
			}

			current, err := h.service.Get(r.Context(), tenantID, runID)
			if err != nil {
				if r.Context().Err() != nil {
					return
				}
				continue
			}
			if current.Status.Terminal() {
				// Drain events that landed between the status change and this
				// status read, then close the stream.
				if wrote, _ := h.replayEvents(r.Context(), w, tenantID, runID, &last); wrote {
					flusher.Flush()
				}
				return
			}
		}
	}
}

func (h *Handler) replayEvents(
	ctx context.Context,
	w io.Writer,
	tenantID, runID string,
	last *int64,
) (bool, error) {
	events, err := h.service.Events(ctx, tenantID, runID, *last)
	if err != nil {
		return false, err
	}
	wrote := false
	for i := range events {
		event := events[i]
		if event.Sequence <= *last {
			continue
		}
		if err := writeRunEvent(w, &event); err != nil {
			return wrote, err
		}
		*last = event.Sequence
		wrote = true
	}
	return wrote, nil
}

func writeRunEvent(w io.Writer, event *run.RunEvent) error {
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("encode run event: %w", err)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "id: %d\n", event.Sequence)
	if event.Type != "" {
		fmt.Fprintf(&b, "event: %s\n", sseField(event.Type))
	}
	fmt.Fprintf(&b, "data: %s\n\n", data)
	_, err = io.WriteString(w, b.String())
	return err
}

func sseField(value string) string {
	value = strings.ReplaceAll(value, "\r", " ")
	return strings.ReplaceAll(value, "\n", " ")
}

func parseAfterSequence(r *http.Request) (int64, error) {
	rawValues := make([]string, 0, 2)
	if raw := strings.TrimSpace(r.URL.Query().Get("after_sequence")); raw != "" {
		rawValues = append(rawValues, raw)
	}
	if raw := strings.TrimSpace(r.Header.Get("Last-Event-ID")); raw != "" {
		rawValues = append(rawValues, raw)
	}

	var after int64
	for _, raw := range rawValues {
		value, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || value < 0 {
			return 0, fmt.Errorf("invalid sequence %q", raw)
		}
		if value > after {
			after = value
		}
	}
	return after, nil
}

func parseFollow(r *http.Request) (bool, error) {
	raw := strings.TrimSpace(r.URL.Query().Get("follow"))
	if raw == "" {
		return true, nil
	}
	return strconv.ParseBool(raw)
}

func parseLimit(r *http.Request) (int, error) {
	raw := strings.TrimSpace(r.URL.Query().Get("limit"))
	if raw == "" {
		return defaultEventLimit, nil
	}
	limit, err := strconv.Atoi(raw)
	if err != nil || limit < 1 || limit > maxEventLimit {
		return 0, fmt.Errorf("invalid event limit %q", raw)
	}
	return limit, nil
}

func wantsSSE(r *http.Request) bool {
	switch strings.ToLower(strings.TrimSpace(r.URL.Query().Get("format"))) {
	case "sse", "stream", "events":
		return true
	case "json", "cursor":
		return false
	}

	accept := strings.ToLower(r.Header.Get("Accept"))
	if accept == "" {
		return true
	}
	if strings.Contains(accept, "application/json") && !strings.Contains(accept, "text/event-stream") {
		return false
	}
	return true
}
