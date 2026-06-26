// Package context provides backward compatibility for the renamed prompt package.
// Deprecated: Use github.com/aleconstancio/talos/engine/core/prompt instead.
package context

import (
	"github.com/aleconstancio/talos/engine/core/persona"
	"github.com/aleconstancio/talos/engine/core/prompt"
	personaimpl "github.com/aleconstancio/talos/behavior/persona"
)

// Re-export types from the prompt package for backward compatibility.
type AssembledContext = prompt.AssembledContext

// Re-export types from the persona package for backward compatibility.
type ResolvedPersona = persona.ResolvedPersona

// Re-export types from the behavior/persona package for backward compatibility.
type CoreIdentityProfile = personaimpl.CoreIdentityProfile
type PersonaOverlay = personaimpl.PersonaOverlay
type AdaptivePersonaMemory = personaimpl.AdaptivePersonaMemory
