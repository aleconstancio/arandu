package walkthrough

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"
)

// Engine builds and caches walkthroughs. It owns validation, ordering, anchor
// digests and caching; a Generator owns the actual explanation content.
type Engine struct {
	generator Generator
	cache     Cache
	now       func() time.Time
}

// Option configures an Engine.
type Option func(*Engine)

// WithCache enables caching. A nil cache disables it.
func WithCache(cache Cache) Option {
	return func(e *Engine) {
		e.cache = cache
	}
}

// WithClock injects the time source used for GeneratedAt. A nil clock is
// ignored.
func WithClock(now func() time.Time) Option {
	return func(e *Engine) {
		if now != nil {
			e.now = now
		}
	}
}

// New creates a walkthrough engine around a generator. The generator is
// required and is never called for an empty diff.
func New(generator Generator, opts ...Option) (*Engine, error) {
	if generator == nil {
		return nil, ErrGeneratorRequired
	}
	engine := &Engine{generator: generator, now: time.Now}
	for _, opt := range opts {
		if opt != nil {
			opt(engine)
		}
	}
	if engine.now == nil {
		engine.now = time.Now
	}
	return engine, nil
}

// Build validates a request, returns a cached walkthrough when possible and
// otherwise asks the generator for stops. Returned stops are sorted by path,
// start line and end line, then numbered from 1. A request with no changes
// produces an empty walkthrough without calling the generator.
func (e *Engine) Build(ctx context.Context, req *Request) (*Walkthrough, error) {
	if e == nil || e.generator == nil {
		return nil, ErrGeneratorRequired
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	key := cacheKey(req)
	if e.cache != nil {
		if cached, ok := e.cache.Get(ctx, key); ok && cached != nil {
			return cloneWalkthrough(cached), nil
		}
	}

	walkthrough := &Walkthrough{
		ID:          walkthroughID(key),
		From:        req.From,
		To:          req.To,
		Prompt:      req.Prompt,
		Model:       req.Model,
		Language:    req.Language,
		CacheKey:    key,
		GeneratedAt: e.now(),
		Stops:       make([]Stop, 0),
	}

	if len(req.Changes) > 0 {
		stops, err := e.generator.Generate(ctx, req)
		if err != nil {
			return nil, fmt.Errorf("walkthrough: generate: %w", err)
		}
		normalized, err := normalizeStops(req, stops)
		if err != nil {
			return nil, err
		}
		walkthrough.Stops = normalized
	}

	if e.cache != nil {
		e.cache.Put(ctx, key, walkthrough)
	}
	return cloneWalkthrough(walkthrough), nil
}

func normalizeStops(req *Request, stops []Stop) ([]Stop, error) {
	content := make(map[string]string, len(req.Changes))
	for i := range req.Changes {
		if req.Changes[i].Content != "" {
			content[req.Changes[i].Path] = req.Changes[i].Content
		}
	}

	normalized := make([]Stop, len(stops))
	for i := range stops {
		stop := stops[i]
		if err := stop.Validate(); err != nil {
			return nil, fmt.Errorf("%w: stop %d: %w", ErrInvalidStop, i, err)
		}
		if body, ok := content[stop.Anchor.Path]; ok {
			digest, err := digestRange(body, stop.Anchor.StartLine, stop.Anchor.EndLine)
			if err != nil {
				return nil, fmt.Errorf("%w: stop %d: %w", ErrInvalidAnchor, i, err)
			}
			if stop.Anchor.Digest != "" && !strings.EqualFold(stop.Anchor.Digest, digest) {
				return nil, fmt.Errorf(
					"%w: stop %d anchor digest does not match target content",
					ErrInvalidAnchor, i,
				)
			}
			stop.Anchor.Digest = digest
		}
		normalized[i] = stop
	}

	sort.SliceStable(normalized, func(i, j int) bool {
		left, right := normalized[i].Anchor, normalized[j].Anchor
		if left.Path != right.Path {
			return left.Path < right.Path
		}
		if left.StartLine != right.StartLine {
			return left.StartLine < right.StartLine
		}
		return left.EndLine < right.EndLine
	})

	seen := make(map[string]struct{}, len(normalized))
	for i := range normalized {
		if normalized[i].ID == "" {
			continue
		}
		if _, ok := seen[normalized[i].ID]; ok {
			return nil, fmt.Errorf("%w: id %q", ErrDuplicateStop, normalized[i].ID)
		}
		seen[normalized[i].ID] = struct{}{}
	}

	nextID := 1
	for i := range normalized {
		normalized[i].Order = i + 1
		if normalized[i].ID != "" {
			continue
		}
		for {
			id := fmt.Sprintf("stop-%d", nextID)
			nextID++
			if _, ok := seen[id]; ok {
				continue
			}
			normalized[i].ID = id
			seen[id] = struct{}{}
			break
		}
	}
	return normalized, nil
}

func walkthroughID(key string) string {
	if len(key) > 16 {
		key = key[:16]
	}
	return "wt_" + key
}
