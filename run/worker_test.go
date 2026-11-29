package run_test

import (
	"context"
	"testing"
	"time"

	"github.com/aleconstancio/arandu"
	"github.com/aleconstancio/arandu/run"
)

func TestWorkerProcessOneAndArtifacts(t *testing.T) {
	ctx := context.Background()
	st := run.NewMemoryStore()

	created, err := st.Create(ctx, &run.CreateRequest{
		TenantID: "t1",
		Kind:     "legal-review",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	w := run.NewWorker(st,
		run.WithWorkerID("worker-1"),
		run.WithWorkerLeaseTTL(5*time.Second),
		run.WithWorkerTenants("t1"),
	)
	w.Register("legal-review", func(ctx context.Context, r *run.Run) error {
		if _, putErr := st.PutArtifact(ctx, r.TenantID, run.Artifact{
			ID:        "art-memo-1",
			RunID:     r.ID,
			TenantID:  r.TenantID,
			Name:      "Contract Risk Memo",
			MediaType: "text/markdown",
			Status:    arandu.ArtifactDraft,
			Body:      []byte("Clause 4.2 requires indemnity [clm-1]."),
		}); putErr != nil {
			return putErr
		}
		return st.AddUsage(ctx, r.TenantID, r.ID, arandu.Usage{
			InputTokens:    120,
			OutputTokens:   45,
			TotalTokens:    165,
			CostMicroCents: 25_000,
		})
	})

	processed, err := w.ProcessOne(ctx, "t1")
	if err != nil {
		t.Fatalf("ProcessOne: %v", err)
	}
	if !processed {
		t.Fatal("expected worker to process queued run")
	}

	got, err := st.Get(ctx, "t1", created.Run.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Status != run.StatusDone {
		t.Fatalf("expected StatusDone, got %s", got.Status)
	}
	if got.CostMicroCents != 25_000 || got.CostCents != 2 {
		t.Fatalf("expected 25000 micro-cents (2 cents), got %d (%d)", got.CostMicroCents, got.CostCents)
	}

	arts, err := st.ListArtifacts(ctx, "t1", created.Run.ID)
	if err != nil || len(arts) != 1 || arts[0].Version != 1 {
		t.Fatalf("unexpected artifacts: %+v err=%v", arts, err)
	}
}

func TestWorkerHandlesApprovalSuspension(t *testing.T) {
	ctx := context.Background()
	st := run.NewMemoryStore()

	created, err := st.Create(ctx, &run.CreateRequest{
		TenantID: "t1",
		Kind:     "hitl-task",
	})
	if err != nil {
		t.Fatal(err)
	}

	w := run.NewWorker(st, run.WithWorkerID("worker-2"), run.WithWorkerTenants("t1"))
	w.Register("hitl-task", func(_ context.Context, _ *run.Run) error {
		return arandu.ErrApprovalRequired
	})

	processed, err := w.ProcessOne(ctx, "t1")
	if err != nil {
		t.Fatalf("ProcessOne: %v", err)
	}
	if !processed {
		t.Fatal("expected worker to process run")
	}

	got, err := st.Get(ctx, "t1", created.Run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != run.StatusBlocked {
		t.Fatalf("expected StatusBlocked on ErrApprovalRequired, got %s", got.Status)
	}

	// Empty queue returns processed=false, err=nil.
	processed, err = w.ProcessOne(ctx, "t1")
	if err != nil || processed {
		t.Fatalf("expected empty queue (false, nil), got (%v, %v)", processed, err)
	}
}
