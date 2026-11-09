package runs_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/urupedev/arandu/v2/apps/agentd/runs"
	"github.com/urupedev/arandu/v2/behavior/goal"
	"github.com/urupedev/arandu/v2/behavior/run"
	"github.com/urupedev/arandu/v2/infra/auth"
	"github.com/urupedev/arandu/v2/infra/httperror"
)

const (
	tenantA = "tenant-a"
	tenantB = "tenant-b"
)

type testEnv struct {
	store   *run.MemoryStore
	service *runs.Service
	handler http.Handler
}

func newTestEnv(t *testing.T, opts ...runs.Option) *testEnv {
	t.Helper()
	return newTestEnvWithHandler(t, runs.HandlerConfig{}, opts...)
}

func newTestEnvWithHandler(t *testing.T, handlerConfig runs.HandlerConfig, opts ...runs.Option) *testEnv {
	t.Helper()
	store := run.NewMemoryStore()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	allOpts := append([]runs.Option{runs.WithLogger(logger)}, opts...)
	service := runs.NewService(store, allOpts...)
	t.Cleanup(service.Close)

	handlerConfig.Service = service
	if handlerConfig.Logger == nil {
		handlerConfig.Logger = logger
	}
	h := runs.NewHandler(handlerConfig)
	router := chi.NewRouter()
	router.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tenantID := r.Header.Get("X-Test-Tenant")
			switch tenantID {
			case "":
				tenantID = tenantA
			case "-":
				next.ServeHTTP(w, r)
				return
			}
			claims := auth.NewClaims("user-1", tenantID, "admin")
			next.ServeHTTP(w, r.WithContext(auth.WithClaims(r.Context(), &claims)))
		})
	})
	router.Route("/v1/runs", func(r chi.Router) {
		r.NotFound(h.NotFound)
		r.MethodNotAllowed(h.MethodNotAllowed)
		r.Post("/", h.Create)
		r.Get("/{runID}", h.Get)
		r.Get("/{runID}/events", h.Events)
		r.Post("/{runID}/cancel", h.Cancel)
		r.Post("/{runID}/resume", h.Resume)
		r.Post("/{runID}/steer", h.Steer)
		r.Get("/{runID}/checkpoints", h.Checkpoints)
	})
	router.Route("/v1/goals", func(r chi.Router) {
		r.NotFound(h.NotFound)
		r.MethodNotAllowed(h.MethodNotAllowed)
		r.Get("/{runID}", h.GetGoal)
		r.Post("/{runID}/pause", h.PauseGoal)
		r.Post("/{runID}/resume", h.ResumeGoal)
	})
	router.Route("/v1/usage", func(r chi.Router) {
		r.NotFound(h.NotFound)
		r.MethodNotAllowed(h.MethodNotAllowed)
		r.Get("/", h.Usage)
	})
	router.Route("/v1/providers", func(r chi.Router) {
		r.NotFound(h.NotFound)
		r.MethodNotAllowed(h.MethodNotAllowed)
		r.Get("/", h.ListProviders)
		r.Post("/{instance}/auth/start", h.StartProviderAuth)
		r.Post("/{instance}/auth/complete", h.CompleteProviderAuth)
		r.Post("/{instance}/auth/cancel", h.CancelProviderAuth)
		r.Post("/{instance}/logout", h.LogoutProvider)
	})

	return &testEnv{store: store, service: service, handler: router}
}

func (e *testEnv) do(
	t *testing.T,
	tenantID, method, path string,
	body any,
	headers map[string]string,
) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader
	switch value := body.(type) {
	case nil:
	case string:
		reader = strings.NewReader(value)
	case []byte:
		reader = bytes.NewReader(value)
	default:
		raw, err := json.Marshal(value)
		if err != nil {
			t.Fatalf("marshal request body: %v", err)
		}
		reader = bytes.NewReader(raw)
	}

	req := httptest.NewRequestWithContext(context.Background(), method, path, reader)
	req.Header.Set("X-Test-Tenant", tenantID)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	return rec
}

func createViaAPI(t *testing.T, e *testEnv, tenantID string, body any) *run.Run {
	t.Helper()
	rec := e.do(t, tenantID, http.MethodPost, "/v1/runs", body, nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create run: status %d body %s", rec.Code, rec.Body.String())
	}
	return decodeRun(t, rec)
}

func createDirect(t *testing.T, e *testEnv, tenantID, kind string) *run.Run {
	t.Helper()
	result, err := e.store.Create(context.Background(), &run.CreateRequest{
		TenantID: tenantID,
		Kind:     kind,
		Input:    json.RawMessage(`{"prompt":"hello"}`),
	})
	if err != nil {
		t.Fatalf("create run directly: %v", err)
	}
	return result.Run
}

func appendDirect(t *testing.T, e *testEnv, tenantID, runID, eventType string, payload any) run.RunEvent {
	t.Helper()
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal event payload: %v", err)
	}
	event, err := e.store.AppendEvent(context.Background(), tenantID, &run.RunEvent{
		RunID:   runID,
		Type:    eventType,
		Payload: raw,
	})
	if err != nil {
		t.Fatalf("append event: %v", err)
	}
	return event
}

func decodeRun(t *testing.T, rec *httptest.ResponseRecorder) *run.Run {
	t.Helper()
	var item run.Run
	if err := json.Unmarshal(rec.Body.Bytes(), &item); err != nil {
		t.Fatalf("decode run: %v (body %s)", err, rec.Body.String())
	}
	return &item
}

func decodeGoal(t *testing.T, rec *httptest.ResponseRecorder) *goal.Goal {
	t.Helper()
	var item goal.Goal
	if err := json.Unmarshal(rec.Body.Bytes(), &item); err != nil {
		t.Fatalf("decode goal: %v (body %s)", err, rec.Body.String())
	}
	return &item
}

func decodeError(t *testing.T, rec *httptest.ResponseRecorder) httperror.ErrorResponse {
	t.Helper()
	var envelope httperror.ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode error envelope: %v (body %s)", err, rec.Body.String())
	}
	return envelope
}

func wantError(t *testing.T, rec *httptest.ResponseRecorder, status int, code string) httperror.ErrorResponse {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status: got %d, want %d (body %s)", rec.Code, status, rec.Body.String())
	}
	envelope := decodeError(t, rec)
	if envelope.Code != code {
		t.Errorf("error code: got %q, want %q (body %s)", envelope.Code, code, rec.Body.String())
	}
	if envelope.Message == "" {
		t.Error("error envelope has an empty message")
	}
	return envelope
}

func waitFor(t *testing.T, timeout time.Duration, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if condition() {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("condition was not met before timeout")
}

func waitForStatus(t *testing.T, e *testEnv, tenantID, runID string, want run.RunStatus) *run.Run {
	t.Helper()
	var current *run.Run
	waitFor(t, 2*time.Second, func() bool {
		item, err := e.store.Get(context.Background(), tenantID, runID)
		if err != nil {
			return false
		}
		current = item
		return item.Status == want
	})
	return current
}

func eventTypes(t *testing.T, e *testEnv, tenantID, runID string) []string {
	t.Helper()
	events, err := e.store.Events(context.Background(), tenantID, runID, 0)
	if err != nil {
		t.Fatalf("read events: %v", err)
	}
	types := make([]string, 0, len(events))
	for _, event := range events {
		types = append(types, event.Type)
	}
	return types
}

func hasEventType(types []string, want string) bool {
	for _, eventType := range types {
		if eventType == want {
			return true
		}
	}
	return false
}

type fakeRunner struct {
	started chan run.Run
	release chan struct{}
	done    chan struct{}

	block  bool
	result runs.Result
	err    error

	once sync.Once
}

func newFakeRunner(block bool) *fakeRunner {
	return &fakeRunner{
		started: make(chan run.Run, 4),
		release: make(chan struct{}),
		done:    make(chan struct{}),
		block:   block,
	}
}

func (f *fakeRunner) Run(ctx context.Context, task *runs.Task) (runs.Result, error) {
	defer f.once.Do(func() { close(f.done) })
	f.started <- task.Run
	if err := task.Emit("run.delta", map[string]any{"run_id": task.Run.ID}); err != nil {
		return runs.Result{}, err
	}
	if f.block {
		select {
		case <-f.release:
		case <-ctx.Done():
			return runs.Result{}, ctx.Err()
		}
	}
	return f.result, f.err
}
