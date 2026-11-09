package usage

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"
)

// MemoryStore is an in-process Store. It is safe for concurrent use and keeps
// every record until the process exits.
type MemoryStore struct {
	mu      sync.RWMutex
	now     func() time.Time
	records map[recordKey]recordEntry
}

type recordKey struct {
	tenantID string
	runID    string
	attempt  int
	eventID  string
}

type recordEntry struct {
	record      UsageRecord
	fingerprint recordFingerprint
}

// recordFingerprint captures the usage payload of a record for idempotency
// comparison. A derived cost is excluded so a later rate change cannot turn a
// retry into a conflict; a provider-reported cost is part of the payload.
type recordFingerprint struct {
	provider       string
	model          string
	tokens         Tokens
	costReported   bool
	costMicroCents int64
}

// NewMemoryStore creates an empty store. Use WithStoreClock to make timestamps
// deterministic in tests.
func NewMemoryStore(opts ...StoreOption) *MemoryStore {
	s := &MemoryStore{
		now:     time.Now,
		records: make(map[recordKey]recordEntry),
	}
	for _, opt := range opts {
		opt(s)
	}
	if s.now == nil {
		s.now = time.Now
	}
	return s
}

// Append implements Store.
func (s *MemoryStore) Append(ctx context.Context, rec *UsageRecord) (UsageRecord, bool, error) {
	if err := ctx.Err(); err != nil {
		return UsageRecord{}, false, err
	}
	if rec == nil {
		return UsageRecord{}, false, fmt.Errorf("%w: record is required", ErrInvalidRecord)
	}

	normalized := *rec
	if normalized.At.IsZero() {
		normalized.At = s.now().UTC()
	} else {
		normalized.At = normalized.At.UTC()
	}
	if err := normalized.Validate(); err != nil {
		return UsageRecord{}, false, err
	}

	key := recordKey{
		tenantID: normalized.TenantID,
		runID:    normalized.RunID,
		attempt:  normalized.Attempt,
		eventID:  normalized.EventID,
	}
	fingerprint := fingerprintOf(&normalized)

	s.mu.Lock()
	defer s.mu.Unlock()

	if existing, ok := s.records[key]; ok {
		if existing.fingerprint != fingerprint {
			return UsageRecord{}, false, fmt.Errorf(
				"%w: run %q attempt %d event %q",
				ErrRecordConflict, normalized.RunID, normalized.Attempt, normalized.EventID,
			)
		}
		return existing.record, false, nil
	}

	s.records[key] = recordEntry{record: normalized, fingerprint: fingerprint}
	return normalized, true, nil
}

// Records implements Store.
func (s *MemoryStore) Records(ctx context.Context, filter *Filter) ([]UsageRecord, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := filter.Validate(); err != nil {
		return nil, err
	}

	s.mu.RLock()
	records := make([]UsageRecord, 0, len(s.records))
	for key := range s.records {
		entry := s.records[key]
		if filter.matches(&entry.record) {
			records = append(records, entry.record)
		}
	}
	s.mu.RUnlock()

	slices.SortFunc(records, func(a, b UsageRecord) int {
		if order := a.At.Compare(b.At); order != 0 {
			return order
		}
		if order := strings.Compare(a.RunID, b.RunID); order != 0 {
			return order
		}
		if order := cmp.Compare(a.Attempt, b.Attempt); order != 0 {
			return order
		}
		return strings.Compare(a.EventID, b.EventID)
	})
	return records, nil
}

func fingerprintOf(rec *UsageRecord) recordFingerprint {
	fingerprint := recordFingerprint{
		provider:     rec.Provider,
		model:        rec.Model,
		tokens:       rec.Tokens,
		costReported: rec.CostReported,
	}
	if rec.CostReported {
		fingerprint.costMicroCents = rec.CostMicroCents
	}
	return fingerprint
}
