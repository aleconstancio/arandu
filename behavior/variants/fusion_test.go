package variants_test

import (
	"context"
	"errors"
	"maps"
	"testing"

	"github.com/urupedev/arandu/v2/behavior/variants"
)

func TestFusionProvenance(t *testing.T) {
	store, _ := newTestStore(t)
	ctx := context.Background()

	group, list := mustCreateGroup(t, store, []variants.VariantRequest{
		variantRequest("first", "run-1", "model-a"),
		variantRequest("second", "run-2", "model-b"),
		variantRequest("failed", "run-3", "model-c"),
	})
	mustComplete(t, store, list[0].ID, variants.VariantOutcome{
		Status:    variants.StatusSucceeded,
		CostCents: 11,
		Outputs:   map[string]string{"main.go": "rev-a", "test.go": "rev-t"},
	})
	mustComplete(t, store, list[1].ID, variants.VariantOutcome{
		Status:    variants.StatusSucceeded,
		CostCents: 22,
		Outputs:   map[string]string{"main.go": "rev-b"},
	})
	mustComplete(t, store, list[2].ID, variants.VariantOutcome{
		Status: variants.StatusFailed,
		Error:  "compile error",
	})

	groupBefore, err := store.GetGroup(ctx, scope(), group.ID)
	if err != nil {
		t.Fatalf("get group before fusion: %v", err)
	}

	fusion, err := store.Fuse(ctx, &variants.FusionRequest{
		TenantID:    tenantID,
		WorkspaceID: workspaceID,
		GroupID:     group.ID,
		Label:       "human-selected",
		ParentIDs:   []string{list[0].ID, list[1].ID},
		Outputs:     map[string]string{"main.go": "rev-fused"},
		Note:        "keep first implementation with second's tests",
	})
	if err != nil {
		t.Fatalf("fuse: %v", err)
	}
	if fusion.ID == "" || fusion.GroupID != group.ID || fusion.Label != "human-selected" {
		t.Fatalf("fusion = %+v", fusion)
	}
	if fusion.Note != "keep first implementation with second's tests" {
		t.Fatalf("fusion note = %q", fusion.Note)
	}
	if !maps.Equal(fusion.Outputs, map[string]string{"main.go": "rev-fused"}) {
		t.Fatalf("fusion outputs = %+v", fusion.Outputs)
	}
	if len(fusion.Parents) != 2 {
		t.Fatalf("fusion parents = %d, want 2", len(fusion.Parents))
	}

	firstParent := fusion.Parents[0]
	if firstParent.VariantID != list[0].ID ||
		firstParent.RunID != "run-1" ||
		firstParent.Label != "first" ||
		firstParent.Status != variants.StatusSucceeded ||
		firstParent.Provider != "test-provider" ||
		firstParent.Model != "model-a" ||
		firstParent.Prompt != list[0].Prompt ||
		firstParent.CostCents != 11 {
		t.Fatalf("first parent provenance = %+v", firstParent)
	}
	if !maps.Equal(firstParent.Outputs, map[string]string{"main.go": "rev-a", "test.go": "rev-t"}) {
		t.Fatalf("first parent outputs = %+v", firstParent.Outputs)
	}
	if fusion.Parents[1].VariantID != list[1].ID || fusion.Parents[1].CostCents != 22 {
		t.Fatalf("second parent provenance = %+v", fusion.Parents[1])
	}

	storedFusion, err := store.GetFusion(ctx, scope(), fusion.ID)
	if err != nil {
		t.Fatalf("get fusion: %v", err)
	}
	if storedFusion.ID != fusion.ID || len(storedFusion.Parents) != 2 {
		t.Fatalf("stored fusion = %+v", storedFusion)
	}
	fusions, err := store.ListFusions(ctx, scope(), group.ID)
	if err != nil {
		t.Fatalf("list fusions: %v", err)
	}
	if len(fusions) != 1 || fusions[0].ID != fusion.ID {
		t.Fatalf("listed fusions = %+v", fusions)
	}

	// Fusion snapshots provenance and never rewrites parent variants.
	firstVariant, err := store.GetVariant(ctx, scope(), list[0].ID)
	if err != nil {
		t.Fatalf("get first variant: %v", err)
	}
	if !maps.Equal(firstVariant.Outputs, map[string]string{"main.go": "rev-a", "test.go": "rev-t"}) {
		t.Fatalf("fusion changed first variant outputs: %+v", firstVariant.Outputs)
	}
	secondVariant, err := store.GetVariant(ctx, scope(), list[1].ID)
	if err != nil {
		t.Fatalf("get second variant: %v", err)
	}
	if !maps.Equal(secondVariant.Outputs, map[string]string{"main.go": "rev-b"}) {
		t.Fatalf("fusion changed second variant outputs: %+v", secondVariant.Outputs)
	}
	groupAfter, err := store.GetGroup(ctx, scope(), group.ID)
	if err != nil {
		t.Fatalf("get group after fusion: %v", err)
	}
	if groupAfter.Status != groupBefore.Status {
		t.Fatalf("fusion changed group status: %s -> %s", groupBefore.Status, groupAfter.Status)
	}

	// Returned records are copies, including nested parent outputs.
	fusion.Outputs["main.go"] = "mutated"
	fusion.Parents[0].Outputs["main.go"] = "mutated"
	storedFusion, err = store.GetFusion(ctx, scope(), fusion.ID)
	if err != nil {
		t.Fatalf("get fusion after mutation: %v", err)
	}
	if storedFusion.Outputs["main.go"] != "rev-fused" ||
		storedFusion.Parents[0].Outputs["main.go"] != "rev-a" {
		t.Fatalf("fusion shares maps with store: %+v", storedFusion)
	}
}

func TestFusionValidation(t *testing.T) {
	store, _ := newTestStore(t)
	ctx := context.Background()

	group, list := mustCreateGroup(t, store, []variants.VariantRequest{
		variantRequest("first", "run-1", "model-a"),
		variantRequest("second", "run-2", "model-b"),
		variantRequest("failed", "run-3", "model-c"),
		variantRequest("pending", "run-4", "model-d"),
	})
	mustComplete(t, store, list[0].ID, variants.VariantOutcome{Status: variants.StatusSucceeded})
	mustComplete(t, store, list[1].ID, variants.VariantOutcome{Status: variants.StatusSucceeded})
	mustComplete(t, store, list[2].ID, variants.VariantOutcome{Status: variants.StatusFailed})

	otherGroup, otherList := mustCreateGroup(t, store, []variants.VariantRequest{
		variantRequest("other", "run-9", "model-a"),
		variantRequest("other-two", "run-10", "model-b"),
	})
	for i := range otherList {
		mustComplete(t, store, otherList[i].ID, variants.VariantOutcome{Status: variants.StatusSucceeded})
	}

	base := variants.FusionRequest{
		TenantID:    tenantID,
		WorkspaceID: workspaceID,
		GroupID:     group.ID,
		ParentIDs:   []string{list[0].ID, list[1].ID},
	}
	tests := []struct {
		name   string
		mutate func(*variants.FusionRequest)
		want   error
	}{
		{
			name: "missing tenant",
			mutate: func(req *variants.FusionRequest) {
				req.TenantID = ""
			},
			want: variants.ErrInvalidScope,
		},
		{
			name: "missing group",
			mutate: func(req *variants.FusionRequest) {
				req.GroupID = ""
			},
			want: variants.ErrInvalidFusion,
		},
		{
			name: "unknown group",
			mutate: func(req *variants.FusionRequest) {
				req.GroupID = "missing"
			},
			want: variants.ErrGroupNotFound,
		},
		{
			name: "single parent",
			mutate: func(req *variants.FusionRequest) {
				req.ParentIDs = []string{list[0].ID}
			},
			want: variants.ErrInvalidFusion,
		},
		{
			name: "repeated parent",
			mutate: func(req *variants.FusionRequest) {
				req.ParentIDs = []string{list[0].ID, list[0].ID}
			},
			want: variants.ErrInvalidFusion,
		},
		{
			name: "empty parent",
			mutate: func(req *variants.FusionRequest) {
				req.ParentIDs = []string{list[0].ID, ""}
			},
			want: variants.ErrInvalidFusion,
		},
		{
			name: "unknown parent",
			mutate: func(req *variants.FusionRequest) {
				req.ParentIDs = []string{list[0].ID, "missing"}
			},
			want: variants.ErrVariantNotFound,
		},
		{
			name: "failed parent",
			mutate: func(req *variants.FusionRequest) {
				req.ParentIDs = []string{list[0].ID, list[2].ID}
			},
			want: variants.ErrInvalidFusion,
		},
		{
			name: "pending parent",
			mutate: func(req *variants.FusionRequest) {
				req.ParentIDs = []string{list[0].ID, list[3].ID}
			},
			want: variants.ErrInvalidFusion,
		},
		{
			name: "parent from another group",
			mutate: func(req *variants.FusionRequest) {
				req.ParentIDs = []string{list[0].ID, otherList[0].ID}
			},
			want: variants.ErrVariantNotFound,
		},
		{
			name: "other tenant",
			mutate: func(req *variants.FusionRequest) {
				req.TenantID = "tenant-2"
			},
			want: variants.ErrGroupNotFound,
		},
		{
			name: "other workspace",
			mutate: func(req *variants.FusionRequest) {
				req.WorkspaceID = "workspace-2"
			},
			want: variants.ErrGroupNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := base
			req.ParentIDs = append([]string(nil), base.ParentIDs...)
			tt.mutate(&req)
			fusion, err := store.Fuse(ctx, &req)
			if !errors.Is(err, tt.want) {
				t.Fatalf("fuse error = %v, want %v", err, tt.want)
			}
			if fusion != nil {
				t.Fatalf("rejected fusion = %+v, want nil", fusion)
			}
		})
	}

	fusions, err := store.ListFusions(ctx, scope(), group.ID)
	if err != nil {
		t.Fatalf("list fusions: %v", err)
	}
	if len(fusions) != 0 {
		t.Fatalf("rejected fusions were stored: %d", len(fusions))
	}
	otherFusions, err := store.ListFusions(ctx, scope(), otherGroup.ID)
	if err != nil {
		t.Fatalf("list other-group fusions: %v", err)
	}
	if len(otherFusions) != 0 {
		t.Fatalf("other group has fusions: %d", len(otherFusions))
	}

	fusion, err := store.Fuse(ctx, &base)
	if err != nil {
		t.Fatalf("valid fusion: %v", err)
	}
	if len(fusion.Parents) != 2 {
		t.Fatalf("valid fusion parents = %d", len(fusion.Parents))
	}
}
