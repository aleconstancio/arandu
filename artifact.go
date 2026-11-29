package arandu

import "time"

// ArtifactStatus tracks the lifecycle of a versioned task artifact.
type ArtifactStatus string

// Artifact lifecycle states.
const (
	ArtifactDraft      ArtifactStatus = "draft"
	ArtifactVerified   ArtifactStatus = "verified"
	ArtifactApproved   ArtifactStatus = "approved"
	ArtifactRejected   ArtifactStatus = "rejected"
	ArtifactSuperseded ArtifactStatus = "superseded"
)

// ArtifactRef is a lightweight, provenance-carrying handle to a versioned artifact.
// Heavy artifact payloads live in run.Store / memory.EpistemicStore rather than
// inline inside graph checkpoint JSON.
type ArtifactRef struct {
	ID            string         `json:"id"`
	Name          string         `json:"name"`
	MediaType     string         `json:"media_type"`
	Version       int            `json:"version"`
	ContentSHA256 string         `json:"content_sha256"`
	SizeBytes     int64          `json:"size_bytes"`
	Trust         TrustLevel     `json:"trust"`
	Status        ArtifactStatus `json:"status"`
	SourceIDs     []string       `json:"source_ids,omitempty"`
	CreatedAt     time.Time      `json:"created_at"`
}
