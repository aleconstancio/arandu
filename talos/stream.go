package talos

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/aleconstancio/talos/engine/core/gateway"
	"github.com/aleconstancio/talos/behavior/session"
)

// handleStream processes a streaming request via SSE.
// It reads the session ID from the URL path, sets SSE headers, runs the agent
// pipeline, and streams LLM-generated chunks as Server-Sent Events.
func (s *Server) handleStream(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("id")
	if sessionID == "" {
		writeError(w, NewBadRequestError("missing session id"))
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, NewInternalError("streaming not supported"))
		return
	}

	s.writeSSE(w, flusher, "connected", map[string]string{"session_id": sessionID})

	organizationID := DefaultOrganizationID
	sesh, err := s.sessionStore.Get(r.Context(), organizationID, sessionID)
	if err != nil {
		s.writeSSE(w, flusher, "error", map[string]string{"message": "session not found"})
		return
	}

	lastUserMsg := lastUserMessage(sesh)
	if lastUserMsg == "" {
		s.writeSSE(w, flusher, "error", map[string]string{"message": "no user message in session"})
		return
	}

	s.streamAgentResponse(r.Context(), w, flusher, sessionID, organizationID, lastUserMsg)
}

func (s *Server) streamAgentResponse(ctx context.Context, w http.ResponseWriter, flusher http.Flusher, sessionID, organizationID, message string) {
	streamCfg := gateway.StreamConfig{
		SystemPrompt: "",
		UserPrompt:   message,
		MaxRounds:    10,
	}

	events := s.gw.ExecuteWithToolsStream(ctx, nil, streamCfg)

	for event := range events {
		switch event.Type {
		case gateway.StreamEventTextDelta:
			payload, _ := event.Payload.(gateway.TextDeltaPayload)
			s.writeSSE(w, flusher, "chunk", map[string]string{"content": payload.Text})

		case gateway.StreamEventDone:
			payload, _ := event.Payload.(gateway.DonePayload)
			_ = s.sessionStore.AddTurn(ctx, organizationID, sessionID, session.Turn{
				Role:      "user",
				Content:   message,
				Timestamp: time.Now(),
			}, s.config.SessionMaxTurns)
			_ = s.sessionStore.AddTurn(ctx, organizationID, sessionID, session.Turn{
				Role:      "assistant",
				Content:   payload.Text,
				Timestamp: time.Now(),
			}, s.config.SessionMaxTurns)

			s.writeSSE(w, flusher, "done", map[string]string{
				"session_id": sessionID,
				"text":       payload.Text,
			})

		case gateway.StreamEventError:
			payload, _ := event.Payload.(gateway.ErrorPayload)
			s.writeSSE(w, flusher, "error", map[string]string{"message": payload.Message})

		case gateway.StreamEventToolCallStart:
			s.writeSSE(w, flusher, "tool_call_start", event.Payload)

		case gateway.StreamEventToolCallDelta:
			s.writeSSE(w, flusher, "tool_call_delta", event.Payload)

		case gateway.StreamEventToolCallEnd:
			s.writeSSE(w, flusher, "tool_call_end", event.Payload)

		case gateway.StreamEventToolResult:
			s.writeSSE(w, flusher, "tool_result", event.Payload)
		}
	}
}

func (s *Server) writeSSE(w http.ResponseWriter, flusher http.Flusher, eventType string, data any) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		jsonData = []byte(fmt.Sprintf(`{"error":"%s"}`, err.Error()))
	}
	fmt.Fprintf(w, "event: %s\ndata: %s\n\n", eventType, jsonData)
	flusher.Flush()
}

func lastUserMessage(sesh *session.Session) string {
	for i := len(sesh.Turns) - 1; i >= 0; i-- {
		if sesh.Turns[i].Role == "user" {
			return sesh.Turns[i].Content
		}
	}
	return ""
}
