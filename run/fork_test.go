package run

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/aleconstancio/probat"
)

func TestForkApprovalAndPatchState(t *testing.T) {
	ctx := context.Background()
	st := NewMemoryStore()
	res, err := st.Create(ctx, &CreateRequest{
		TenantID: "t1",
		Kind:     "agent",
		State:    json.RawMessage(`{"step":1}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	cp, err := st.SaveCheckpoint(ctx, "t1", &Checkpoint{
		RunID: res.Run.ID,
		State: json.RawMessage(`{"step":2}`),
	})
	if err != nil {
		t.Fatal(err)
	}

	forked, err := st.Fork(ctx, "t1", res.Run.ID, cp.ID, ForkRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if forked.ParentRunID != res.Run.ID || forked.ForkedFromCheckpointID != cp.ID {
		t.Fatalf("unexpected fork lineage: %+v", forked)
	}
	if string(forked.State) != `{"step":2}` {
		t.Fatalf("forked state = %s", string(forked.State))
	}

	ap, err := st.RequestApproval(ctx, "t1", res.Run.ID, Approval{
		CallID:   "c1",
		ToolName: "send_email",
		Reason:   "tainted",
	})
	if err != nil {
		t.Fatal(err)
	}
	got, _ := st.Get(ctx, "t1", res.Run.ID)
	if got.Status != StatusBlocked {
		t.Fatalf("status = %s, want blocked", got.Status)
	}

	got, err = st.SubmitApproval(ctx, "t1", res.Run.ID, ApprovalDecision{
		ApprovalID: ap.ID,
		Approved:   true,
		DecidedBy:  "u1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != StatusQueued {
		t.Fatalf("status after approval = %s, want queued", got.Status)
	}

	ver, state, err := st.PatchState(ctx, "t1", res.Run.ID, probat.StatePatch{
		BaseVersion: 0,
		Ops:         []probat.PatchOp{{Op: probat.PatchReplace, Path: "/step", Value: json.RawMessage(`3`)}},
	})
	if err != nil || ver != 1 {
		t.Fatalf("PatchState failed: ver=%d err=%v", ver, err)
	}
	if string(state) != `{"step":3}` {
		t.Fatalf("patched state = %s", string(state))
	}
	if _, _, err := st.PatchState(ctx, "t1", res.Run.ID, probat.StatePatch{BaseVersion: 0}); !errors.Is(err, probat.ErrConflict) {
		t.Fatalf("expected ErrConflict on stale version, got %v", err)
	}
}
