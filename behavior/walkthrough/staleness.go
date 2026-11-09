package walkthrough

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Snapshot is the content of one revision used for a staleness check. Files
// maps paths to full file content. When Hash matches the walkthrough's target
// hash the walkthrough is current and Files may be omitted.
type Snapshot struct {
	Ref   string            `json:"ref,omitempty"`
	Hash  string            `json:"hash,omitempty"`
	Files map[string]string `json:"files,omitempty"`
}

// StalenessStatus summarizes a staleness report.
type StalenessStatus string

const (
	// StalenessCurrent means every anchor is intact and every change is
	// covered.
	StalenessCurrent StalenessStatus = "current"
	// StalenessOutdated means at least one anchor is missing or changed.
	StalenessOutdated StalenessStatus = "outdated"
	// StalenessNotCovered means at least one change has no covering stop.
	StalenessNotCovered StalenessStatus = "not_covered"
	// StalenessOutdatedAndNotCovered means both conditions hold.
	StalenessOutdatedAndNotCovered StalenessStatus = "outdated_and_not_covered"
)

// StaleReason explains why an anchor is outdated.
type StaleReason string

const (
	// StaleMissing means the anchor path is absent or the line range no
	// longer exists.
	StaleMissing StaleReason = "missing"
	// StaleChanged means the anchored content differs from the content the
	// walkthrough was generated from.
	StaleChanged StaleReason = "changed"
	// StaleMalformed means the anchor itself is invalid.
	StaleMalformed StaleReason = "malformed"
)

// OutdatedAnchor identifies a stop whose anchor no longer matches the current
// revision.
type OutdatedAnchor struct {
	StopID    string      `json:"stop_id"`
	Path      string      `json:"path"`
	StartLine int         `json:"start_line"`
	EndLine   int         `json:"end_line"`
	Reason    StaleReason `json:"reason"`
}

// UncoveredChange identifies a change that no stop covers. StartLine and
// EndLine are 0 when only file-level coverage is known.
type UncoveredChange struct {
	Path         string       `json:"path"`
	PreviousPath string       `json:"previous_path,omitempty"`
	Status       ChangeStatus `json:"status"`
	StartLine    int          `json:"start_line,omitempty"`
	EndLine      int          `json:"end_line,omitempty"`
}

// Staleness is the result of comparing a walkthrough with a newer revision.
type Staleness struct {
	OutdatedAnchors  []OutdatedAnchor  `json:"outdated_anchors,omitempty"`
	UncoveredChanges []UncoveredChange `json:"uncovered_changes,omitempty"`
}

// Status summarizes the report.
func (s Staleness) Status() StalenessStatus {
	outdated := len(s.OutdatedAnchors) > 0
	uncovered := len(s.UncoveredChanges) > 0
	switch {
	case outdated && uncovered:
		return StalenessOutdatedAndNotCovered
	case outdated:
		return StalenessOutdated
	case uncovered:
		return StalenessNotCovered
	default:
		return StalenessCurrent
	}
}

// IsCurrent reports whether the walkthrough needs no refresh.
func (s Staleness) IsCurrent() bool {
	return s.Status() == StalenessCurrent
}

// Check compares a walkthrough with the current revision. Changes describe how
// the current revision differs from the walkthrough's target revision; pass
// nil when the hashes match.
//
// A stop is outdated when its path or line range is missing from the snapshot
// or when its anchor digest no longer matches the anchored content. A change
// is not covered when no stop anchored to the same path overlaps its changed
// line ranges. Without a diff, coverage is file-level.
//
// Content change detection uses anchor digests, which Build computes when the
// request supplies target content. A diff-only walkthrough can still detect
// missing paths and ranges and uncovered changes, but a generator must supply
// digests to detect changed anchored content.
func Check(walkthrough *Walkthrough, current Snapshot, changes []Change) (Staleness, error) {
	if walkthrough == nil {
		return Staleness{}, fmt.Errorf("%w: walkthrough is required", ErrInvalidWalkthrough)
	}

	report := Staleness{}
	if current.Hash != "" && current.Hash == walkthrough.To.Hash {
		return report, nil
	}

	for i := range walkthrough.Stops {
		stop := &walkthrough.Stops[i]
		if reason, stale := staleReason(stop.Anchor, current.Files); stale {
			report.OutdatedAnchors = append(report.OutdatedAnchors, OutdatedAnchor{
				StopID:    stop.ID,
				Path:      stop.Anchor.Path,
				StartLine: stop.Anchor.StartLine,
				EndLine:   stop.Anchor.EndLine,
				Reason:    reason,
			})
		}
	}

	for i := range changes {
		change := &changes[i]
		if strings.TrimSpace(change.Path) == "" {
			return Staleness{}, fmt.Errorf("%w: change %d has no path", ErrInvalidRequest, i)
		}
		report.UncoveredChanges = append(
			report.UncoveredChanges,
			uncoveredRanges(walkthrough.Stops, change)...,
		)
	}
	return report, nil
}

func staleReason(anchor Anchor, files map[string]string) (StaleReason, bool) {
	if err := anchor.Validate(); err != nil {
		return StaleMalformed, true
	}
	content, ok := files[anchor.Path]
	if !ok {
		return StaleMissing, true
	}
	lines := splitContent(content)
	if anchor.EndLine > len(lines) {
		return StaleMissing, true
	}
	if anchor.Digest == "" {
		return "", false
	}
	digest, err := digestRange(content, anchor.StartLine, anchor.EndLine)
	if err != nil {
		return StaleMissing, true
	}
	if !strings.EqualFold(digest, anchor.Digest) {
		return StaleChanged, true
	}
	return "", false
}

func uncoveredRanges(stops []Stop, change *Change) []UncoveredChange {
	paths := map[string]struct{}{change.Path: {}}
	if change.PreviousPath != "" {
		paths[change.PreviousPath] = struct{}{}
	}

	anchors := make([]Anchor, 0, len(stops))
	for i := range stops {
		if _, ok := paths[stops[i].Anchor.Path]; ok {
			anchors = append(anchors, stops[i].Anchor)
		}
	}
	if len(anchors) == 0 {
		return []UncoveredChange{{
			Path:         change.Path,
			PreviousPath: change.PreviousPath,
			Status:       change.Status,
		}}
	}

	ranges := changedRanges(change)
	if len(ranges) == 0 {
		return nil
	}

	uncovered := make([]UncoveredChange, 0, len(ranges))
	for _, changed := range ranges {
		covered := false
		for i := range anchors {
			if anchors[i].StartLine <= changed.end && changed.start <= anchors[i].EndLine {
				covered = true
				break
			}
		}
		if covered {
			continue
		}
		uncovered = append(uncovered, UncoveredChange{
			Path:         change.Path,
			PreviousPath: change.PreviousPath,
			Status:       change.Status,
			StartLine:    changed.start,
			EndLine:      changed.end,
		})
	}
	return uncovered
}

var hunkHeader = regexp.MustCompile(`(?m)^@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@`)

func changedRanges(change *Change) []lineRange {
	if strings.TrimSpace(change.Diff) == "" {
		return nil
	}

	matches := hunkHeader.FindAllStringSubmatch(change.Diff, -1)
	ranges := make([]lineRange, 0, len(matches))
	for _, match := range matches {
		start, err := strconv.Atoi(match[1])
		if err != nil {
			continue
		}
		count := 1
		if match[2] != "" {
			parsed, err := strconv.Atoi(match[2])
			if err != nil {
				continue
			}
			count = parsed
		}
		if start == 0 && count == 0 {
			return nil
		}
		if count == 0 {
			ranges = append(ranges, lineRange{start: start, end: start})
			continue
		}
		ranges = append(ranges, lineRange{start: start, end: start + count - 1})
	}
	if len(ranges) == 0 {
		return nil
	}
	return ranges
}

type lineRange struct {
	start int
	end   int
}
