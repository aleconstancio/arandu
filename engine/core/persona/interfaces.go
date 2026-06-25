package persona

import "context"

// ResolvedPersona represents a resolved persona with all overlays applied.
// The SystemPrompt field holds the pre-built system prompt from identity
// and style components. BuildSystemPrompt returns it directly.
type ResolvedPersona struct {
	ID           string                 `json:"id"`
	Name         string                 `json:"name"`
	SystemPrompt string                 `json:"system_prompt"`
	Style        map[string]interface{} `json:"style,omitempty"`
}

// BuildSystemPrompt returns the pre-built system prompt for this persona.
func (rp *ResolvedPersona) BuildSystemPrompt() string {
	if rp == nil {
		return ""
	}
	return rp.SystemPrompt
}

// Resolver resolves a persona for a given context.
// Implementations should map the generic parameters to their internal
// resolution logic (e.g. channelID, intent, mode for minotaur).
type Resolver interface {
	Resolve(ctx context.Context, participantID string, context map[string]interface{}) (*ResolvedPersona, error)
}
