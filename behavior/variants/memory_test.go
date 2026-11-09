package variants_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/urupedev/arandu/v2/behavior/variants"
)

const (
	tenantID    = "tenant-1"
	workspaceID = "workspace-1"
)

type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func newFakeClock() *fakeClock {
	return &fakeClock{now: time.Date(2026, 11, 8, 12, 0, 0, 0, time.UTC)}
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

func newTestStore(t *testing.T) (*variants.MemoryStore, *fakeClock) {
	t.Helper()
	clock := newFakeClock()
	return variants.NewMemoryStore(variants.WithClock(clock.Now)), clock
}

func scope() variants.Scope {
	return variants.Scope{TenantID: tenantID, WorkspaceID: workspaceID}
}

func variantRequest(label, runID, model string) variants.VariantRequest {
	return variants.VariantRequest{
		Label:       label,
		RunID:       runID,
		Provider:    "test-provider",
		Model:       model,
		Prompt:      variants.PromptRef{PackID: "pack-1", PromptID: "prompt-1", Version: "1.0.0"},
		Tools:       []string{"read", "write"},
		BudgetCents: 100,
	}
}

func mustCreateGroup(
	t *testing.T,
	store *variants.MemoryStore,
	requests []variants.VariantRequest,
) (*variants.VariantGroup, []variants.Variant) {
	t.Helper()
	group, err := store.CreateGroup(context.Background(), &variants.CreateGroupRequest{
		TenantID:    tenantID,
		WorkspaceID: workspaceID,
		WorkID:      "work-1",
		Label:       "fanout",
		BudgetCents: 1000,
		Variants:    requests,
	})
	if err != nil {
		t.Fatalf("create group: %v", err)
	}
	variantsList, err := store.ListVariants(context.Background(), scope(), group.ID)
	if err != nil {
		t.Fatalf("list variants: %v", err)
	}
	return group, variantsList
}

func mustComplete(
	t *testing.T,
	store *variants.MemoryStore,
	variantID string,
	outcome variants.VariantOutcome,
) *variants.Variant {
	t.Helper()
	variant, err := store.CompleteVariant(context.Background(), scope(), variantID, outcome)
	if err != nil {
		t.Fatalf("complete variant %s: %v", variantID, err)
	}
	return variant
}

func TestFanoutGroup(t *testing.T) {
	store, clock := newTestStore(t)
	ctx := context.Background()

	requests := []variants.VariantRequest{
		variantRequest("openai", "run-1", "gpt-5"),
		variantRequest("anthropic", "run-2", "claude-4"),
		variantRequest("local", "run-3", "llama-local"),
	}
	requests[2].Tools = []string{"read"}
	requests[2].BudgetCents = 50

	group, list := mustCreateGroup(t, store, requests)

	if group.Status != variants.StatusPending {
		t.Fatalf("group status = %s, want pending", group.Status)
	}
	if group.TenantID != tenantID || group.WorkspaceID != workspaceID {
		t.Fatalf("group scope = %q/%q", group.TenantID, group.WorkspaceID)
	}
	if group.WorkID != "work-1" || group.Label != "fanout" || group.BudgetCents != 1000 {
		t.Fatalf("group metadata = %+v", group)
	}
	if !group.CreatedAt.Equal(clock.Now()) || !group.UpdatedAt.Equal(clock.Now()) {
		t.Fatalf("group timestamps = %v/%v", group.CreatedAt, group.UpdatedAt)
	}
	if len(list) != len(requests) {
		t.Fatalf("variants = %d, want %d", len(list), len(requests))
	}
	for i := range list {
		got := list[i]
		want := requests[i]
		if got.GroupID != group.ID || got.TenantID != tenantID || got.WorkspaceID != workspaceID {
			t.Fatalf("variant %d scope = %+v", i, got)
		}
		if got.Label != want.Label || got.RunID != want.RunID ||
			got.Provider != want.Provider || got.Model != want.Model {
			t.Fatalf("variant %d = %+v, want %+v", i, got, want)
		}
		if got.Prompt != want.Prompt {
			t.Fatalf("variant %d prompt = %+v, want %+v", i, got.Prompt, want.Prompt)
		}
		if got.BudgetCents != want.BudgetCents {
			t.Fatalf("variant %d budget = %d, want %d", i, got.BudgetCents, want.BudgetCents)
		}
		if got.Status != variants.StatusPending || got.CostCents != 0 || got.Error != "" {
			t.Fatalf("variant %d initial state = %+v", i, got)
		}
	}

	started, err := store.StartVariant(ctx, scope(), list[0].ID)
	if err != nil {
		t.Fatalf("start variant: %v", err)
	}
	if started.Status != variants.StatusRunning {
		t.Fatalf("started status = %s, want running", started.Status)
	}
	group, err = store.GetGroup(ctx, scope(), group.ID)
	if err != nil {
		t.Fatalf("get group: %v", err)
	}
	if group.Status != variants.StatusRunning {
		t.Fatalf("group status after start = %s, want running", group.Status)
	}

	again, err := store.StartVariant(ctx, scope(), list[0].ID)
	if err != nil {
		t.Fatalf("start running variant: %v", err)
	}
	if again.Status != variants.StatusRunning {
		t.Fatalf("second start status = %s, want running", again.Status)
	}

	groups, err := store.ListGroups(ctx, scope())
	if err != nil {
		t.Fatalf("list groups: %v", err)
	}
	if len(groups) != 1 || groups[0].ID != group.ID {
		t.Fatalf("listed groups = %+v", groups)
	}
}

func TestDuplicateAndInvalidVariants(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name     string
		requests []variants.VariantRequest
		want     error
	}{
		{
			name: "duplicate run id",
			requests: []variants.VariantRequest{
				variantRequest("one", "run-1", "model-a"),
				variantRequest("two", "run-1", "model-b"),
			},
			want: variants.ErrDuplicateVariant,
		},
		{
			name: "duplicate label",
			requests: []variants.VariantRequest{
				variantRequest("same", "run-1", "model-a"),
				variantRequest("same", "run-2", "model-b"),
			},
			want: variants.ErrDuplicateVariant,
		},
		{
			name: "missing run id",
			requests: []variants.VariantRequest{
				variantRequest("one", "", "model-a"),
			},
			want: variants.ErrInvalidVariant,
		},
		{
			name: "missing label",
			requests: []variants.VariantRequest{
				variantRequest("", "run-1", "model-a"),
			},
			want: variants.ErrInvalidVariant,
		},
		{
			name: "missing model",
			requests: []variants.VariantRequest{
				variantRequest("one", "run-1", ""),
			},
			want: variants.ErrInvalidVariant,
		},
		{
			name: "negative budget",
			requests: []variants.VariantRequest{
				{Label: "one", RunID: "run-1", Model: "model-a", BudgetCents: -1},
			},
			want: variants.ErrInvalidVariant,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store, _ := newTestStore(t)
			_, err := store.CreateGroup(ctx, &variants.CreateGroupRequest{
				TenantID: tenantID,
				Variants: tt.requests,
			})
			if !errors.Is(err, tt.want) {
				t.Fatalf("create error = %v, want %v", err, tt.want)
			}
			groups, listErr := store.ListGroups(ctx, variants.Scope{TenantID: tenantID})
			if listErr != nil {
				t.Fatalf("list groups: %v", listErr)
			}
			if len(groups) != 0 {
				t.Fatalf("groups after rejected create = %d, want 0", len(groups))
			}
		})
	}

	store, _ := newTestStore(t)
	_, err := store.CreateGroup(ctx, &variants.CreateGroupRequest{
		TenantID: tenantID,
	})
	if !errors.Is(err, variants.ErrInvalidGroup) {
		t.Fatalf("empty group error = %v, want %v", err, variants.ErrInvalidGroup)
	}
	_, err = store.CreateGroup(ctx, &variants.CreateGroupRequest{
		BudgetCents: -1,
		Variants:    []variants.VariantRequest{variantRequest("one", "run-1", "model-a")},
	})
	if !errors.Is(err, variants.ErrInvalidScope) {
		t.Fatalf("missing tenant error = %v, want %v", err, variants.ErrInvalidScope)
	}
}

func TestPartialFailure(t *testing.T) {
	store, _ := newTestStore(t)
	ctx := context.Background()

	group, list := mustCreateGroup(t, store, []variants.VariantRequest{
		variantRequest("one", "run-1", "model-a"),
		variantRequest("two", "run-2", "model-b"),
		variantRequest("three", "run-3", "model-c"),
	})
	for i := range list {
		if _, err := store.StartVariant(ctx, scope(), list[i].ID); err != nil {
			t.Fatalf("start variant %d: %v", i, err)
		}
	}

	mustComplete(t, store, list[0].ID, variants.VariantOutcome{
		Status:    variants.StatusSucceeded,
		CostCents: 12,
		Outputs:   map[string]string{"file.go": "rev-a"},
	})
	mustComplete(t, store, list[1].ID, variants.VariantOutcome{
		Status:    variants.StatusFailed,
		CostCents: 3,
		Error:     "provider timeout",
	})
	group, err := store.GetGroup(ctx, scope(), group.ID)
	if err != nil {
		t.Fatalf("get group after one failure: %v", err)
	}
	if group.Status != variants.StatusRunning {
		t.Fatalf("group status while a variant runs = %s, want running", group.Status)
	}

	mustComplete(t, store, list[2].ID, variants.VariantOutcome{
		Status:    variants.StatusSucceeded,
		CostCents: 7,
		Outputs:   map[string]string{"file.go": "rev-c"},
	})
	group, err = store.GetGroup(ctx, scope(), group.ID)
	if err != nil {
		t.Fatalf("get group after completion: %v", err)
	}
	if group.Status != variants.StatusPartial {
		t.Fatalf("group status = %s, want partial", group.Status)
	}

	first, err := store.GetVariant(ctx, scope(), list[0].ID)
	if err != nil {
		t.Fatalf("get successful variant: %v", err)
	}
	if first.Status != variants.StatusSucceeded || first.Outputs["file.go"] != "rev-a" || first.CostCents != 12 {
		t.Fatalf("successful variant was changed by sibling failure: %+v", first)
	}
	second, err := store.GetVariant(ctx, scope(), list[1].ID)
	if err != nil {
		t.Fatalf("get failed variant: %v", err)
	}
	if second.Status != variants.StatusFailed || second.Error != "provider timeout" {
		t.Fatalf("failed variant = %+v", second)
	}

	if _, completeErr := store.CompleteVariant(ctx, scope(), list[0].ID, variants.VariantOutcome{
		Status: variants.StatusFailed,
	}); !errors.Is(completeErr, variants.ErrVariantTerminal) {
		t.Fatalf("re-complete error = %v, want %v", completeErr, variants.ErrVariantTerminal)
	}
	first, err = store.GetVariant(ctx, scope(), list[0].ID)
	if err != nil {
		t.Fatalf("get variant after rejected complete: %v", err)
	}
	if first.Status != variants.StatusSucceeded || first.Outputs["file.go"] != "rev-a" {
		t.Fatalf("rejected complete changed variant: %+v", first)
	}

	allSuccess, allSuccessVariants := mustCreateGroup(t, store, []variants.VariantRequest{
		variantRequest("a", "run-a", "model-a"),
		variantRequest("b", "run-b", "model-b"),
	})
	for _, variant := range allSuccessVariants {
		mustComplete(t, store, variant.ID, variants.VariantOutcome{Status: variants.StatusSucceeded})
	}
	group, err = store.GetGroup(ctx, scope(), allSuccess.ID)
	if err != nil {
		t.Fatalf("get all-success group: %v", err)
	}
	if group.Status != variants.StatusSucceeded {
		t.Fatalf("all-success status = %s, want succeeded", group.Status)
	}

	allFailed, allFailedVariants := mustCreateGroup(t, store, []variants.VariantRequest{
		variantRequest("c", "run-c", "model-a"),
		variantRequest("d", "run-d", "model-b"),
	})
	for _, variant := range allFailedVariants {
		mustComplete(t, store, variant.ID, variants.VariantOutcome{Status: variants.StatusFailed})
	}
	group, err = store.GetGroup(ctx, scope(), allFailed.ID)
	if err != nil {
		t.Fatalf("get all-failed group: %v", err)
	}
	if group.Status != variants.StatusFailed {
		t.Fatalf("all-failed status = %s, want failed", group.Status)
	}
}

func TestCancellation(t *testing.T) {
	store, clock := newTestStore(t)
	ctx := context.Background()

	group, list := mustCreateGroup(t, store, []variants.VariantRequest{
		variantRequest("succeeded", "run-1", "model-a"),
		variantRequest("failed", "run-2", "model-b"),
		variantRequest("running", "run-3", "model-c"),
		variantRequest("pending", "run-4", "model-d"),
	})
	for i := range list {
		if _, err := store.StartVariant(ctx, scope(), list[i].ID); err != nil {
			t.Fatalf("start variant %d: %v", i, err)
		}
	}
	mustComplete(t, store, list[0].ID, variants.VariantOutcome{
		Status:  variants.StatusSucceeded,
		Outputs: map[string]string{"file.go": "rev-a"},
	})
	mustComplete(t, store, list[1].ID, variants.VariantOutcome{Status: variants.StatusFailed})

	canceled, err := store.CancelGroup(ctx, scope(), group.ID)
	if err != nil {
		t.Fatalf("cancel group: %v", err)
	}
	if len(canceled) != len(list) {
		t.Fatalf("canceled variants = %d, want %d", len(canceled), len(list))
	}
	if canceled[0].Status != variants.StatusSucceeded || canceled[0].Outputs["file.go"] != "rev-a" {
		t.Fatalf("cancel changed succeeded variant: %+v", canceled[0])
	}
	if canceled[1].Status != variants.StatusFailed {
		t.Fatalf("cancel changed failed variant: %+v", canceled[1])
	}
	for i := 2; i < len(canceled); i++ {
		if canceled[i].Status != variants.StatusCanceled {
			t.Fatalf("variant %d status = %s, want canceled", i, canceled[i].Status)
		}
	}

	group, err = store.GetGroup(ctx, scope(), group.ID)
	if err != nil {
		t.Fatalf("get group: %v", err)
	}
	if group.Status != variants.StatusPartial {
		t.Fatalf("group status = %s, want partial", group.Status)
	}
	groupUpdatedAt := group.UpdatedAt

	clock.Advance(time.Minute)
	again, err := store.CancelGroup(ctx, scope(), group.ID)
	if err != nil {
		t.Fatalf("second cancel group: %v", err)
	}
	for i := range again {
		if again[i].Status != canceled[i].Status {
			t.Fatalf("second cancel changed variant %d: %s -> %s", i, canceled[i].Status, again[i].Status)
		}
		if !again[i].UpdatedAt.Equal(canceled[i].UpdatedAt) {
			t.Fatalf("second cancel changed timestamp %d", i)
		}
	}
	group, err = store.GetGroup(ctx, scope(), group.ID)
	if err != nil {
		t.Fatalf("get group after second cancel: %v", err)
	}
	if !group.UpdatedAt.Equal(groupUpdatedAt) {
		t.Fatalf("second cancel changed group timestamp: %v -> %v", groupUpdatedAt, group.UpdatedAt)
	}

	if _, cancelErr := store.CancelVariant(ctx, scope(), list[0].ID); !errors.Is(cancelErr, variants.ErrVariantTerminal) {
		t.Fatalf("cancel succeeded error = %v, want %v", cancelErr, variants.ErrVariantTerminal)
	}
	noop, err := store.CancelVariant(ctx, scope(), list[3].ID)
	if err != nil {
		t.Fatalf("cancel canceled variant: %v", err)
	}
	if noop.Status != variants.StatusCanceled {
		t.Fatalf("idempotent cancel status = %s, want canceled", noop.Status)
	}

	allCanceled, allCanceledVariants := mustCreateGroup(t, store, []variants.VariantRequest{
		variantRequest("one", "run-5", "model-a"),
		variantRequest("two", "run-6", "model-b"),
	})
	canceled, err = store.CancelGroup(ctx, scope(), allCanceled.ID)
	if err != nil {
		t.Fatalf("cancel pending group: %v", err)
	}
	if len(canceled) != len(allCanceledVariants) {
		t.Fatalf("canceled pending variants = %d", len(canceled))
	}
	for i := range canceled {
		if canceled[i].Status != variants.StatusCanceled {
			t.Fatalf("pending cancel status %d = %s", i, canceled[i].Status)
		}
	}
	group, err = store.GetGroup(ctx, scope(), allCanceled.ID)
	if err != nil {
		t.Fatalf("get canceled group: %v", err)
	}
	if group.Status != variants.StatusCanceled {
		t.Fatalf("all-canceled status = %s, want canceled", group.Status)
	}
}

func TestScopeIsolation(t *testing.T) {
	store, _ := newTestStore(t)
	ctx := context.Background()

	group, list := mustCreateGroup(t, store, []variants.VariantRequest{
		variantRequest("one", "run-1", "model-a"),
		variantRequest("two", "run-2", "model-b"),
	})
	mustComplete(t, store, list[0].ID, variants.VariantOutcome{Status: variants.StatusSucceeded})
	fusion, err := store.Fuse(ctx, &variants.FusionRequest{
		TenantID:    tenantID,
		WorkspaceID: workspaceID,
		GroupID:     group.ID,
		ParentIDs:   []string{list[0].ID, list[1].ID},
	})
	// The second parent has not succeeded yet, so the fusion is rejected.
	if !errors.Is(err, variants.ErrInvalidFusion) {
		t.Fatalf("fusion with pending parent error = %v, want %v", err, variants.ErrInvalidFusion)
	}
	if fusion != nil {
		t.Fatalf("rejected fusion = %+v, want nil", fusion)
	}
	mustComplete(t, store, list[1].ID, variants.VariantOutcome{Status: variants.StatusSucceeded})
	fusion, err = store.Fuse(ctx, &variants.FusionRequest{
		TenantID:    tenantID,
		WorkspaceID: workspaceID,
		GroupID:     group.ID,
		ParentIDs:   []string{list[0].ID, list[1].ID},
	})
	if err != nil {
		t.Fatalf("fusion for scope test: %v", err)
	}

	otherTenant := variants.Scope{TenantID: "tenant-2", WorkspaceID: workspaceID}
	otherWorkspace := variants.Scope{TenantID: tenantID, WorkspaceID: "workspace-2"}
	tenantOnly := variants.Scope{TenantID: tenantID}
	for name, checkScope := range map[string]variants.Scope{
		"other tenant":      otherTenant,
		"other workspace":   otherWorkspace,
		"tenant without ws": tenantOnly,
	} {
		if _, groupErr := store.GetGroup(ctx, checkScope, group.ID); !errors.Is(groupErr, variants.ErrGroupNotFound) {
			t.Fatalf("%s get group error = %v, want %v", name, groupErr, variants.ErrGroupNotFound)
		}
		if _, variantErr := store.GetVariant(ctx, checkScope, list[0].ID); !errors.Is(variantErr, variants.ErrVariantNotFound) {
			t.Fatalf("%s get variant error = %v, want %v", name, variantErr, variants.ErrVariantNotFound)
		}
		if _, listErr := store.ListVariants(ctx, checkScope, group.ID); !errors.Is(listErr, variants.ErrGroupNotFound) {
			t.Fatalf("%s list variants error = %v, want %v", name, listErr, variants.ErrGroupNotFound)
		}
		if _, compareErr := store.Compare(ctx, checkScope, group.ID); !errors.Is(compareErr, variants.ErrGroupNotFound) {
			t.Fatalf("%s compare error = %v, want %v", name, compareErr, variants.ErrGroupNotFound)
		}
		if _, fusionErr := store.GetFusion(ctx, checkScope, fusion.ID); !errors.Is(fusionErr, variants.ErrFusionNotFound) {
			t.Fatalf("%s get fusion error = %v, want %v", name, fusionErr, variants.ErrFusionNotFound)
		}
		if _, fusionsErr := store.ListFusions(ctx, checkScope, group.ID); !errors.Is(fusionsErr, variants.ErrGroupNotFound) {
			t.Fatalf("%s list fusions error = %v, want %v", name, fusionsErr, variants.ErrGroupNotFound)
		}
	}

	other, err := store.CreateGroup(ctx, &variants.CreateGroupRequest{
		TenantID:    tenantID,
		WorkspaceID: "workspace-2",
		Variants:    []variants.VariantRequest{variantRequest("other", "run-9", "model-a")},
	})
	if err != nil {
		t.Fatalf("create other-workspace group: %v", err)
	}
	groups, err := store.ListGroups(ctx, scope())
	if err != nil {
		t.Fatalf("list scoped groups: %v", err)
	}
	if len(groups) != 1 || groups[0].ID != group.ID {
		t.Fatalf("scoped groups = %+v", groups)
	}
	otherGroups, err := store.ListGroups(ctx, otherWorkspace)
	if err != nil {
		t.Fatalf("list other-workspace groups: %v", err)
	}
	if len(otherGroups) != 1 || otherGroups[0].ID != other.ID {
		t.Fatalf("other-workspace groups = %+v", otherGroups)
	}
}
