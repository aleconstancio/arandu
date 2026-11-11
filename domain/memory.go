package domain

import (
	"context"
	"time"
)

const (
	// DefaultSalience is the default salience score for new memory units.
	// Salience determines how important a memory is for recall, ranging from 0.0 to 1.0.
	DefaultSalience float64 = 0.7
)

// MemoryTier represents the lifecycle stage of a memory unit.
type MemoryTier string

const (
	TierWorking    MemoryTier = "working"
	TierEpisodic   MemoryTier = "episodic"
	TierSemantic   MemoryTier = "semantic"
	TierProcedural MemoryTier = "procedural"
)

// MemoryCapsuleKind classifies the type of a memory capsule.
type MemoryCapsuleKind string

const (
	KindEpisodeSnapshot MemoryCapsuleKind = "episode_snapshot"
	KindCaptureSlice    MemoryCapsuleKind = "capture_slice"
	KindDailySummary    MemoryCapsuleKind = "daily_summary"
	KindTopicSummary    MemoryCapsuleKind = "topic_summary"
	KindCategorySummary MemoryCapsuleKind = "category_summary"
)

// TypedFacts holds structured facts extracted from memory.
type TypedFacts struct {
	Events    []string `json:"events,omitempty"`
	Traits    []string `json:"traits,omitempty"`
	Tensions  []string `json:"tensions,omitempty"`
	Callbacks []string `json:"callbacks,omitempty"`
}

// OpenLoop represents an unresolved thread or follow-up hint.
type OpenLoop struct {
	Label    string `json:"label"`
	Status   string `json:"status"`
	Owner    string `json:"owner"`
	NextStep string `json:"next_step"`
}

// MemoryUnit is the core memory record.
type MemoryUnit struct {
	ID string `json:"id"`
	// OrganizationID scopes the unit to a tenant. Empty means the legacy
	// single-tenant mode. Multi-tenant hosts should implement
	// TenantMemoryProvider.
	OrganizationID string            `json:"organization_id,omitempty"`
	Tier           MemoryTier        `json:"tier"`
	Kind           MemoryCapsuleKind `json:"kind"`
	Content        string            `json:"content"`
	MainTopic      string            `json:"main_topic"`
	Participants   []string          `json:"participants"`
	Mood           string            `json:"mood,omitempty"`
	TypedFacts     TypedFacts        `json:"typed_facts"`
	OpenLoops      []OpenLoop        `json:"open_loops,omitempty"`
	Category       string            `json:"category,omitempty"`
	Tags           []string          `json:"tags,omitempty"`
	Source         string            `json:"source"`
	Salience       float64           `json:"salience"`
	CreatedAt      time.Time         `json:"created_at"`
	AccessedAt     time.Time         `json:"accessed_at"`
	AccessCount    int               `json:"access_count"`
	DecayedAt      *time.Time        `json:"decayed_at,omitempty"`
}

// Observation represents a raw observation to be compiled into memory.
type Observation struct {
	Kind      ObservationKind
	Content   string
	Metadata  map[string]any
	Timestamp time.Time
}

// ObservationKind classifies the type of an observation.
type ObservationKind string

const (
	ObsTurn     ObservationKind = "turn"
	ObsToolCall ObservationKind = "tool_call"
	ObsDecision ObservationKind = "decision"
	ObsStance   ObservationKind = "stance"
	ObsFeedback ObservationKind = "feedback"
)

// Segment is a group of observations ready for compilation.
type Segment struct {
	ID           string
	Observations []Observation
	Reason       string
	StartTime    time.Time
	EndTime      time.Time
}

// MemoryProvider is the storage backend interface.
type MemoryProvider interface {
	Store(ctx context.Context, unit MemoryUnit) error
	Recall(ctx context.Context, query string, opts RecallOptions) ([]MemoryUnit, error)
	GetByTier(ctx context.Context, tier MemoryTier, opts RecallOptions) ([]MemoryUnit, error)
	DeleteByID(ctx context.Context, id string) error
	Forget(ctx context.Context, threshold float64) (int, error)
	Count(ctx context.Context) (int64, error)
}

// TenantMemoryProvider is the tenant-scoped memory contract for v2.1.
//
// Existing MemoryProvider implementations remain valid for single-tenant
// deployments. A multi-tenant host must implement this interface (or wrap a
// provider with a tenant filter) so that every read and write is scoped by
// organization ID. The interface is additive: it does not break v2 consumers.
type TenantMemoryProvider interface {
	StoreForTenant(ctx context.Context, organizationID string, unit MemoryUnit) error
	RecallForTenant(ctx context.Context, organizationID, query string, opts RecallOptions) ([]MemoryUnit, error)
	GetByTierForTenant(ctx context.Context, organizationID string, tier MemoryTier, opts RecallOptions) ([]MemoryUnit, error)
	DeleteByIDForTenant(ctx context.Context, organizationID, id string) error
	CountForTenant(ctx context.Context, organizationID string) (int64, error)
}

// RecallOptions controls memory recall behavior.
type RecallOptions struct {
	Limit       int
	MinSalience float64
	Tags        []string
	Before      *time.Time
	After       *time.Time
	Tiers       []MemoryTier
}

// Segmenter splits raw observations into compilable segments.
type Segmenter interface {
	Segment(ctx context.Context, observations []Observation) ([]Segment, error)
}

// Compiler turns a segment into a MemoryUnit.
type Compiler interface {
	Compile(ctx context.Context, segment Segment) (*MemoryUnit, error)
}

// Consolidator merges multiple MemoryUnits into a summary.
type Consolidator interface {
	Consolidate(ctx context.Context, units []MemoryUnit) (*MemoryUnit, error)
}

// DecayStrategy controls how memory fades over time.
type DecayStrategy interface {
	Score(unit MemoryUnit, now time.Time) float64
	ShouldEvict(unit MemoryUnit, now time.Time) bool
}

// Promoter handles tier transitions (e.g., episodic -> semantic).
type Promoter interface {
	Promote(ctx context.Context, unit MemoryUnit) (MemoryTier, bool)
}
