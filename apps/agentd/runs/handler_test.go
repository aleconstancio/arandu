package runs_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/urupedev/arandu/v2/apps/agentd/runs"
	"github.com/urupedev/arandu/v2/behavior/run"
)

func TestCreateGetCancelResume(t *testing.T) {
	e := newTestEnv(t)

	created := createViaAPI(t, e, tenantA, map[string]any{
		"kind":  "goal",
		"input": map[string]any{"prompt": "hello"},
	})
	if created.ID == "" {
		t.Fatal("create: empty run id")
	}
	if created.Status != run.StatusQueued {
		t.Errorf("create: status = %q, want queued", created.Status)
	}
	if created.TenantID != tenantA {
		t.Errorf("create: tenant = %q, want %q", created.TenantID, tenantA)
	}

	rec := e.do(t, tenantA, http.MethodGet, "/v1/runs/"+created.ID, nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("get: status %d body %s", rec.Code, rec.Body.String())
	}
	got := decodeRun(t, rec)
	if got.ID != created.ID || got.Status != run.StatusQueued {
		t.Errorf("get: run = %+v", got)
	}

	// Pausing is a worker-side transition; resume is the API under test.
	if _, err := e.store.Transition(context.Background(), tenantA, created.ID, run.StatusWaiting); err != nil {
		t.Fatalf("pause run: %v", err)
	}
	rec = e.do(t, tenantA, http.MethodPost, "/v1/runs/"+created.ID+"/resume", map[string]any{}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("resume: status %d body %s", rec.Code, rec.Body.String())
	}
	resumed := decodeRun(t, rec)
	if resumed.Status != run.StatusQueued {
		t.Errorf("resume: status = %q, want queued", resumed.Status)
	}

	rec = e.do(t, tenantA, http.MethodPost, "/v1/runs/"+created.ID+"/cancel", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("cancel: status %d body %s", rec.Code, rec.Body.String())
	}
	canceled := decodeRun(t, rec)
	if canceled.Status != run.StatusCanceled {
		t.Errorf("cancel: status = %q, want canceled", canceled.Status)
	}

	// Cancel is idempotent and does not append a duplicate event.
	rec = e.do(t, tenantA, http.MethodPost, "/v1/runs/"+created.ID+"/cancel", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("repeat cancel: status %d body %s", rec.Code, rec.Body.String())
	}
	if got := decodeRun(t, rec); got.Status != run.StatusCanceled {
		t.Errorf("repeat cancel: status = %q, want canceled", got.Status)
	}
	types := eventTypes(t, e, tenantA, created.ID)
	canceledEvents := 0
	for _, eventType := range types {
		if eventType == "run.canceled" {
			canceledEvents++
		}
	}
	if canceledEvents != 1 {
		t.Errorf("cancel events = %d, want 1 (types %v)", canceledEvents, types)
	}

	// Canceled is terminal; resume must refuse it.
	rec = e.do(t, tenantA, http.MethodPost, "/v1/runs/"+created.ID+"/resume", map[string]any{}, nil)
	wantError(t, rec, http.StatusConflict, "RUN_TERMINAL")
}

func TestCreateIdempotency(t *testing.T) {
	e := newTestEnv(t)
	body := map[string]any{"kind": "goal", "input": map[string]any{"n": 1}}

	rec := e.do(t, tenantA, http.MethodPost, "/v1/runs", body, map[string]string{
		"Idempotency-Key": "create-1",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("first create: status %d body %s", rec.Code, rec.Body.String())
	}
	first := decodeRun(t, rec)

	rec = e.do(t, tenantA, http.MethodPost, "/v1/runs", body, map[string]string{
		"Idempotency-Key": "create-1",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("replay: status %d body %s", rec.Code, rec.Body.String())
	}
	replayed := decodeRun(t, rec)
	if replayed.ID != first.ID {
		t.Errorf("replay id = %q, want %q", replayed.ID, first.ID)
	}
	if got := rec.Header().Get("Idempotency-Replayed"); got != "true" {
		t.Errorf("Idempotency-Replayed = %q, want true", got)
	}

	rec = e.do(t, tenantA, http.MethodPost, "/v1/runs", map[string]any{
		"kind":  "goal",
		"input": map[string]any{"n": 2},
	}, map[string]string{"Idempotency-Key": "create-1"})
	wantError(t, rec, http.StatusConflict, "IDEMPOTENCY_CONFLICT")

	// The same key in another tenant is a different namespace.
	rec = e.do(t, tenantB, http.MethodPost, "/v1/runs", body, map[string]string{
		"Idempotency-Key": "create-1",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("cross-tenant create: status %d body %s", rec.Code, rec.Body.String())
	}
	if other := decodeRun(t, rec); other.ID == first.ID {
		t.Error("cross-tenant idempotency reused a run from another tenant")
	}

	// The body key works when the header is absent.
	rec = e.do(t, tenantA, http.MethodPost, "/v1/runs", map[string]any{
		"kind":            "goal",
		"input":           map[string]any{"n": 1},
		"idempotency_key": "create-1",
	}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("body idempotency key: status %d body %s", rec.Code, rec.Body.String())
	}
	if got := decodeRun(t, rec); got.ID != first.ID {
		t.Errorf("body idempotency key id = %q, want %q", got.ID, first.ID)
	}

	rec = e.do(t, tenantA, http.MethodPost, "/v1/runs", map[string]any{
		"idempotency_key": "body-key",
	}, map[string]string{"Idempotency-Key": "header-key"})
	wantError(t, rec, http.StatusBadRequest, "IDEMPOTENCY_KEY_CONFLICT")
}

func TestTenantIsolation(t *testing.T) {
	e := newTestEnv(t)
	created := createViaAPI(t, e, tenantA, map[string]any{"kind": "goal"})

	cases := []struct {
		method string
		path   string
		body   any
	}{
		{http.MethodGet, "/v1/runs/" + created.ID, nil},
		{http.MethodPost, "/v1/runs/" + created.ID + "/cancel", nil},
		{http.MethodPost, "/v1/runs/" + created.ID + "/resume", map[string]any{}},
		{http.MethodGet, "/v1/runs/" + created.ID + "/checkpoints", nil},
		{http.MethodGet, "/v1/runs/" + created.ID + "/events?after_sequence=0", nil},
	}
	for _, tc := range cases {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			rec := e.do(t, tenantB, tc.method, tc.path, tc.body, map[string]string{
				"Accept": "application/json",
			})
			wantError(t, rec, http.StatusNotFound, "RUN_NOT_FOUND")
		})
	}

	rec := e.do(t, tenantA, http.MethodPost, "/v1/runs", map[string]any{
		"tenant_id": tenantB,
		"kind":      "goal",
	}, nil)
	wantError(t, rec, http.StatusForbidden, "TENANT_MISMATCH")

	rec = e.do(t, tenantA, http.MethodGet, "/v1/runs/"+created.ID, nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("owner get after cross-tenant attempts: status %d body %s", rec.Code, rec.Body.String())
	}

	rec = e.do(t, "-", http.MethodGet, "/v1/runs/"+created.ID, nil, nil)
	wantError(t, rec, http.StatusUnauthorized, "ORGANIZATION_REQUIRED")
}

func TestValidationAndMethodErrors(t *testing.T) {
	e := newTestEnv(t)

	t.Run("invalid json", func(t *testing.T) {
		rec := e.do(t, tenantA, http.MethodPost, "/v1/runs", `{"kind":`, nil)
		wantError(t, rec, http.StatusBadRequest, "INVALID_JSON")
	})

	t.Run("empty body", func(t *testing.T) {
		rec := e.do(t, tenantA, http.MethodPost, "/v1/runs", nil, nil)
		wantError(t, rec, http.StatusBadRequest, "INVALID_JSON")
	})

	t.Run("negative max attempts", func(t *testing.T) {
		rec := e.do(t, tenantA, http.MethodPost, "/v1/runs", map[string]any{
			"max_attempts": -1,
		}, nil)
		wantError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
	})

	t.Run("body too large", func(t *testing.T) {
		rec := e.do(t, tenantA, http.MethodPost, "/v1/runs", strings.Repeat("a", 1<<20+1), nil)
		wantError(t, rec, http.StatusRequestEntityTooLarge, "REQUEST_TOO_LARGE")
	})

	t.Run("idempotency key too long", func(t *testing.T) {
		rec := e.do(t, tenantA, http.MethodPost, "/v1/runs", map[string]any{}, map[string]string{
			"Idempotency-Key": strings.Repeat("k", 256),
		})
		wantError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
	})

	t.Run("unknown run", func(t *testing.T) {
		rec := e.do(t, tenantA, http.MethodGet, "/v1/runs/run_missing", nil, nil)
		wantError(t, rec, http.StatusNotFound, "RUN_NOT_FOUND")
	})

	t.Run("unsupported method", func(t *testing.T) {
		rec := e.do(t, tenantA, http.MethodPut, "/v1/runs", map[string]any{}, nil)
		wantError(t, rec, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED")
	})

	t.Run("unknown endpoint", func(t *testing.T) {
		rec := e.do(t, tenantA, http.MethodGet, "/v1/runs/run_missing/unknown", nil, nil)
		wantError(t, rec, http.StatusNotFound, "NOT_FOUND")
	})

	t.Run("steer not implemented", func(t *testing.T) {
		created := createViaAPI(t, e, tenantA, map[string]any{"kind": "goal"})
		rec := e.do(t, tenantA, http.MethodPost, "/v1/runs/"+created.ID+"/steer", map[string]any{
			"instruction": "focus on tests",
		}, nil)
		wantError(t, rec, http.StatusNotImplemented, "NOT_IMPLEMENTED")
	})

	t.Run("steer invalid json", func(t *testing.T) {
		created := createViaAPI(t, e, tenantA, map[string]any{"kind": "goal"})
		rec := e.do(t, tenantA, http.MethodPost, "/v1/runs/"+created.ID+"/steer", `{`, nil)
		wantError(t, rec, http.StatusBadRequest, "INVALID_JSON")
	})

	t.Run("resume invalid json", func(t *testing.T) {
		created := createViaAPI(t, e, tenantA, map[string]any{"kind": "goal"})
		rec := e.do(t, tenantA, http.MethodPost, "/v1/runs/"+created.ID+"/resume", `{`, nil)
		wantError(t, rec, http.StatusBadRequest, "INVALID_JSON")
	})

	t.Run("events invalid sequence", func(t *testing.T) {
		created := createViaAPI(t, e, tenantA, map[string]any{"kind": "goal"})
		rec := e.do(t, tenantA, http.MethodGet,
			"/v1/runs/"+created.ID+"/events?after_sequence=-1", nil,
			map[string]string{"Accept": "application/json"})
		wantError(t, rec, http.StatusBadRequest, "INVALID_SEQUENCE")
	})

	t.Run("events invalid limit", func(t *testing.T) {
		created := createViaAPI(t, e, tenantA, map[string]any{"kind": "goal"})
		rec := e.do(t, tenantA, http.MethodGet,
			"/v1/runs/"+created.ID+"/events?limit=0", nil,
			map[string]string{"Accept": "application/json"})
		wantError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
	})

	t.Run("events invalid follow", func(t *testing.T) {
		created := createViaAPI(t, e, tenantA, map[string]any{"kind": "goal"})
		rec := e.do(t, tenantA, http.MethodGet,
			"/v1/runs/"+created.ID+"/events?follow=maybe", nil,
			map[string]string{"Accept": "text/event-stream"})
		wantError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
	})

	t.Run("checkpoints empty list", func(t *testing.T) {
		created := createViaAPI(t, e, tenantA, map[string]any{"kind": "goal"})
		rec := e.do(t, tenantA, http.MethodGet, "/v1/runs/"+created.ID+"/checkpoints", nil, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("checkpoints: status %d body %s", rec.Code, rec.Body.String())
		}
		var checkpoints []run.Checkpoint
		if err := json.Unmarshal(rec.Body.Bytes(), &checkpoints); err != nil {
			t.Fatalf("decode checkpoints: %v", err)
		}
		if checkpoints == nil || len(checkpoints) != 0 {
			t.Errorf("checkpoints = %v, want empty array", checkpoints)
		}
	})
}

func TestCursorEvents(t *testing.T) {
	e := newTestEnv(t)
	created := createDirect(t, e, tenantA, "goal")
	for i := 1; i <= 3; i++ {
		appendDirect(t, e, tenantA, created.ID, "run.delta", map[string]int{"n": i})
	}

	rec := e.do(t, tenantA, http.MethodGet,
		"/v1/runs/"+created.ID+"/events?after_sequence=1&limit=1", nil,
		map[string]string{"Accept": "application/json"})
	if rec.Code != http.StatusOK {
		t.Fatalf("events page: status %d body %s", rec.Code, rec.Body.String())
	}
	var page runs.EventPage
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
		t.Fatalf("decode event page: %v", err)
	}
	if page.RunID != created.ID {
		t.Errorf("page run id = %q, want %q", page.RunID, created.ID)
	}
	if len(page.Events) != 1 || page.Events[0].Sequence != 2 {
		t.Fatalf("page events = %+v, want sequence 2 only", page.Events)
	}
	if page.NextSequence != 2 || !page.HasMore {
		t.Errorf("page next=%d has_more=%v, want 2 true", page.NextSequence, page.HasMore)
	}

	rec = e.do(t, tenantA, http.MethodGet,
		"/v1/runs/"+created.ID+"/events?after_sequence=2", nil,
		map[string]string{"Accept": "application/json"})
	if rec.Code != http.StatusOK {
		t.Fatalf("events tail: status %d body %s", rec.Code, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
		t.Fatalf("decode event page: %v", err)
	}
	if len(page.Events) != 1 || page.Events[0].Sequence != 3 {
		t.Errorf("tail events = %+v, want sequence 3 only", page.Events)
	}
	if page.NextSequence != 3 || page.HasMore {
		t.Errorf("tail next=%d has_more=%v, want 3 false", page.NextSequence, page.HasMore)
	}
}
