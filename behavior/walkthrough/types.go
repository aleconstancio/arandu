package walkthrough

import (
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

// Revision identifies one side of a revision range. Hash is the content
// identity used for cache keys and staleness checks; Ref is an optional
// human-readable ref such as a branch name or commit subject.
type Revision struct {
	Ref  string `json:"ref,omitempty"`
	Hash string `json:"hash"`
}

// PromptPack identifies the versioned prompt pack that produced a
// walkthrough. The package records the reference only; it never loads or
// executes prompts.
type PromptPack struct {
	ID      string `json:"id"`
	Version string `json:"version"`
}

// ChangeStatus describes how one file changed between revisions.
type ChangeStatus string

const (
	// ChangeAdded means the file exists only in the target revision.
	ChangeAdded ChangeStatus = "added"
	// ChangeModified means the file exists in both revisions with different
	// content.
	ChangeModified ChangeStatus = "modified"
	// ChangeDeleted means the file exists only in the source revision.
	ChangeDeleted ChangeStatus = "deleted"
	// ChangeRenamed means the file moved; PreviousPath names its old path.
	ChangeRenamed ChangeStatus = "renamed"
)

// Valid reports whether s is a defined change status.
func (s ChangeStatus) Valid() bool {
	switch s {
	case ChangeAdded, ChangeModified, ChangeDeleted, ChangeRenamed:
		return true
	default:
		return false
	}
}

// Change is one file-level change between the from and to revisions. A change
// carries the full content at the target revision, a unified diff, or both.
type Change struct {
	Path         string       `json:"path"`
	PreviousPath string       `json:"previous_path,omitempty"`
	Status       ChangeStatus `json:"status"`
	Content      string       `json:"content,omitempty"`
	Diff         string       `json:"diff,omitempty"`
}

// Validate reports whether the change has a usable path, status and payload.
func (c *Change) Validate() error {
	if err := validatePath(c.Path, "path"); err != nil {
		return err
	}
	if !c.Status.Valid() {
		return fmt.Errorf("%w: change %q has unknown status %q", ErrInvalidRequest, c.Path, c.Status)
	}
	if c.Status == ChangeRenamed {
		if err := validatePath(c.PreviousPath, "previous path"); err != nil {
			return err
		}
		if c.PreviousPath == c.Path {
			return fmt.Errorf("%w: change %q is renamed to itself", ErrInvalidRequest, c.Path)
		}
	}
	if c.Content == "" && c.Diff == "" {
		return fmt.Errorf("%w: change %q needs content or diff", ErrInvalidRequest, c.Path)
	}
	return nil
}

// Request describes one walkthrough generation. From and To carry revision
// hashes, Changes carries the content or diff, and the remaining fields are
// the language/model/prompt-pack metadata that also forms the cache key.
type Request struct {
	From     Revision   `json:"from"`
	To       Revision   `json:"to"`
	Changes  []Change   `json:"changes,omitempty"`
	Language string     `json:"language"`
	Model    string     `json:"model"`
	Prompt   PromptPack `json:"prompt"`
}

// Validate reports whether the request can produce a walkthrough. An empty
// change list is valid and yields a walkthrough with no stops.
func (r *Request) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is required", ErrInvalidRequest)
	}
	if strings.TrimSpace(r.From.Hash) == "" {
		return fmt.Errorf("%w: from revision hash is required", ErrInvalidRequest)
	}
	if strings.TrimSpace(r.To.Hash) == "" {
		return fmt.Errorf("%w: to revision hash is required", ErrInvalidRequest)
	}
	if strings.TrimSpace(r.Language) == "" {
		return fmt.Errorf("%w: language is required", ErrInvalidRequest)
	}
	if strings.TrimSpace(r.Model) == "" {
		return fmt.Errorf("%w: model is required", ErrInvalidRequest)
	}
	if strings.TrimSpace(r.Prompt.ID) == "" {
		return fmt.Errorf("%w: prompt pack id is required", ErrInvalidRequest)
	}
	if strings.TrimSpace(r.Prompt.Version) == "" {
		return fmt.Errorf("%w: prompt pack version is required", ErrInvalidRequest)
	}

	seen := make(map[string]struct{}, len(r.Changes))
	for i := range r.Changes {
		if err := r.Changes[i].Validate(); err != nil {
			return fmt.Errorf("%w: change %d: %w", ErrInvalidRequest, i, err)
		}
		if _, ok := seen[r.Changes[i].Path]; ok {
			return fmt.Errorf("%w: change %d repeats path %q", ErrInvalidRequest, i, r.Changes[i].Path)
		}
		seen[r.Changes[i].Path] = struct{}{}
	}
	return nil
}

// StopKind selects the role of a stop in the walkthrough.
type StopKind string

const (
	// StopKey marks a stop that explains a key change.
	StopKey StopKind = "key"
	// StopContext marks a stop that supplies surrounding context.
	StopContext StopKind = "context"
)

// Valid reports whether k is a defined stop kind.
func (k StopKind) Valid() bool {
	switch k {
	case StopKey, StopContext:
		return true
	default:
		return false
	}
}

// Anchor points at a line range in the target revision. StartLine and EndLine
// are 1-based and inclusive. Digest is the SHA-256 of the anchored text and is
// filled or checked by the engine when target content is available.
type Anchor struct {
	Path      string `json:"path"`
	StartLine int    `json:"start_line"`
	EndLine   int    `json:"end_line"`
	Digest    string `json:"digest,omitempty"`
}

// Validate reports whether the anchor has a path, a valid line range and, when
// present, a well-formed SHA-256 digest.
func (a Anchor) Validate() error {
	if err := validatePath(a.Path, "anchor path"); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidAnchor, err)
	}
	if a.StartLine < 1 {
		return fmt.Errorf("%w: start line must be at least 1", ErrInvalidAnchor)
	}
	if a.EndLine < a.StartLine {
		return fmt.Errorf(
			"%w: end line %d is before start line %d",
			ErrInvalidAnchor, a.EndLine, a.StartLine,
		)
	}
	if a.Digest != "" {
		raw, err := hex.DecodeString(a.Digest)
		if err != nil || len(raw) != 32 {
			return fmt.Errorf("%w: digest must be a hex SHA-256", ErrInvalidAnchor)
		}
	}
	return nil
}

// ObservationKind classifies a descriptive note attached to a stop.
type ObservationKind string

const (
	// ObservationDecision records a design or implementation decision.
	ObservationDecision ObservationKind = "decision"
	// ObservationCost records a performance, complexity or maintenance cost.
	ObservationCost ObservationKind = "cost"
	// ObservationLimitation records a known limitation.
	ObservationLimitation ObservationKind = "limitation"
	// ObservationDifference records a behavioral difference.
	ObservationDifference ObservationKind = "difference"
	// ObservationUntested records an area without coverage.
	ObservationUntested ObservationKind = "untested"
)

// Valid reports whether k is a defined observation kind.
func (k ObservationKind) Valid() bool {
	switch k {
	case ObservationDecision, ObservationCost, ObservationLimitation,
		ObservationDifference, ObservationUntested:
		return true
	default:
		return false
	}
}

// Observation is one descriptive note about a stop. Observations explain; they
// never grade, approve or request changes.
type Observation struct {
	Kind ObservationKind `json:"kind"`
	Text string          `json:"text"`
}

// Validate reports whether the observation has a known kind and useful text.
func (o Observation) Validate() error {
	if !o.Kind.Valid() {
		return fmt.Errorf("%w: unknown kind %q", ErrInvalidObservation, o.Kind)
	}
	if strings.TrimSpace(o.Text) == "" {
		return fmt.Errorf("%w: %s observation has empty text", ErrInvalidObservation, o.Kind)
	}
	return nil
}

// Stop is one anchored step in a walkthrough. Order is assigned by the engine
// after sorting stops by anchor position and is 1-based. ID is preserved when
// the generator supplies one and otherwise assigned deterministically.
type Stop struct {
	ID           string        `json:"id"`
	Order        int           `json:"order"`
	Kind         StopKind      `json:"kind"`
	Title        string        `json:"title"`
	Summary      string        `json:"summary,omitempty"`
	Anchor       Anchor        `json:"anchor"`
	Observations []Observation `json:"observations,omitempty"`
}

// Validate reports whether the stop has a kind, title, valid anchor and valid
// observations.
func (s *Stop) Validate() error {
	if !s.Kind.Valid() {
		return fmt.Errorf("%w: unknown kind %q", ErrInvalidStop, s.Kind)
	}
	if strings.TrimSpace(s.Title) == "" {
		return fmt.Errorf("%w: title is required", ErrInvalidStop)
	}
	if err := s.Anchor.Validate(); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidStop, err)
	}
	for i := range s.Observations {
		if err := s.Observations[i].Validate(); err != nil {
			return fmt.Errorf("%w: observation %d: %w", ErrInvalidStop, i, err)
		}
	}
	return nil
}

// Walkthrough is the ordered, anchored explanation of one revision range.
// Stops are ordered by path, start line and end line. The walkthrough records
// metadata and observations only; it contains no verdict or review finding.
type Walkthrough struct {
	ID          string     `json:"id"`
	From        Revision   `json:"from"`
	To          Revision   `json:"to"`
	Prompt      PromptPack `json:"prompt"`
	Model       string     `json:"model"`
	Language    string     `json:"language"`
	CacheKey    string     `json:"cache_key"`
	GeneratedAt time.Time  `json:"generated_at"`
	Stops       []Stop     `json:"stops"`
}

func validatePath(path, field string) error {
	if strings.TrimSpace(path) == "" {
		return fmt.Errorf("%w: %s is required", ErrInvalidRequest, field)
	}
	if strings.ContainsRune(path, 0) {
		return fmt.Errorf("%w: %s contains a NUL byte", ErrInvalidRequest, field)
	}
	return nil
}
