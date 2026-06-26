package talos

import (
	"context"
	"time"

	"github.com/aleconstancio/talos/behavior/session"
)

// persistConversationTurns adds user and assistant turns to the session store.
func (s *Server) persistConversationTurns(ctx context.Context, organizationID, sessionID, userMessage, assistantReply string) {
	if s.sessionStore == nil {
		return
	}

	// Add user turn
	_ = s.sessionStore.AddTurn(ctx, organizationID, sessionID, session.Turn{
		Role:      "user",
		Content:   userMessage,
		Timestamp: time.Now(),
	}, s.config.SessionMaxTurns)

	// Add assistant turn
	_ = s.sessionStore.AddTurn(ctx, organizationID, sessionID, session.Turn{
		Role:      "assistant",
		Content:   assistantReply,
		Timestamp: time.Now(),
	}, s.config.SessionMaxTurns)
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
