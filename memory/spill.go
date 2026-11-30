package memory

import (
	"context"
	"crypto/sha256"
	"time"

	"github.com/aleconstancio/probat/internal/id"

	"github.com/aleconstancio/probat"
)

// PutEvidence persists raw tool or document content as an immutable Tier 0 EvidenceRef.
func (s *InMemoryStore) PutEvidence(_ context.Context, scope probat.Scope, sourceURI, content string, trust probat.TrustLevel) (string, error) {
	if err := scope.Validate(); err != nil {
		return "", err
	}
	evID := id.New("ev_")
	ev := EvidenceRef{
		ID:            evID,
		Scope:         scope,
		SourceURI:     sourceURI,
		ContentSHA256: sha256.Sum256([]byte(content)),
		RawContent:    content,
		Trust:         trust,
		CapturedAt:    time.Now().UTC(),
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.evidence == nil {
		s.evidence = make(map[string]*EvidenceRef)
	}
	s.evidence[scopedKey(scope.TenantID, evID)] = &ev
	return evID, nil
}
