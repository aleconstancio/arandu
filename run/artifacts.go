package run

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"time"

	"github.com/aleconstancio/probat"
)

// Artifact is a versioned, provenance-carrying task deliverable or input document
// stored in a run's ledger (never inline inside checkpoint state JSON).
type Artifact struct {
	ID            string                `json:"id"`
	RunID         string                `json:"run_id"`
	TenantID      string                `json:"tenant_id"`
	Name          string                `json:"name"`
	MediaType     string                `json:"media_type"`
	Version       int                   `json:"version"`
	ContentSHA256 string                `json:"content_sha256"`
	SizeBytes     int64                 `json:"size_bytes"`
	Body          []byte                `json:"body,omitempty"`
	URI           string                `json:"uri,omitempty"`
	Trust         probat.TrustLevel     `json:"trust"`
	Status        probat.ArtifactStatus `json:"status"`
	SourceIDs     []string              `json:"source_ids,omitempty"`
	CreatedBy     string                `json:"created_by,omitempty"`
	CreatedAt     time.Time             `json:"created_at"`
}

// Ref returns the lightweight probat.ArtifactRef handle for checkpoint/prompt metadata.
func (a Artifact) Ref() probat.ArtifactRef {
	return probat.ArtifactRef{
		ID:            a.ID,
		Name:          a.Name,
		MediaType:     a.MediaType,
		Version:       a.Version,
		ContentSHA256: a.ContentSHA256,
		SizeBytes:     a.SizeBytes,
		Trust:         a.Trust,
		Status:        a.Status,
		SourceIDs:     slices.Clone(a.SourceIDs),
		CreatedAt:     a.CreatedAt,
	}
}

// PutArtifact stores a new version of a named artifact for runID, computing ContentSHA256
// and SizeBytes from Body when provided.
func (s *MemoryStore) PutArtifact(_ context.Context, tenantID string, art Artifact) (Artifact, error) {
	if tenantID == "" || art.RunID == "" || art.Name == "" {
		return Artifact{}, fmt.Errorf("%w: tenant_id, run_id, and name are required", ErrInvalidRequest)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	sr, ok := s.runs[runStorageKey(tenantID, art.RunID)]
	if !ok || sr.run.TenantID != tenantID {
		return Artifact{}, ErrRunNotFound
	}
	maxVer := 0
	for i := range sr.artifacts {
		if sr.artifacts[i].Name == art.Name && sr.artifacts[i].Version > maxVer {
			maxVer = sr.artifacts[i].Version
		}
	}
	if art.ID == "" {
		id, err := randomID("art_")
		if err != nil {
			return Artifact{}, err
		}
		art.ID = id
	}
	art.TenantID = tenantID
	art.Version = maxVer + 1
	if art.MediaType == "" {
		art.MediaType = "text/plain"
	}
	if art.Status == "" {
		art.Status = probat.ArtifactDraft
	}
	if art.Trust == 0 {
		art.Trust = probat.TrustAgentInference
	}
	if len(art.Body) > 0 {
		sum := sha256.Sum256(art.Body)
		art.ContentSHA256 = hex.EncodeToString(sum[:])
		art.SizeBytes = int64(len(art.Body))
		art.Body = slices.Clone(art.Body)
	}
	art.SourceIDs = slices.Clone(art.SourceIDs)
	art.CreatedAt = s.now()
	sr.artifacts = append(sr.artifacts, art)
	return cloneArtifact(art), nil
}

// GetArtifact retrieves a single artifact by ID for tenantID.
func (s *MemoryStore) GetArtifact(_ context.Context, tenantID, runID, artifactID string) (*Artifact, error) {
	if tenantID == "" || runID == "" || artifactID == "" {
		return nil, fmt.Errorf("%w: tenant_id, run_id, and artifact_id are required", ErrInvalidRequest)
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	sr, ok := s.runs[runStorageKey(tenantID, runID)]
	if !ok || sr.run.TenantID != tenantID {
		return nil, ErrRunNotFound
	}
	for i := range sr.artifacts {
		if sr.artifacts[i].ID == artifactID {
			cp := cloneArtifact(sr.artifacts[i])
			return &cp, nil
		}
	}
	return nil, probat.ErrNotFound
}

// ListArtifacts returns all artifacts for runID in creation order.
func (s *MemoryStore) ListArtifacts(_ context.Context, tenantID, runID string) ([]Artifact, error) {
	if tenantID == "" || runID == "" {
		return nil, fmt.Errorf("%w: tenant_id and run_id are required", ErrInvalidRequest)
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	sr, ok := s.runs[runStorageKey(tenantID, runID)]
	if !ok || sr.run.TenantID != tenantID {
		return nil, ErrRunNotFound
	}
	out := make([]Artifact, len(sr.artifacts))
	for i := range sr.artifacts {
		out[i] = cloneArtifact(sr.artifacts[i])
	}
	return out, nil
}

// AddUsage increments durable micro-cent cost on a run.
func (s *MemoryStore) AddUsage(_ context.Context, tenantID, runID string, usage probat.Usage) error {
	if tenantID == "" || runID == "" {
		return fmt.Errorf("%w: tenant_id and run_id are required", ErrInvalidRequest)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	sr, ok := s.runs[runStorageKey(tenantID, runID)]
	if !ok || sr.run.TenantID != tenantID {
		return ErrRunNotFound
	}
	sr.run.CostMicroCents += usage.CostMicroCents
	sr.run.CostCents = sr.run.CostMicroCents / 10_000
	sr.run.UpdatedAt = s.now()
	return nil
}

// ReapTenant reaps expired leases for a single tenant.
func (s *MemoryStore) ReapTenant(ctx context.Context, tenantID string) ([]Run, error) {
	all, err := s.Reap(ctx)
	if err != nil {
		return nil, err
	}
	var out []Run
	for i := range all {
		if all[i].TenantID == tenantID {
			out = append(out, all[i])
		}
	}
	return out, nil
}

func cloneArtifact(a Artifact) Artifact {
	a.Body = slices.Clone(a.Body)
	a.SourceIDs = slices.Clone(a.SourceIDs)
	return a
}
