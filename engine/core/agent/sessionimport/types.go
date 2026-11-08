package sessionimport

import (
	"context"
	"time"
)

// Provider identifies a configured provider instance. It is preserved verbatim
// in import provenance and is never inferred from a session payload.
type Provider string

// Role is the neutral role of one transcript turn.
type Role string

const (
	// RoleUser is a human or product message.
	RoleUser Role = "user"
	// RoleAssistant is a model response.
	RoleAssistant Role = "assistant"
	// RoleSystem is system or harness output.
	RoleSystem Role = "system"
	// RoleTool is tool output.
	RoleTool Role = "tool"
)

// Valid reports whether the role is part of the neutral contract.
func (r Role) Valid() bool {
	switch r {
	case RoleUser, RoleAssistant, RoleSystem, RoleTool:
		return true
	default:
		return false
	}
}

// Turn is one provider-neutral transcript entry. Metadata carries optional
// provider event labels; it must not contain provider-private payloads.
type Turn struct {
	Role      Role              `json:"role"`
	Content   string            `json:"content"`
	Timestamp time.Time         `json:"timestamp,omitempty"`
	Metadata  map[string]string `json:"metadata,omitempty"`
}

// ProviderSession is a provider session projected onto Arandu's neutral shape.
// Provider and ID are the provider-native identities and are preserved
// unchanged through scan, import and conflict detection.
type ProviderSession struct {
	Provider  Provider          `json:"provider"`
	ID        string            `json:"id"`
	Title     string            `json:"title,omitempty"`
	CWD       string            `json:"cwd,omitempty"`
	Model     string            `json:"model,omitempty"`
	CreatedAt time.Time         `json:"created_at,omitempty"`
	UpdatedAt time.Time         `json:"updated_at,omitempty"`
	Turns     []Turn            `json:"turns"`
	Metadata  map[string]string `json:"metadata,omitempty"`
}

// ScanRequest filters a provider session scan. TenantID is optional and only
// meaningful for sources that expose tenant-scoped catalogs. An empty Provider
// scans every registered source. A zero Limit returns all matches.
type ScanRequest struct {
	TenantID string    `json:"tenant_id,omitempty"`
	Provider Provider  `json:"provider,omitempty"`
	CWD      string    `json:"cwd,omitempty"`
	Since    time.Time `json:"since,omitempty"`
	Limit    int       `json:"limit,omitempty"`
}

// ScanResult lists matching provider sessions in deterministic order.
type ScanResult struct {
	Sessions []ProviderSession `json:"sessions"`
}

// LoadRequest identifies one provider session. Sources that do not use tenant
// scoping may ignore TenantID; the importer still keys its ledger by tenant.
type LoadRequest struct {
	TenantID  string
	Provider  Provider
	SessionID string
}

// ImportRequest asks the importer to persist one provider session for a tenant.
// Replace permits overwriting a previously imported session when its content
// changed; without it, changed content is a conflict.
type ImportRequest struct {
	TenantID  string   `json:"tenant_id"`
	Provider  Provider `json:"provider"`
	SessionID string   `json:"session_id"`
	Replace   bool     `json:"replace,omitempty"`
}

// ImportResult reports the Arandu session and provenance run that represent an
// imported provider session.
type ImportResult struct {
	Provider          Provider  `json:"provider"`
	ProviderSessionID string    `json:"provider_session_id"`
	SessionID         string    `json:"session_id"` // Arandu session receiving the import
	RunID             string    `json:"run_id,omitempty"`
	Fingerprint       string    `json:"fingerprint"`
	Created           bool      `json:"created"`
	Replaced          bool      `json:"replaced"`
	ImportedAt        time.Time `json:"imported_at"`
}

// Source is one provider's read-only session catalog.
type Source interface {
	// Scan lists sessions matching req. Sources must return neutral sessions
	// with their own Provider and provider-native ID set.
	Scan(ctx context.Context, req ScanRequest) (ScanResult, error)
	// Load returns one session by provider-native ID or ErrSessionNotFound.
	Load(ctx context.Context, req LoadRequest) (ProviderSession, error)
}

// Importer discovers provider sessions and imports them into Arandu.
type Importer interface {
	Scan(ctx context.Context, req ScanRequest) (ScanResult, error)
	Import(ctx context.Context, req ImportRequest) (ImportResult, error)
}
