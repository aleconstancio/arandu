package usage

import (
	"fmt"
	"time"
)

// Granularity selects a calendar bucket for period aggregation. Buckets are
// aligned to UTC and are half-open: [Start, End).
type Granularity string

const (
	// GranularityHour buckets records by UTC hour.
	GranularityHour Granularity = "hour"
	// GranularityDay buckets records by UTC day.
	GranularityDay Granularity = "day"
	// GranularityWeek buckets records by ISO week: Monday through Sunday, UTC.
	GranularityWeek Granularity = "week"
	// GranularityMonth buckets records by UTC calendar month.
	GranularityMonth Granularity = "month"
)

// Valid reports whether g is a defined granularity.
func (g Granularity) Valid() bool {
	switch g {
	case GranularityHour, GranularityDay, GranularityWeek, GranularityMonth:
		return true
	default:
		return false
	}
}

// Period is a half-open time window [Start, End). The zero value means "all
// time" and is used by aggregates that do not group by period.
type Period struct {
	Start time.Time `json:"start,omitempty"`
	End   time.Time `json:"end,omitempty"`
}

// IsZero reports whether the period is the unbounded zero window.
func (p Period) IsZero() bool {
	return p.Start.IsZero() && p.End.IsZero()
}

// Contains reports whether at lies in [Start, End). A zero period contains
// every timestamp.
func (p Period) Contains(at time.Time) bool {
	if p.IsZero() {
		return true
	}
	return !at.Before(p.Start) && at.Before(p.End)
}

// Validate reports whether the period is either the zero window or a non-empty
// half-open window.
func (p Period) Validate() error {
	if p.IsZero() {
		return nil
	}
	if p.Start.IsZero() || p.End.IsZero() {
		return fmt.Errorf("%w: both bounds are required", ErrInvalidPeriod)
	}
	if !p.End.After(p.Start) {
		return fmt.Errorf("%w: end must be after start", ErrInvalidPeriod)
	}
	return nil
}

// PeriodOf returns the UTC bucket containing at.
func PeriodOf(g Granularity, at time.Time) (Period, error) {
	if !g.Valid() {
		return Period{}, fmt.Errorf("%w: unknown granularity %q", ErrInvalidPeriod, g)
	}
	if at.IsZero() {
		return Period{}, fmt.Errorf("%w: timestamp is required", ErrInvalidPeriod)
	}

	utc := at.UTC()
	switch g {
	case GranularityHour:
		start := utc.Truncate(time.Hour)
		return Period{Start: start, End: start.Add(time.Hour)}, nil
	case GranularityDay:
		start := time.Date(utc.Year(), utc.Month(), utc.Day(), 0, 0, 0, 0, time.UTC)
		return Period{Start: start, End: start.AddDate(0, 0, 1)}, nil
	case GranularityWeek:
		start := time.Date(utc.Year(), utc.Month(), utc.Day(), 0, 0, 0, 0, time.UTC)
		offset := (int(start.Weekday()) + 6) % 7 // Monday = 0, Sunday = 6.
		start = start.AddDate(0, 0, -offset)
		return Period{Start: start, End: start.AddDate(0, 0, 7)}, nil
	case GranularityMonth:
		start := time.Date(utc.Year(), utc.Month(), 1, 0, 0, 0, 0, time.UTC)
		return Period{Start: start, End: start.AddDate(0, 1, 0)}, nil
	default:
		return Period{}, fmt.Errorf("%w: unknown granularity %q", ErrInvalidPeriod, g)
	}
}
