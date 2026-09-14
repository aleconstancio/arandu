package prompt

import (
	"github.com/urupedev/arandu/v2/engine/core/prompt/grounding"
)

// Re-export grounding types for backward compatibility.
type GroundingValidator = grounding.GroundingValidator

var NewGroundingValidator = grounding.NewGroundingValidator
