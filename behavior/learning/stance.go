package learning

import (
	"context"
	"time"

	"github.com/aleconstancio/arandu/v2/domain"
	"github.com/aleconstancio/arandu/v2/behavior/identity"
)

// extractStances derives StanceEvents from stance observations.
// Returns the number of stance events extracted.
func (e *DefaultLearningExecutor) extractStances(ctx context.Context, observations []domain.Observation) int {
	if e.stanceStore == nil {
		return 0
	}

	count := 0
	for _, obs := range observations {
		if obs.Kind != domain.ObsStance {
			continue
		}
		if obs.Content == "" {
			continue
		}

		event := identity.StanceEvent{
			Topic:        extractTopic(obs),
			Position:     obs.Content,
			Action:       identity.ActionAdd,
			EvidenceType: identity.EvidenceExplicitClaim,
			Confidence:   0.5,
			CreatedAt:    time.Now(),
		}

		// Extract channel ID from metadata if present
		if ch, ok := obs.Metadata["channel_id"]; ok {
			if s, ok := ch.(string); ok {
				event.ChannelID = s
			}
		}

		if err := e.stanceStore.Append(ctx, event); err != nil {
			e.log().Warn("learning: stance append failed", "error", err)
		} else {
			count++
		}
	}
	return count
}

// extractTopic derives a topic key from an observation.
func extractTopic(obs domain.Observation) string {
	if topic, ok := obs.Metadata["topic"]; ok {
		if s, ok := topic.(string); ok && s != "" {
			return s
		}
	}
	// Fallback: use first 50 chars of content as topic
	if len(obs.Content) > 50 {
		return obs.Content[:50]
	}
	return obs.Content
}
