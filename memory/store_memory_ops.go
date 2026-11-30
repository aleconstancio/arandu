package memory

import (
	"context"
	"fmt"
	"time"

	"github.com/aleconstancio/probat"
	"github.com/aleconstancio/probat/internal/id"
)

// RecordCitations increments CitedCount for verified claim citations.
func (s *InMemoryStore) RecordCitations(_ context.Context, scope probat.Scope, claimIDs []string) error {
	if err := scope.Validate(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, cid := range claimIDs {
		k := scopedKey(scope.TenantID, cid)
		if c, ok := s.claims[k]; ok && (scope.SpaceID == "" || c.Scope.SpaceID == scope.SpaceID) {
			c.CitedCount++
		}
	}
	return nil
}

// SubmitArbitration records an unresolved conflict within the tenant's daily digest cap.
func (s *InMemoryStore) SubmitArbitration(_ context.Context, item HumanArbitrationItem) error {
	if err := item.Scope.Validate(); err != nil {
		return err
	}
	if item.ID == "" {
		item.ID = id.New("arb-")
	}
	if item.CreatedAt.IsZero() {
		item.CreatedAt = time.Now().UTC()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.appendDigestLocked(item)
	return nil
}

func (s *InMemoryStore) appendDigestLocked(item HumanArbitrationItem) {
	list := s.digest[item.Scope.TenantID]
	today := time.Now().UTC().Truncate(24 * time.Hour)
	pendingToday := 0
	for i := range list {
		if !list[i].Resolved && !list[i].CreatedAt.Before(today) {
			pendingToday++
		}
		if list[i].TargetID == item.TargetID && list[i].Kind == item.Kind && !list[i].Resolved {
			return
		}
	}
	if s.digestCap > 0 && pendingToday >= s.digestCap {
		return
	}
	s.digest[item.Scope.TenantID] = append(list, item)
}

// PendingArbitrations returns unresolved human arbitration items for the scope.
func (s *InMemoryStore) PendingArbitrations(_ context.Context, scope probat.Scope, limit int) ([]HumanArbitrationItem, error) {
	if err := scope.Validate(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []HumanArbitrationItem
	list := s.digest[scope.TenantID]
	for i := range list {
		if list[i].Resolved {
			continue
		}
		if scope.SpaceID != "" && list[i].Scope.SpaceID != scope.SpaceID {
			continue
		}
		out = append(out, list[i])
		if limit > 0 && len(out) >= limit {
			break
		}
	}
	return out, nil
}

// ResolveArbitration marks a human digest item resolved with the given decision text.
func (s *InMemoryStore) ResolveArbitration(_ context.Context, scope probat.Scope, itemID, resolution string) error {
	if err := scope.Validate(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	list := s.digest[scope.TenantID]
	for i := range list {
		if list[i].ID == itemID && (scope.SpaceID == "" || list[i].Scope.SpaceID == scope.SpaceID) {
			list[i].Resolved = true
			list[i].Resolution = resolution
			s.digest[scope.TenantID] = list
			return nil
		}
	}
	return fmt.Errorf("%w: arbitration item %q not found", probat.ErrNotFound, itemID)
}
