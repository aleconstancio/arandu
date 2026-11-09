package usage

import (
	"errors"
	"testing"
	"time"
)

func TestPeriodOfBuckets(t *testing.T) {
	tests := []struct {
		name   string
		bucket Granularity
		at     time.Time
		start  time.Time
		end    time.Time
	}{
		{
			name:   "hour",
			bucket: GranularityHour,
			at:     time.Date(2026, 11, 8, 10, 59, 59, 999_000_000, time.UTC),
			start:  time.Date(2026, 11, 8, 10, 0, 0, 0, time.UTC),
			end:    time.Date(2026, 11, 8, 11, 0, 0, 0, time.UTC),
		},
		{
			name:   "day",
			bucket: GranularityDay,
			at:     time.Date(2026, 11, 8, 10, 59, 59, 999_000_000, time.UTC),
			start:  time.Date(2026, 11, 8, 0, 0, 0, 0, time.UTC),
			end:    time.Date(2026, 11, 9, 0, 0, 0, 0, time.UTC),
		},
		{
			name:   "week starts Monday",
			bucket: GranularityWeek,
			at:     time.Date(2026, 11, 8, 10, 0, 0, 0, time.UTC), // Sunday
			start:  time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC),
			end:    time.Date(2026, 11, 9, 0, 0, 0, 0, time.UTC),
		},
		{
			name:   "week at Monday boundary",
			bucket: GranularityWeek,
			at:     time.Date(2026, 11, 9, 0, 0, 0, 0, time.UTC),
			start:  time.Date(2026, 11, 9, 0, 0, 0, 0, time.UTC),
			end:    time.Date(2026, 11, 16, 0, 0, 0, 0, time.UTC),
		},
		{
			name:   "month",
			bucket: GranularityMonth,
			at:     time.Date(2026, 11, 8, 10, 0, 0, 0, time.UTC),
			start:  time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC),
			end:    time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
		},
		{
			name:   "month year rollover",
			bucket: GranularityMonth,
			at:     time.Date(2026, 12, 31, 23, 59, 59, 999_000_000, time.UTC),
			start:  time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
			end:    time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC),
		},
		{
			name:   "day year rollover",
			bucket: GranularityDay,
			at:     time.Date(2026, 12, 31, 23, 59, 59, 999_000_000, time.UTC),
			start:  time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC),
			end:    time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC),
		},
		{
			name:   "leap February",
			bucket: GranularityMonth,
			at:     time.Date(2028, 2, 15, 12, 0, 0, 0, time.UTC),
			start:  time.Date(2028, 2, 1, 0, 0, 0, 0, time.UTC),
			end:    time.Date(2028, 3, 1, 0, 0, 0, 0, time.UTC),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			period, err := PeriodOf(tt.bucket, tt.at)
			if err != nil {
				t.Fatalf("PeriodOf: %v", err)
			}
			if !period.Start.Equal(tt.start) {
				t.Errorf("start = %s, want %s", period.Start, tt.start)
			}
			if !period.End.Equal(tt.end) {
				t.Errorf("end = %s, want %s", period.End, tt.end)
			}
			if !period.Contains(tt.start) {
				t.Error("period should contain its start")
			}
			if period.Contains(tt.end) {
				t.Error("period should not contain its end")
			}
			if period.Contains(tt.start.Add(-time.Nanosecond)) {
				t.Error("period should not contain time before start")
			}
		})
	}
}

func TestPeriodValidation(t *testing.T) {
	valid := Period{
		Start: time.Date(2026, 11, 8, 0, 0, 0, 0, time.UTC),
		End:   time.Date(2026, 11, 9, 0, 0, 0, 0, time.UTC),
	}
	if err := valid.Validate(); err != nil {
		t.Fatalf("valid period: %v", err)
	}
	if !valid.Contains(valid.Start) || valid.Contains(valid.End) {
		t.Error("period containment must be half-open")
	}
	if !(Period{}).Contains(time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Error("zero period should contain every timestamp")
	}

	tests := []struct {
		name   string
		period Period
	}{
		{"missing end", Period{Start: valid.Start}},
		{"missing start", Period{End: valid.End}},
		{"empty window", Period{Start: valid.Start, End: valid.Start}},
		{"inverted window", Period{Start: valid.End, End: valid.Start}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.period.Validate(); !errors.Is(err, ErrInvalidPeriod) {
				t.Fatalf("Validate = %v, want ErrInvalidPeriod", err)
			}
		})
	}

	if _, err := PeriodOf(Granularity("quarter"), valid.Start); !errors.Is(err, ErrInvalidPeriod) {
		t.Errorf("unknown granularity error = %v, want ErrInvalidPeriod", err)
	}
	if _, err := PeriodOf(GranularityDay, time.Time{}); !errors.Is(err, ErrInvalidPeriod) {
		t.Errorf("zero timestamp error = %v, want ErrInvalidPeriod", err)
	}
}
