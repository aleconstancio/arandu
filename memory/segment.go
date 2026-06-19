package memory

import (
	"context"
	"fmt"
	"time"
)

const (
	// DefaultSegmentWindow is the maximum gap between observations in a segment.
	DefaultSegmentWindow = 30 * time.Minute
	// DefaultSegmentMinObservations is the minimum observations to form a segment.
	DefaultSegmentMinObservations = 1
)

var _ Segmenter = (*TimeSegmenter)(nil)

// TimeSegmenter groups observations into segments based on time gaps.
// Observations within DefaultSegmentWindow of each other are grouped together.
type TimeSegmenter struct {
	Window          time.Duration
	MinObservations int
}

func (s *TimeSegmenter) window() time.Duration {
	if s.Window <= 0 {
		return DefaultSegmentWindow
	}
	return s.Window
}

func (s *TimeSegmenter) minObs() int {
	if s.MinObservations <= 0 {
		return DefaultSegmentMinObservations
	}
	return s.MinObservations
}

func (s *TimeSegmenter) Segment(_ context.Context, observations []Observation) ([]Segment, error) {
	if len(observations) == 0 {
		return nil, nil
	}

	var segments []Segment
	current := Segment{
		ID:           fmt.Sprintf("seg-%d", time.Now().UnixNano()),
		Observations: []Observation{observations[0]},
		StartTime:    observations[0].Timestamp,
		EndTime:      observations[0].Timestamp,
		Reason:       "time_window",
	}

	for i := 1; i < len(observations); i++ {
		gap := observations[i].Timestamp.Sub(current.EndTime)
		if gap > s.window() {
			// Finalize current segment if it meets minimum.
			if len(current.Observations) >= s.minObs() {
				segments = append(segments, current)
			}
			// Start new segment.
			current = Segment{
				ID:           fmt.Sprintf("seg-%d", observations[i].Timestamp.UnixNano()),
				Observations: []Observation{observations[i]},
				StartTime:    observations[i].Timestamp,
				EndTime:      observations[i].Timestamp,
				Reason:       "time_window",
			}
		} else {
			current.Observations = append(current.Observations, observations[i])
			current.EndTime = observations[i].Timestamp
		}
	}

	// Finalize last segment.
	if len(current.Observations) >= s.minObs() {
		segments = append(segments, current)
	}

	return segments, nil
}
