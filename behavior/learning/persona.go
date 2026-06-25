package learning

import (
	"context"
	"time"

	"github.com/aleconstancio/talos/engine/memory"
	"github.com/aleconstancio/talos/behavior/minotaur"
)

// adaptPersona updates persona memory from persona adjustment observations.
// Returns the number of persona updates performed.
func (e *DefaultLearningExecutor) adaptPersona(ctx context.Context, observations []memory.Observation) int {
	if e.personaStore == nil {
		return 0
	}

	count := 0
	for _, obs := range observations {
		if obs.Kind != memory.ObsFeedback {
			continue
		}
		if obs.Content == "" {
			continue
		}

		mem := minotaur.AdaptivePersonaMemory{
			AdaptiveStyle: obs.Metadata,
			Confidence:    0.5,
			Source:        "learning",
			UpdatedAt:     time.Now(),
		}

		// Extract channel and identity IDs from metadata
		if ch, ok := obs.Metadata["channel_id"]; ok {
			if s, ok := ch.(string); ok {
				mem.ChannelID = s
			}
		}
		if id, ok := obs.Metadata["identity_id"]; ok {
			if s, ok := id.(string); ok {
				mem.IdentityID = s
			}
		}
		if pid, ok := obs.Metadata["persona_id"]; ok {
			if s, ok := pid.(string); ok {
				mem.PersonaID = s
			}
		}

		if err := e.personaStore.Update(ctx, mem); err != nil {
			e.log().Warn("learning: persona update failed", "error", err)
		} else {
			count++
		}
	}
	return count
}
