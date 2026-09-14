package legal

import (
	"context"
	"time"

	"github.com/urupedev/arandu/v2/domain"
)

// LegalPersonaOverlay extends PersonaOverlay with law-specific traits.
type LegalPersonaOverlay struct {
	domain.PersonaOverlay
	PreferredTribunal string         `json:"preferred_tribunal,omitempty"`
	Specialization    []string       `json:"specialization,omitempty"`
	CitationStyle     string         `json:"citation_style,omitempty"`
	WritingPatterns   map[string]any `json:"writing_patterns,omitempty"`
}

// LegalPersonaMemory stores learned legal style preferences.
type LegalPersonaMemory struct {
	AttorneyID      string         `json:"attorney_id"`
	TenantID        string         `json:"tenant_id"`
	PreferredTone   string         `json:"preferred_tone"`
	CitationStyle   string         `json:"citation_style"`
	Specialization  []string       `json:"specialization"`
	WritingPatterns map[string]any `json:"writing_patterns"`
	Confidence      float64        `json:"confidence"`
	UpdatedAt       time.Time      `json:"updated_at"`
}

// LegalPersonaStore manages legal persona memory persistence.
type LegalPersonaStore interface {
	Get(ctx context.Context, attorneyID string) (*LegalPersonaMemory, error)
	Update(ctx context.Context, mem *LegalPersonaMemory) error
	List(ctx context.Context, tenantID string) ([]LegalPersonaMemory, error)
}
