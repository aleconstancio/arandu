package memory

import (
	"context"
	"testing"
	"time"
)

func TestTimeSegmenterEmpty(t *testing.T) {
	s := &TimeSegmenter{}
	segments, err := s.Segment(context.Background(), nil)
	if err != nil {
		t.Fatalf("Segment() error: %v", err)
	}
	if segments != nil {
		t.Error("expected nil for empty input")
	}
}

func TestTimeSegmenterSingleObservation(t *testing.T) {
	s := &TimeSegmenter{}
	obs := []Observation{
		{Kind: ObsTurn, Content: "hello", Timestamp: time.Now()},
	}
	segments, err := s.Segment(context.Background(), obs)
	if err != nil {
		t.Fatalf("Segment() error: %v", err)
	}
	if len(segments) != 1 {
		t.Fatalf("expected 1 segment, got %d", len(segments))
	}
	if len(segments[0].Observations) != 1 {
		t.Errorf("expected 1 observation in segment, got %d", len(segments[0].Observations))
	}
}

func TestTimeSegmenterGroupsCloseObservations(t *testing.T) {
	now := time.Now()
	s := &TimeSegmenter{Window: time.Hour}
	obs := []Observation{
		{Kind: ObsTurn, Content: "first", Timestamp: now},
		{Kind: ObsTurn, Content: "second", Timestamp: now.Add(5 * time.Minute)},
		{Kind: ObsTurn, Content: "third", Timestamp: now.Add(10 * time.Minute)},
	}
	segments, err := s.Segment(context.Background(), obs)
	if err != nil {
		t.Fatalf("Segment() error: %v", err)
	}
	if len(segments) != 1 {
		t.Fatalf("expected 1 segment, got %d", len(segments))
	}
	if len(segments[0].Observations) != 3 {
		t.Errorf("expected 3 observations, got %d", len(segments[0].Observations))
	}
}

func TestTimeSegmenterSplitsByGap(t *testing.T) {
	now := time.Now()
	s := &TimeSegmenter{Window: 10 * time.Minute}
	obs := []Observation{
		{Kind: ObsTurn, Content: "early", Timestamp: now},
		{Kind: ObsTurn, Content: "late", Timestamp: now.Add(1 * time.Hour)},
	}
	segments, err := s.Segment(context.Background(), obs)
	if err != nil {
		t.Fatalf("Segment() error: %v", err)
	}
	if len(segments) != 2 {
		t.Fatalf("expected 2 segments (gap > window), got %d", len(segments))
	}
}

func TestTimeSegmenterDropsBelowMinObservations(t *testing.T) {
	now := time.Now()
	s := &TimeSegmenter{Window: 5 * time.Minute, MinObservations: 2}
	obs := []Observation{
		{Kind: ObsTurn, Content: "lonely", Timestamp: now},
	}
	segments, err := s.Segment(context.Background(), obs)
	if err != nil {
		t.Fatalf("Segment() error: %v", err)
	}
	if len(segments) != 0 {
		t.Errorf("expected 0 segments (below min observations), got %d", len(segments))
	}
}

func TestTimeSegmenterDefaultWindow(t *testing.T) {
	now := time.Now()
	s := &TimeSegmenter{}
	obs := []Observation{
		{Kind: ObsTurn, Content: "a", Timestamp: now},
		{Kind: ObsTurn, Content: "b", Timestamp: now.Add(DefaultSegmentWindow - time.Minute)},
	}
	segments, err := s.Segment(context.Background(), obs)
	if err != nil {
		t.Fatalf("Segment() error: %v", err)
	}
	if len(segments) != 1 {
		t.Errorf("expected 1 segment within default window, got %d", len(segments))
	}
}

func TestTimeSegmenterSetsCorrectTimes(t *testing.T) {
	now := time.Now()
	s := &TimeSegmenter{}
	obs := []Observation{
		{Kind: ObsTurn, Content: "first", Timestamp: now},
		{Kind: ObsTurn, Content: "second", Timestamp: now.Add(time.Minute)},
	}
	segments, err := s.Segment(context.Background(), obs)
	if err != nil {
		t.Fatalf("Segment() error: %v", err)
	}
	if len(segments) != 1 {
		t.Fatal("expected 1 segment")
	}
	if !segments[0].StartTime.Equal(now) {
		t.Errorf("StartTime = %v, want %v", segments[0].StartTime, now)
	}
	if !segments[0].EndTime.Equal(now.Add(time.Minute)) {
		t.Errorf("EndTime = %v, want %v", segments[0].EndTime, now.Add(time.Minute))
	}
}
