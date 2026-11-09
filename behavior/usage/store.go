package usage

import (
	"context"
	"time"
)

// Store persists usage records.
//
// Append must be atomic and idempotent by (TenantID, RunID, Attempt, EventID).
// A duplicate key with the same usage payload returns the original record and
// false. A duplicate key with a different payload returns ErrRecordConflict and
// never overwrites the original. Records returns a copy sorted by At, then
// RunID, Attempt and EventID.
type Store interface {
	// Append stores rec or returns the record already stored under the same
	// key. created is false for an idempotent duplicate. The store fills a zero
	// At from its clock before validating.
	Append(ctx context.Context, rec *UsageRecord) (stored UsageRecord, created bool, err error)

	// Records returns every record matching filter.
	Records(ctx context.Context, filter *Filter) ([]UsageRecord, error)
}

// StoreOption configures a MemoryStore.
type StoreOption func(*MemoryStore)

// WithStoreClock injects the time source used for records that arrive without a
// timestamp. A nil clock is ignored.
func WithStoreClock(now func() time.Time) StoreOption {
	return func(s *MemoryStore) {
		if now != nil {
			s.now = now
		}
	}
}

var _ Store = (*MemoryStore)(nil)
