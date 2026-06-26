package persona

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"
)

// CoreIdentityProfile defines the top-level identity family for a bot.
type CoreIdentityProfile struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	DisplayName    string    `json:"display_name"`
	AvatarURL      string    `json:"avatar_url"`
	Description    string    `json:"description"`
	IdentityPrompt string    `json:"identity_prompt"`
	CoreValues     []string  `json:"core_values"`
	IsEnabled      bool      `json:"is_enabled"`
	IsDefault      bool      `json:"is_default"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// PersonaOverlay defines a style/posture module attached to a core identity.
type PersonaOverlay struct {
	ID             string             `json:"id"`
	IdentityID     string             `json:"identity_id"`
	Name           string             `json:"name"`
	Description    string             `json:"description"`
	StylePrompt    string             `json:"style_prompt"`
	Traits         map[string]float64 `json:"traits"`
	AllowedIntents []string           `json:"allowed_intents"`
	IsEnabled      bool               `json:"is_enabled"`
	IsDefault      bool               `json:"is_default"`
	SortOrder      int                `json:"sort_order"`
	CreatedAt      time.Time          `json:"created_at"`
	UpdatedAt      time.Time          `json:"updated_at"`
}

// ResolvedPersona represents a resolved persona with all overlays applied.
type ResolvedPersona struct {
	ID           string                 `json:"id"`
	Name         string                 `json:"name"`
	SystemPrompt string                 `json:"system_prompt"`
	Identity     CoreIdentityProfile    `json:"identity"`
	Overlays     []PersonaOverlay       `json:"overlays"`
	AdaptiveStyle map[string]any        `json:"adaptive_style,omitempty"`
	Locale       string                 `json:"locale,omitempty"`
}

// BuildSystemPrompt returns the pre-built system prompt for this persona.
// If SystemPrompt is empty, it builds the prompt from identity and overlays.
func (rp *ResolvedPersona) BuildSystemPrompt() string {
	if rp == nil {
		return ""
	}
	if rp.SystemPrompt != "" {
		return rp.SystemPrompt
	}
	// Build from identity and overlays
	var sb strings.Builder
	if rp.Identity.IdentityPrompt != "" {
		sb.WriteString(rp.Identity.IdentityPrompt)
		sb.WriteString("\n\n")
	}
	for i, overlay := range rp.Overlays {
		if i == 0 {
			sb.WriteString("STYLE GUIDELINE: ")
		} else {
			sb.WriteString("\n\nSTYLE MODULATOR: ")
		}
		sb.WriteString(overlay.StylePrompt)
	}
	if len(rp.AdaptiveStyle) > 0 {
		sb.WriteString("\n\nADAPTIVE ADJUSTMENT:\n")
		keys := make([]string, 0, len(rp.AdaptiveStyle))
		for key := range rp.AdaptiveStyle {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			sb.WriteString(fmt.Sprintf("- %s: %v\n", key, rp.AdaptiveStyle[key]))
		}
	}
	return strings.TrimSpace(sb.String())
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
