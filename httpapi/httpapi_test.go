package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aleconstancio/probat"
	"github.com/aleconstancio/probat/httpapi"
	"github.com/aleconstancio/probat/run"
)

func TestHTTPAPIFailClosedAndSSESeqAndActions(t *testing.T) {
	st := run.NewMemoryStore()

	// Nil ScopeResolver fails closed with 401.
	unauth := httpapi.NewServer(httpapi.ServerConfig{Runs: st})
	rr := httptest.NewRecorder()
	unauth.ServeHTTP(rr, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/runs/x", nil))
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without scope resolver, got %d", rr.Code)
	}

	srv := httpapi.NewServer(httpapi.ServerConfig{
		Runs: st,
		ScopeResolver: func(r *http.Request) (probat.Scope, error) {
			return probat.Scope{TenantID: r.Header.Get("X-Tenant-ID"), ActorID: "u1"}, nil
		},
	})

	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/v1/runs", bytes.NewBufferString(`{"kind":"agent","state":{"count":1}}`))
	req.Header.Set("X-Tenant-ID", "t1")
	rr = httptest.NewRecorder()
	srv.ServeHTTP(rr, req)
	if rr.Code != http.StatusCreated {
		t.Fatalf("create status = %d: %s", rr.Code, rr.Body.String())
	}
	var created run.Run
	_ = json.Unmarshal(rr.Body.Bytes(), &created)

	_, _ = st.AppendEvent(context.Background(), "t1", &run.Event{
		RunID:   created.ID,
		Type:    string(probat.EventStepStarted),
		Payload: json.RawMessage(`{"content":"hi"}`),
	})

	// SSE stream includes both `id:` line and `"seq"` in JSON, honoring Last-Event-ID.
	sseReq := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/runs/"+created.ID+"/events", nil)
	sseReq.Header.Set("X-Tenant-ID", "t1")
	rr = httptest.NewRecorder()
	srv.ServeHTTP(rr, sseReq)
	if rr.Code != http.StatusOK {
		t.Fatalf("sse status = %d", rr.Code)
	}
	body := rr.Body.String()
	if !strings.Contains(body, "id: 1\n") || !strings.Contains(body, `"seq":1`) {
		t.Fatalf("expected id: 1 and seq:1 in SSE output, got:\n%s", body)
	}

	// Patch state with optimistic concurrency.
	patchReq := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/v1/runs/"+created.ID+"/actions",
		bytes.NewBufferString(`{"type":"patch_state","patch":{"base_version":0,"ops":[{"op":"replace","path":"/count","value":2}]}}`))
	patchReq.Header.Set("X-Tenant-ID", "t1")
	rr = httptest.NewRecorder()
	srv.ServeHTTP(rr, patchReq)
	if rr.Code != http.StatusOK {
		t.Fatalf("patch_state status = %d: %s", rr.Code, rr.Body.String())
	}

	// Malformed JSON on optional body endpoints must fail closed with 400.
	badResume := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/v1/runs/"+created.ID+"/resume",
		bytes.NewBufferString(`{not-json`))
	badResume.Header.Set("X-Tenant-ID", "t1")
	rr = httptest.NewRecorder()
	srv.ServeHTTP(rr, badResume)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("malformed resume body status = %d, want 400", rr.Code)
	}

	// Verifiable AuditBundle endpoint.
	auditReq := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/runs/"+created.ID+"/audit", nil)
	auditReq.Header.Set("X-Tenant-ID", "t1")
	rr = httptest.NewRecorder()
	srv.ServeHTTP(rr, auditReq)
	if rr.Code != http.StatusOK {
		t.Fatalf("audit status = %d: %s", rr.Code, rr.Body.String())
	}
	var bundle httpapi.AuditBundle
	if err := json.Unmarshal(rr.Body.Bytes(), &bundle); err != nil {
		t.Fatalf("unmarshal audit bundle: %v", err)
	}
	if bundle.BundleSHA256 == "" || bundle.Run == nil || bundle.Run.ID != created.ID {
		t.Fatalf("unexpected audit bundle: %+v", bundle)
	}
	if !httpapi.VerifyAuditBundle(bundle) {
		t.Fatal("VerifyAuditBundle returned false")
	}

	// Put an artifact and verify GET /v1/runs/{id}/artifacts and /artifacts/{artifact_id}.
	art := run.Artifact{
		ID:        "art-1",
		RunID:     created.ID,
		TenantID:  "t1",
		Name:      "Motion to Dismiss",
		MediaType: "text/markdown",
		Version:   1,
		Status:    probat.ArtifactDraft,
		Body:      []byte("Draft brief citing [clm-1]."),
	}
	if _, err := st.PutArtifact(context.Background(), "t1", art); err != nil {
		t.Fatalf("PutArtifact: %v", err)
	}

	listArtReq := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/runs/"+created.ID+"/artifacts", nil)
	listArtReq.Header.Set("X-Tenant-ID", "t1")
	rr = httptest.NewRecorder()
	srv.ServeHTTP(rr, listArtReq)
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "art-1") {
		t.Fatalf("list artifacts status=%d body=%s", rr.Code, rr.Body.String())
	}

	getArtReq := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/v1/runs/"+created.ID+"/artifacts/art-1", nil)
	getArtReq.Header.Set("X-Tenant-ID", "t1")
	rr = httptest.NewRecorder()
	srv.ServeHTTP(rr, getArtReq)
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "Motion to Dismiss") {
		t.Fatalf("get artifact status=%d body=%s", rr.Code, rr.Body.String())
	}
}
