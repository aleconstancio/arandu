package prompt

import (
	"github.com/aleconstancio/arandu/v2/engine/core/prompt/budget"
)

// Re-export budget types for backward compatibility.
type AllocateResult = budget.AllocateResult

var Allocate = budget.Allocate
