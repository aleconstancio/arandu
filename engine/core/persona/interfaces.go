package persona

import "context"

// ResolvedPersona represents a resolved persona with all overlays applied.
// The SystemPrompt field holds the pre-built system prompt from identity
// and style components. BuildSystemPrompt returns it directly.
type ResolvedPersona struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	SystemPrompt string `json:"system_prompt"`
}

// BuildSystemPrompt returns the pre-built system prompt for this persona.
func (rp *ResolvedPersona) BuildSystemPrompt() string {
	if rp == nil {
		return ""
	}
	return rp.SystemPrompt
}

// ResolveContext contains the context parameters for persona resolution.
type ResolveContext struct {
	ChannelID string `json:"channel_id"`
	Intent    string `json:"intent"`
	Mode      string `json:"mode"`
}

// Resolver resolves a persona for a given context.
type Resolver interface {
	Resolve(ctx context.Context, participantID string, rctx ResolveContext) (*ResolvedPersona, error)
}
