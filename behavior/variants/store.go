package variants

import (
	"context"
	"time"
)

// Store persists variant groups, variant outcomes, comparisons and fusion
// provenance.
//
// Every method is scoped by tenant and workspace. A lookup with a different
// tenant or workspace reports a not-found error, never a record from another
// scope. Group membership is fixed at creation; variants cannot be added to an
// existing group.
type Store interface {
	// CreateGroup stores a fanout group and its variants. It returns
	// ErrDuplicateVariant when two variants repeat a run ID or label and stores
	// nothing in that case.
	CreateGroup(ctx context.Context, req *CreateGroupRequest) (*VariantGroup, error)

	// GetGroup returns one group for the scope.
	GetGroup(ctx context.Context, scope Scope, groupID string) (*VariantGroup, error)

	// ListGroups returns every group in the scope ordered by creation time and
	// then ID.
	ListGroups(ctx context.Context, scope Scope) ([]VariantGroup, error)

	// GetVariant returns one variant for the scope.
	GetVariant(ctx context.Context, scope Scope, variantID string) (*Variant, error)

	// ListVariants returns a group's variants in fanout order.
	ListVariants(ctx context.Context, scope Scope, groupID string) ([]Variant, error)

	// StartVariant moves a pending variant to running. Starting an already
	// running variant is a no-op; terminal variants cannot restart.
	StartVariant(ctx context.Context, scope Scope, variantID string) (*Variant, error)

	// CompleteVariant stores the terminal outcome of one variant. Variants can
	// complete independently; one failure never changes sibling variants.
	CompleteVariant(ctx context.Context, scope Scope, variantID string, outcome VariantOutcome) (*Variant, error)

	// CancelVariant cancels one pending or running variant. Canceling an
	// already canceled variant is a no-op; successful and failed variants are
	// never rewritten.
	CancelVariant(ctx context.Context, scope Scope, variantID string) (*Variant, error)

	// CancelGroup cancels every pending or running variant in the group and
	// leaves succeeded and failed variants intact. It is idempotent and returns
	// the group's variants in fanout order.
	CancelGroup(ctx context.Context, scope Scope, groupID string) ([]Variant, error)

	// Compare returns a structured, baseline-relative comparison of the group's
	// variants. It performs no merge and selects no winner.
	Compare(ctx context.Context, scope Scope, groupID string) (*Comparison, error)

	// Fuse records a new multi-parent result from at least two successful
	// variants. Parent provenance is snapshotted and outputs stay references;
	// no code or content is merged.
	Fuse(ctx context.Context, req *FusionRequest) (*FusionResult, error)

	// GetFusion returns one fusion result for the scope.
	GetFusion(ctx context.Context, scope Scope, fusionID string) (*FusionResult, error)

	// ListFusions returns a group's fusion results in creation order.
	ListFusions(ctx context.Context, scope Scope, groupID string) ([]FusionResult, error)
}

// Option configures a MemoryStore.
type Option func(*MemoryStore)

// WithClock injects the time source used for record timestamps. A nil clock is
// ignored.
func WithClock(now func() time.Time) Option {
	return func(s *MemoryStore) {
		if now != nil {
			s.now = now
		}
	}
}

var _ Store = (*MemoryStore)(nil)
