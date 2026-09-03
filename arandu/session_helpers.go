package arandu

import (
	"context"
	"net/http"
	"time"

	"github.com/aleconstancio/arandu/v2/behavior/session"
)

// persistConversationTurns adds user and assistant turns to the session store.
func (s *Server) persistConversationTurns(ctx context.Context, organizationID, sessionID, userMessage, assistantReply string) {
	if s.sessionStore == nil {
		return
	}

	// Add user turn
	if err := s.sessionStore.AddTurn(ctx, organizationID, sessionID, session.Turn{
		Role:      "user",
		Content:   userMessage,
		Timestamp: time.Now(),
	}, s.config.SessionMaxTurns); err != nil {
		s.logger.Warn("failed to persist user session turn", "error", err)
	}

	// Add assistant turn
	if err := s.sessionStore.AddTurn(ctx, organizationID, sessionID, session.Turn{
		Role:      "assistant",
		Content:   assistantReply,
		Timestamp: time.Now(),
	}, s.config.SessionMaxTurns); err != nil {
		s.logger.Warn("failed to persist assistant session turn", "error", err)
	}
}

// maybeCompact checks if the session should be compacted and triggers compaction.
func (s *Server) maybeCompact(ctx context.Context, sessionID string) {
	if s.config.Compactor == nil {
		return
	}
	shouldCompact, err := s.config.Compactor.ShouldCompact(ctx, sessionID)
	if err == nil && shouldCompact {
		_ = s.config.Compactor.Compact(ctx, sessionID)
	}
}

// writeSSEHeaders sets the standard SSE headers on the response writer.
func writeSSEHeaders(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
}
