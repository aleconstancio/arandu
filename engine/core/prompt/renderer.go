package prompt

import (
	"github.com/urupedev/arandu/v2/engine/core/prompt/rendering"
)

// Re-export rendering types for backward compatibility.
type XMLRenderer = rendering.XMLRenderer

func sanitizeTag(name string) string { return rendering.SanitizeTag(name) }
