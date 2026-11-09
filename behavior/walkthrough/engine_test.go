package walkthrough_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/urupedev/arandu/v2/behavior/walkthrough"
)

const mainContent = "package main\n\nfunc main() {\n\tprintln(\"hi\")\n}\n"

type fakeGenerator struct {
	mu    sync.Mutex
	calls int
	stops []walkthrough.Stop
	err   error
}

func (f *fakeGenerator) Generate(_ context.Context, _ *walkthrough.Request) ([]walkthrough.Stop, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	return append([]walkthrough.Stop(nil), f.stops...), nil
}

func (f *fakeGenerator) callCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

func baseRequest() *walkthrough.Request {
	return &walkthrough.Request{
		From: walkthrough.Revision{Ref: "main", Hash: "hash-from"},
		To:   walkthrough.Revision{Ref: "feature", Hash: "hash-to"},
		Changes: []walkthrough.Change{{
			Path:    "main.go",
			Status:  walkthrough.ChangeModified,
			Content: mainContent,
		}},
		Language: "go",
		Model:    "model-a",
		Prompt:   walkthrough.PromptPack{ID: "walkthrough", Version: "1.0.0"},
	}
}

func newEngine(t *testing.T, generator walkthrough.Generator, opts ...walkthrough.Option) *walkthrough.Engine {
	t.Helper()

	engine, err := walkthrough.New(generator, opts...)
	if err != nil {
		t.Fatalf("new engine: %v", err)
	}
	return engine
}

func buildWalkthrough(t *testing.T, generator walkthrough.Generator, req *walkthrough.Request) *walkthrough.Walkthrough {
	t.Helper()

	engine := newEngine(t, generator)
	result, err := engine.Build(context.Background(), req)
	if err != nil {
		t.Fatalf("build walkthrough: %v", err)
	}
	return result
}

func TestStopOrdering(t *testing.T) {
	generator := &fakeGenerator{stops: []walkthrough.Stop{
		{
			ID:     "late",
			Kind:   walkthrough.StopContext,
			Title:  "late change",
			Anchor: walkthrough.Anchor{Path: "b.go", StartLine: 10, EndLine: 12},
		},
		{
			ID:     "second",
			Kind:   walkthrough.StopKey,
			Title:  "second change",
			Anchor: walkthrough.Anchor{Path: "a.go", StartLine: 20, EndLine: 20},
		},
		{
			ID:     "first",
			Kind:   walkthrough.StopKey,
			Title:  "first change",
			Anchor: walkthrough.Anchor{Path: "a.go", StartLine: 5, EndLine: 8},
		},
		{
			ID:     "tie",
			Kind:   walkthrough.StopContext,
			Title:  "same anchor",
			Anchor: walkthrough.Anchor{Path: "a.go", StartLine: 5, EndLine: 8},
		},
	}}

	engine := newEngine(t, generator, walkthrough.WithClock(func() time.Time {
		return time.Unix(0, 0).UTC()
	}))
	result, err := engine.Build(context.Background(), baseRequest())
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if len(result.Stops) != 4 {
		t.Fatalf("stops = %d, want 4", len(result.Stops))
	}

	wantIDs := []string{"first", "tie", "second", "late"}
	for i, stop := range result.Stops {
		if stop.ID != wantIDs[i] {
			t.Fatalf("stop %d id = %q, want %q", i, stop.ID, wantIDs[i])
		}
		if stop.Order != i+1 {
			t.Fatalf("stop %d order = %d, want %d", i, stop.Order, i+1)
		}
	}
	if !result.GeneratedAt.Equal(time.Unix(0, 0).UTC()) {
		t.Fatalf("generated at = %v, want injected clock", result.GeneratedAt)
	}
}

func TestObservations(t *testing.T) {
	kinds := []walkthrough.ObservationKind{
		walkthrough.ObservationDecision,
		walkthrough.ObservationCost,
		walkthrough.ObservationLimitation,
		walkthrough.ObservationDifference,
		walkthrough.ObservationUntested,
	}
	observations := make([]walkthrough.Observation, len(kinds))
	for i, kind := range kinds {
		observations[i] = walkthrough.Observation{Kind: kind, Text: string(kind) + " note"}
	}

	generator := &fakeGenerator{stops: []walkthrough.Stop{{
		ID:           "key",
		Kind:         walkthrough.StopKey,
		Title:        "all observation kinds",
		Summary:      "descriptive only",
		Anchor:       walkthrough.Anchor{Path: "main.go", StartLine: 3, EndLine: 4},
		Observations: observations,
	}}}

	result := buildWalkthrough(t, generator, baseRequest())
	if len(result.Stops) != 1 {
		t.Fatalf("stops = %d, want 1", len(result.Stops))
	}
	stop := result.Stops[0]
	if len(stop.Observations) != len(kinds) {
		t.Fatalf("observations = %d, want %d", len(stop.Observations), len(kinds))
	}
	for i := range kinds {
		if stop.Observations[i].Kind != kinds[i] {
			t.Fatalf("observation %d kind = %q, want %q", i, stop.Observations[i].Kind, kinds[i])
		}
		if stop.Observations[i].Text != string(kinds[i])+" note" {
			t.Fatalf("observation %d text = %q", i, stop.Observations[i].Text)
		}
	}
	if stop.Anchor.Digest == "" {
		t.Fatal("engine did not compute an anchor digest from target content")
	}
}

func TestBuildEmptyDiff(t *testing.T) {
	generator := &fakeGenerator{err: errors.New("generator must not be called")}
	engine := newEngine(t, generator)

	req := baseRequest()
	req.Changes = nil
	result, err := engine.Build(context.Background(), req)
	if err != nil {
		t.Fatalf("build empty diff: %v", err)
	}
	if generator.callCount() != 0 {
		t.Fatalf("generator calls = %d, want 0", generator.callCount())
	}
	if len(result.Stops) != 0 {
		t.Fatalf("stops = %d, want 0", len(result.Stops))
	}
	if result.From != req.From || result.To != req.To {
		t.Fatalf("revisions = %+v -> %+v", result.From, result.To)
	}
	if result.Prompt != req.Prompt || result.Model != req.Model || result.Language != req.Language {
		t.Fatalf("metadata = %+v", result)
	}
	if result.CacheKey == "" || result.ID == "" {
		t.Fatalf("empty diff missing cache key or id: %+v", result)
	}
	if result.GeneratedAt.IsZero() {
		t.Fatal("empty diff missing generation timestamp")
	}
}

func TestCacheHitAndMiss(t *testing.T) {
	cache := walkthrough.NewMemoryCache()
	generator := &fakeGenerator{stops: []walkthrough.Stop{{
		ID:     "key",
		Kind:   walkthrough.StopKey,
		Title:  "key change",
		Anchor: walkthrough.Anchor{Path: "main.go", StartLine: 3, EndLine: 4},
	}}}
	engine := newEngine(t, generator, walkthrough.WithCache(cache))
	ctx := context.Background()
	req := baseRequest()

	first, err := engine.Build(ctx, req)
	if err != nil {
		t.Fatalf("first build: %v", err)
	}
	second, err := engine.Build(ctx, req)
	if err != nil {
		t.Fatalf("second build: %v", err)
	}
	if generator.callCount() != 1 {
		t.Fatalf("generator calls = %d, want 1", generator.callCount())
	}
	if first.ID != second.ID || first.CacheKey != second.CacheKey {
		t.Fatalf("cached result differs: %+v vs %+v", first, second)
	}
	if first == second {
		t.Fatal("cache returned the same pointer")
	}

	second.Stops[0].Title = "mutated"
	third, err := engine.Build(ctx, req)
	if err != nil {
		t.Fatalf("third build: %v", err)
	}
	if third.Stops[0].Title != "key change" {
		t.Fatalf("cache entry was mutated: %q", third.Stops[0].Title)
	}

	changed := baseRequest()
	changed.Model = "model-b"
	fourth, err := engine.Build(ctx, changed)
	if err != nil {
		t.Fatalf("fourth build: %v", err)
	}
	if generator.callCount() != 2 {
		t.Fatalf("generator calls = %d, want 2", generator.callCount())
	}
	if fourth.CacheKey == first.CacheKey || fourth.ID == first.ID {
		t.Fatalf("model change reused cache entry: %+v", fourth)
	}
}

func TestCacheKey(t *testing.T) {
	req := baseRequest()
	first, err := walkthrough.CacheKey(req)
	if err != nil {
		t.Fatalf("cache key: %v", err)
	}
	second, err := walkthrough.CacheKey(baseRequest())
	if err != nil {
		t.Fatalf("cache key: %v", err)
	}
	if first != second {
		t.Fatalf("identical requests produced different keys: %q vs %q", first, second)
	}

	differentContent := baseRequest()
	differentContent.Changes[0].Content = "package other\n"
	contentKey, err := walkthrough.CacheKey(differentContent)
	if err != nil {
		t.Fatalf("cache key: %v", err)
	}
	if contentKey != first {
		t.Fatal("cache key must not depend on diff content, only revision hashes")
	}

	cases := []struct {
		name   string
		mutate func(*walkthrough.Request)
	}{
		{"from hash", func(r *walkthrough.Request) { r.From.Hash = "other-from" }},
		{"to hash", func(r *walkthrough.Request) { r.To.Hash = "other-to" }},
		{"prompt id", func(r *walkthrough.Request) { r.Prompt.ID = "other-pack" }},
		{"prompt version", func(r *walkthrough.Request) { r.Prompt.Version = "2.0.0" }},
		{"model", func(r *walkthrough.Request) { r.Model = "model-b" }},
		{"language", func(r *walkthrough.Request) { r.Language = "rust" }},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			changed := baseRequest()
			testCase.mutate(changed)
			key, err := walkthrough.CacheKey(changed)
			if err != nil {
				t.Fatalf("cache key: %v", err)
			}
			if key == first {
				t.Fatalf("%s change did not change cache key", testCase.name)
			}
		})
	}

	if _, err := walkthrough.CacheKey(&walkthrough.Request{}); !errors.Is(err, walkthrough.ErrInvalidRequest) {
		t.Fatalf("invalid request error = %v, want ErrInvalidRequest", err)
	}
}

func TestInvalidGeneratorOutput(t *testing.T) {
	cases := []struct {
		name  string
		stop  walkthrough.Stop
		check error
	}{
		{
			name: "empty path",
			stop: walkthrough.Stop{
				Kind:   walkthrough.StopKey,
				Title:  "no path",
				Anchor: walkthrough.Anchor{StartLine: 1, EndLine: 1},
			},
			check: walkthrough.ErrInvalidAnchor,
		},
		{
			name: "zero start line",
			stop: walkthrough.Stop{
				Kind:   walkthrough.StopKey,
				Title:  "zero start",
				Anchor: walkthrough.Anchor{Path: "main.go", StartLine: 0, EndLine: 1},
			},
			check: walkthrough.ErrInvalidAnchor,
		},
		{
			name: "end before start",
			stop: walkthrough.Stop{
				Kind:   walkthrough.StopKey,
				Title:  "reversed range",
				Anchor: walkthrough.Anchor{Path: "main.go", StartLine: 4, EndLine: 3},
			},
			check: walkthrough.ErrInvalidAnchor,
		},
		{
			name: "malformed digest",
			stop: walkthrough.Stop{
				Kind:   walkthrough.StopKey,
				Title:  "bad digest",
				Anchor: walkthrough.Anchor{Path: "main.go", StartLine: 3, EndLine: 4, Digest: "not-a-digest"},
			},
			check: walkthrough.ErrInvalidAnchor,
		},
		{
			name: "range outside content",
			stop: walkthrough.Stop{
				Kind:   walkthrough.StopKey,
				Title:  "too long",
				Anchor: walkthrough.Anchor{Path: "main.go", StartLine: 3, EndLine: 99},
			},
			check: walkthrough.ErrInvalidAnchor,
		},
		{
			name: "digest mismatch",
			stop: walkthrough.Stop{
				Kind:  walkthrough.StopKey,
				Title: "wrong digest",
				Anchor: walkthrough.Anchor{
					Path:      "main.go",
					StartLine: 3,
					EndLine:   4,
					Digest:    strings.Repeat("a", 64),
				},
			},
			check: walkthrough.ErrInvalidAnchor,
		},
		{
			name: "unknown observation kind",
			stop: walkthrough.Stop{
				Kind:   walkthrough.StopKey,
				Title:  "verdict",
				Anchor: walkthrough.Anchor{Path: "main.go", StartLine: 3, EndLine: 4},
				Observations: []walkthrough.Observation{{
					Kind: "verdict",
					Text: "looks good",
				}},
			},
			check: walkthrough.ErrInvalidObservation,
		},
		{
			name: "empty title",
			stop: walkthrough.Stop{
				Kind:   walkthrough.StopKey,
				Title:  " ",
				Anchor: walkthrough.Anchor{Path: "main.go", StartLine: 3, EndLine: 4},
			},
			check: walkthrough.ErrInvalidStop,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			engine := newEngine(t, &fakeGenerator{stops: []walkthrough.Stop{testCase.stop}})
			_, err := engine.Build(context.Background(), baseRequest())
			if !errors.Is(err, testCase.check) {
				t.Fatalf("error = %v, want %v", err, testCase.check)
			}
		})
	}
}

func TestDuplicateStopIDs(t *testing.T) {
	generator := &fakeGenerator{stops: []walkthrough.Stop{
		{
			ID:     "same",
			Kind:   walkthrough.StopKey,
			Title:  "first",
			Anchor: walkthrough.Anchor{Path: "main.go", StartLine: 3, EndLine: 3},
		},
		{
			ID:     "same",
			Kind:   walkthrough.StopKey,
			Title:  "second",
			Anchor: walkthrough.Anchor{Path: "main.go", StartLine: 4, EndLine: 4},
		},
	}}
	engine := newEngine(t, generator)
	_, err := engine.Build(context.Background(), baseRequest())
	if !errors.Is(err, walkthrough.ErrDuplicateStop) {
		t.Fatalf("error = %v, want ErrDuplicateStop", err)
	}
}

func TestGeneratorErrorPropagates(t *testing.T) {
	sentinel := errors.New("generator failed")
	engine := newEngine(t, &fakeGenerator{err: sentinel})
	_, err := engine.Build(context.Background(), baseRequest())
	if !errors.Is(err, sentinel) {
		t.Fatalf("error = %v, want generator error", err)
	}
}

func TestNewRequiresGenerator(t *testing.T) {
	if _, err := walkthrough.New(nil); !errors.Is(err, walkthrough.ErrGeneratorRequired) {
		t.Fatalf("error = %v, want ErrGeneratorRequired", err)
	}
}

func TestBuildFromDiffOnly(t *testing.T) {
	req := baseRequest()
	req.Changes[0].Content = ""
	req.Changes[0].Diff = "@@ -3,2 +3,2 @@\n-func main() {\n+\tprintln(\"hi\")\n"

	generator := &fakeGenerator{stops: []walkthrough.Stop{{
		ID:     "key",
		Kind:   walkthrough.StopKey,
		Title:  "diff-only stop",
		Anchor: walkthrough.Anchor{Path: "main.go", StartLine: 3, EndLine: 4},
	}}}
	result := buildWalkthrough(t, generator, req)
	if len(result.Stops) != 1 {
		t.Fatalf("stops = %d, want 1", len(result.Stops))
	}
	if result.Stops[0].Anchor.Digest != "" {
		t.Fatalf("diff-only build invented a digest: %q", result.Stops[0].Anchor.Digest)
	}
}

func TestBuildRejectsInvalidRequest(t *testing.T) {
	engine := newEngine(t, &fakeGenerator{})

	cases := []struct {
		name   string
		mutate func(*walkthrough.Request)
	}{
		{"missing from hash", func(r *walkthrough.Request) { r.From.Hash = "" }},
		{"missing to hash", func(r *walkthrough.Request) { r.To.Hash = "" }},
		{"missing language", func(r *walkthrough.Request) { r.Language = "" }},
		{"missing model", func(r *walkthrough.Request) { r.Model = "" }},
		{"missing prompt id", func(r *walkthrough.Request) { r.Prompt.ID = "" }},
		{"missing prompt version", func(r *walkthrough.Request) { r.Prompt.Version = "" }},
		{"missing change payload", func(r *walkthrough.Request) { r.Changes[0].Content = "" }},
		{"unknown change status", func(r *walkthrough.Request) { r.Changes[0].Status = "moved" }},
		{"repeated path", func(r *walkthrough.Request) {
			r.Changes = append(r.Changes, r.Changes[0])
		}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			req := baseRequest()
			testCase.mutate(req)
			if _, err := engine.Build(context.Background(), req); !errors.Is(err, walkthrough.ErrInvalidRequest) {
				t.Fatalf("error = %v, want ErrInvalidRequest", err)
			}
		})
	}

	if _, err := engine.Build(context.Background(), nil); !errors.Is(err, walkthrough.ErrInvalidRequest) {
		t.Fatalf("nil request error = %v, want ErrInvalidRequest", err)
	}
}
