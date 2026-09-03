package prompt

import (
	"github.com/aleconstancio/arandu/v2/engine/core/prompt/dedup"
)

// Re-export dedup types for backward compatibility.
type Deduplicator = dedup.Deduplicator

const DefaultJaccardThreshold = dedup.DefaultJaccardThreshold

var NewDeduplicator = dedup.NewDeduplicator
