package arandu

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/urupedev/arandu/v2/behavior/session"
	"github.com/urupedev/arandu/v2/domain"
	"github.com/urupedev/arandu/v2/engine/core/gateway"
)

// handleStream processes a streaming request via SSE.
// It reads the session ID from the URL path, sets SSE headers, runs the agent
// pipeline, and streams LLM-generated chunks as Server-Sent Events.
func (s *Server) handleStream(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("id")
	if sessionID == "" {
		writeError(w, r, NewBadRequestError("missing session id"))
		return
	}

	writeSSEHeaders(w)

	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, r, NewInternalError("streaming not supported"))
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

	s.streamAgentResponse(r.Context(), w, flusher, sessionID, organizationID, lastUserMsg, sesh)
}

func (s *Server) streamAgentResponse(ctx context.Context, w http.ResponseWriter, flusher http.Flusher, sessionID, organizationID, message string, sesh *session.Session) {
	// Build message history from session (already fetched by caller)
	var history []domain.Message
	if sesh != nil && len(sesh.Turns) > 0 {
		for _, turn := range sesh.Turns {
			history = append(history, domain.Message{
				Role:    turn.Role,
				Content: turn.Content,
			})
		}
	}

	message, history, err := s.anonymizeStream(ctx, message, history)
	if err != nil {
		s.logger.Error("compliance redaction failed", "error", err)
		s.writeSSE(w, flusher, "error", map[string]string{"message": "compliance redaction failed"})
		return
	}

	streamCfg := gateway.StreamConfig{
		SystemPrompt: "",
		UserPrompt:   message,
		MaxRounds:    10,
		History:      history,
	}

	events := s.gw.ExecuteWithToolsStream(ctx, nil, streamCfg)

	for event := range events {
		switch event.Type {
		case gateway.StreamEventTextDelta:
			payload, _ := event.Payload.(gateway.TextDeltaPayload)
			s.writeSSE(w, flusher, "chunk", map[string]string{"content": payload.Text})

		case gateway.StreamEventDone:
			payload, _ := event.Payload.(gateway.DonePayload)
			s.persistConversationTurns(ctx, organizationID, sessionID, message, payload.Text)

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

// anonymizeStream redacts PII from the outbound streaming prompt and history.
// It returns the inputs unchanged when compliance is disabled.
func (s *Server) anonymizeStream(ctx context.Context, message string, history []domain.Message) (string, []domain.Message, error) {
	anonymizer := s.effectiveAnonymizer()
	if anonymizer == nil {
		return message, history, nil
	}

	redacted, err := anonymizer.Anonymize(ctx, message)
	if err != nil {
		return "", nil, fmt.Errorf("anonymize stream prompt: %w", err)
	}
	if len(history) == 0 {
		return redacted, history, nil
	}

	redactedHistory := make([]domain.Message, len(history))
	for i, msg := range history {
		text, ok := msg.Content.(string)
		if !ok {
			return "", nil, fmt.Errorf("anonymize stream history[%d]: unsupported content type %T", i, msg.Content)
		}
		content, err := anonymizer.Anonymize(ctx, text)
		if err != nil {
			return "", nil, fmt.Errorf("anonymize stream history[%d]: %w", i, err)
		}
		redactedHistory[i] = domain.Message{Role: msg.Role, Content: content}
	}
	return redacted, redactedHistory, nil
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
