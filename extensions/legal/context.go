package legal

import "context"

type legalContextKey struct{}

// LegalContext carries legal-domain metadata through the pipeline.
// It is injected via ContextWithLegal and extracted via LegalFromContext.
type LegalContext struct {
	TenantID       string         `json:"tenant_id"`
	ItemID         string         `json:"item_id"`
	OrganizationID string         `json:"organization_id"`
	Jurisdiction   string         `json:"jurisdiction,omitempty"`   // e.g., "TJSP", "TRT-2G"
	ProcessNumber  string         `json:"process_number,omitempty"` // e.g., "0001234-56.2024.8.26.0001"
	PublicacaoText string         `json:"publicacao_text,omitempty"`
	TipoAto        string         `json:"tipo_ato,omitempty"` // e.g., "CITACAO", "INTIMACAO"
	PublicacaoData map[string]any `json:"publicacao_data,omitempty"`
	PrazoData      map[string]any `json:"prazo_data,omitempty"`
	DraftContent   string         `json:"draft_content,omitempty"`
	Artifacts      []ArtifactRef  `json:"artifacts,omitempty"`
}

// ArtifactRef references a document artifact in the dossier.
type ArtifactRef struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Tokens int    `json:"tokens,omitempty"`
}

// ContextWithLegal attaches a LegalContext to a context.
func ContextWithLegal(ctx context.Context, lc *LegalContext) context.Context {
	return context.WithValue(ctx, legalContextKey{}, lc)
}

// LegalFromContext extracts the LegalContext from a context.
// Returns nil, false if no legal context is present.
func LegalFromContext(ctx context.Context) (*LegalContext, bool) {
	lc, ok := ctx.Value(legalContextKey{}).(*LegalContext)
	return lc, ok
}

// MustLegalFromContext extracts the LegalContext or panics.
// Use only in contexts where LegalContext is guaranteed to be present.
func MustLegalFromContext(ctx context.Context) *LegalContext {
	lc, ok := LegalFromContext(ctx)
	if !ok || lc == nil {
		panic("legal: LegalContext not found in context")
	}
	return lc
}
