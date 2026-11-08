package router

import (
	"context"
	"errors"
	"math"
	"testing"
	"time"
)

func testConfig() Config {
	return Config{
		Routes: map[Category]Route{
			CategoryTrivial: {
				Model:    "model-trivial",
				Thinking: ThinkingOff,
				Agent:    "assistant",
			},
			CategoryResearch: {
				Model:    "model-research",
				Thinking: ThinkingMedium,
				Agent:    "researcher",
			},
			CategoryImplement: {
				Model:    "model-implement",
				Thinking: ThinkingMedium,
				Agent:    "engineer",
			},
			CategoryHard: {
				Model:    "model-hard",
				Thinking: ThinkingHigh,
				Agent:    "architect",
			},
		},
		Fallback: Route{
			Category: CategoryHard,
			Model:    "model-fallback",
			Thinking: ThinkingLow,
			Agent:    "assistant",
		},
		Threshold: DefaultConfidenceThreshold,
		Timeout:   DefaultTimeout,
	}
}

func newTestRouter(t *testing.T, config Config, classifier Classifier) *Router {
	t.Helper()
	r, err := New(config, classifier)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}
	return r
}

func TestDefaultConfigCoversBuiltInCategories(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.Threshold != DefaultConfidenceThreshold {
		t.Errorf("threshold = %v, want %v", cfg.Threshold, DefaultConfidenceThreshold)
	}
	if cfg.Timeout != DefaultTimeout {
		t.Errorf("timeout = %v, want %v", cfg.Timeout, DefaultTimeout)
	}
	if cfg.Fallback.Model == "" {
		t.Error("fallback model is empty")
	}

	for _, category := range []Category{
		CategoryTrivial,
		CategoryResearch,
		CategoryImplement,
		CategoryHard,
	} {
		route, ok := cfg.Routes[category]
		if !ok {
			t.Fatalf("missing built-in category %q", category)
		}
		if route.Category != category {
			t.Errorf("route %q category = %q", category, route.Category)
		}
		if route.Model == "" {
			t.Errorf("route %q has no model", category)
		}
		if route.Thinking == "" {
			t.Errorf("route %q has no thinking level", category)
		}
		if route.Agent == "" {
			t.Errorf("route %q has no agent", category)
		}
	}
}

func TestNewAppliesDefaults(t *testing.T) {
	cfg := testConfig()
	cfg.Threshold = 0
	cfg.Timeout = 0

	r := newTestRouter(t, cfg, nil)

	if r.threshold != DefaultConfidenceThreshold {
		t.Errorf("threshold = %v, want %v", r.threshold, DefaultConfidenceThreshold)
	}
	if r.timeout != DefaultTimeout {
		t.Errorf("timeout = %v, want %v", r.timeout, DefaultTimeout)
	}
	if got := r.routes[CategoryTrivial].Category; got != CategoryTrivial {
		t.Errorf("route category = %q, want %q", got, CategoryTrivial)
	}
}

func TestNewDerivesFallbackFromDefaultCategory(t *testing.T) {
	cfg := testConfig()
	cfg.Fallback = Route{}

	r := newTestRouter(t, cfg, nil)

	route, err := r.Route(context.Background(), "task")
	if err != nil {
		t.Fatalf("Route() error: %v", err)
	}
	if route.Model != "model-hard" {
		t.Errorf("model = %q, want %q", route.Model, "model-hard")
	}
	if route.Thinking != ThinkingHigh {
		t.Errorf("thinking = %q, want %q", route.Thinking, ThinkingHigh)
	}
	if route.Agent != "architect" {
		t.Errorf("agent = %q, want %q", route.Agent, "architect")
	}
}

func TestNewRejectsInvalidConfig(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*Config)
	}{
		{
			name: "no routes",
			mutate: func(c *Config) {
				c.Routes = nil
			},
		},
		{
			name: "threshold above one",
			mutate: func(c *Config) {
				c.Threshold = 1.1
			},
		},
		{
			name: "negative threshold",
			mutate: func(c *Config) {
				c.Threshold = -0.1
			},
		},
		{
			name: "NaN threshold",
			mutate: func(c *Config) {
				c.Threshold = math.NaN()
			},
		},
		{
			name: "negative timeout",
			mutate: func(c *Config) {
				c.Timeout = -time.Second
			},
		},
		{
			name: "empty category key",
			mutate: func(c *Config) {
				c.Routes[Category("")] = Route{Model: "model-empty"}
			},
		},
		{
			name: "route without model",
			mutate: func(c *Config) {
				route := c.Routes[CategoryTrivial]
				route.Model = ""
				c.Routes[CategoryTrivial] = route
			},
		},
		{
			name: "unknown thinking level",
			mutate: func(c *Config) {
				route := c.Routes[CategoryTrivial]
				route.Thinking = ThinkingLevel("extreme")
				c.Routes[CategoryTrivial] = route
			},
		},
		{
			name: "route category mismatch",
			mutate: func(c *Config) {
				route := c.Routes[CategoryTrivial]
				route.Category = CategoryResearch
				c.Routes[CategoryTrivial] = route
			},
		},
		{
			name: "fallback without model or route",
			mutate: func(c *Config) {
				c.Fallback = Route{Category: Category("custom")}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := testConfig()
			tt.mutate(&cfg)

			_, err := New(cfg, nil)
			if !errors.Is(err, ErrInvalidConfig) {
				t.Fatalf("New() error = %v, want ErrInvalidConfig", err)
			}
		})
	}
}

func TestRouteSelectsBuiltInCategories(t *testing.T) {
	tests := []struct {
		category Category
		model    string
		thinking ThinkingLevel
		agent    string
	}{
		{CategoryTrivial, "model-trivial", ThinkingOff, "assistant"},
		{CategoryResearch, "model-research", ThinkingMedium, "researcher"},
		{CategoryImplement, "model-implement", ThinkingMedium, "engineer"},
		{CategoryHard, "model-hard", ThinkingHigh, "architect"},
	}

	for _, tt := range tests {
		t.Run(string(tt.category), func(t *testing.T) {
			classifier := ClassifierFunc(func(context.Context, string) (Classification, error) {
				return Classification{Category: tt.category, Confidence: 0.95}, nil
			})
			r := newTestRouter(t, testConfig(), classifier)

			route, err := r.Route(context.Background(), "task")
			if err != nil {
				t.Fatalf("Route() error: %v", err)
			}
			if route.Category != tt.category {
				t.Errorf("category = %q, want %q", route.Category, tt.category)
			}
			if route.Model != tt.model {
				t.Errorf("model = %q, want %q", route.Model, tt.model)
			}
			if route.Thinking != tt.thinking {
				t.Errorf("thinking = %q, want %q", route.Thinking, tt.thinking)
			}
			if route.Agent != tt.agent {
				t.Errorf("agent = %q, want %q", route.Agent, tt.agent)
			}
		})
	}
}

func TestRouteAcceptsConfidenceAtThreshold(t *testing.T) {
	classifier := ClassifierFunc(func(context.Context, string) (Classification, error) {
		return Classification{Category: CategoryResearch, Confidence: DefaultConfidenceThreshold}, nil
	})
	r := newTestRouter(t, testConfig(), classifier)

	route, err := r.Route(context.Background(), "task")
	if err != nil {
		t.Fatalf("Route() error: %v", err)
	}
	if route.Model != "model-research" {
		t.Errorf("model = %q, want %q", route.Model, "model-research")
	}
}

func TestRouteLowConfidenceFallsBack(t *testing.T) {
	classifier := ClassifierFunc(func(context.Context, string) (Classification, error) {
		return Classification{Category: CategoryHard, Confidence: DefaultConfidenceThreshold - 0.01}, nil
	})
	r := newTestRouter(t, testConfig(), classifier)

	route, err := r.Route(context.Background(), "task")
	if err != nil {
		t.Fatalf("Route() error: %v", err)
	}
	if route.Model != "model-fallback" {
		t.Errorf("model = %q, want %q", route.Model, "model-fallback")
	}
}

func TestRouteInvalidConfidenceFallsBack(t *testing.T) {
	tests := []struct {
		name       string
		confidence float64
	}{
		{"NaN", math.NaN()},
		{"negative", -0.1},
		{"above one", 1.1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			classifier := ClassifierFunc(func(context.Context, string) (Classification, error) {
				return Classification{Category: CategoryHard, Confidence: tt.confidence}, nil
			})
			r := newTestRouter(t, testConfig(), classifier)

			route, err := r.Route(context.Background(), "task")
			if err != nil {
				t.Fatalf("Route() error: %v", err)
			}
			if route.Model != "model-fallback" {
				t.Errorf("model = %q, want %q", route.Model, "model-fallback")
			}
		})
	}
}

func TestRouteClassifierErrorFallsBack(t *testing.T) {
	classifier := ClassifierFunc(func(context.Context, string) (Classification, error) {
		return Classification{}, errors.New("classifier unavailable")
	})
	r := newTestRouter(t, testConfig(), classifier)

	route, err := r.Route(context.Background(), "task")
	if err != nil {
		t.Fatalf("Route() error: %v", err)
	}
	if route.Model != "model-fallback" {
		t.Errorf("model = %q, want %q", route.Model, "model-fallback")
	}
}

func TestRouteClassifierTimeoutFallsBack(t *testing.T) {
	cfg := testConfig()
	cfg.Timeout = 10 * time.Millisecond

	var sawDeadline bool
	classifier := ClassifierFunc(func(ctx context.Context, _ string) (Classification, error) {
		_, sawDeadline = ctx.Deadline()
		<-ctx.Done()
		return Classification{}, ctx.Err()
	})
	r := newTestRouter(t, cfg, classifier)

	route, err := r.Route(context.Background(), "task")
	if err != nil {
		t.Fatalf("Route() error: %v", err)
	}
	if !sawDeadline {
		t.Error("classifier did not receive a deadline")
	}
	if route.Model != "model-fallback" {
		t.Errorf("model = %q, want %q", route.Model, "model-fallback")
	}
}

func TestRouteMissingCategoryFallsBack(t *testing.T) {
	tests := []struct {
		name     string
		category Category
	}{
		{"unconfigured category", Category("product-custom")},
		{"empty category", Category("")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			classifier := ClassifierFunc(func(context.Context, string) (Classification, error) {
				return Classification{Category: tt.category, Confidence: 0.99}, nil
			})
			r := newTestRouter(t, testConfig(), classifier)

			route, err := r.Route(context.Background(), "task")
			if err != nil {
				t.Fatalf("Route() error: %v", err)
			}
			if route.Model != "model-fallback" {
				t.Errorf("model = %q, want %q", route.Model, "model-fallback")
			}
		})
	}
}

func TestRouteNilClassifierIsDeterministicFallback(t *testing.T) {
	r := newTestRouter(t, testConfig(), nil)

	first, err := r.Route(context.Background(), "task")
	if err != nil {
		t.Fatalf("Route() error: %v", err)
	}
	second, err := r.Route(context.Background(), "another task")
	if err != nil {
		t.Fatalf("Route() error: %v", err)
	}
	if first != second {
		t.Errorf("routes differ: %+v and %+v", first, second)
	}
	if first.Model != "model-fallback" {
		t.Errorf("model = %q, want %q", first.Model, "model-fallback")
	}
}

func TestRouteBudgetRejectionFallsBack(t *testing.T) {
	cfg := testConfig()
	cfg.Budget = ConstraintFunc(func(_ context.Context, route Route) (bool, error) {
		return route.Model != "model-hard", nil
	})
	classifier := ClassifierFunc(func(context.Context, string) (Classification, error) {
		return Classification{Category: CategoryHard, Confidence: 0.95}, nil
	})
	r := newTestRouter(t, cfg, classifier)

	route, err := r.Route(context.Background(), "task")
	if err != nil {
		t.Fatalf("Route() error: %v", err)
	}
	if route.Model != "model-fallback" {
		t.Errorf("model = %q, want %q", route.Model, "model-fallback")
	}
}

func TestRouteBudgetErrorFallsBack(t *testing.T) {
	cfg := testConfig()
	cfg.Budget = ConstraintFunc(func(_ context.Context, route Route) (bool, error) {
		if route.Model == "model-hard" {
			return false, errors.New("budget service unavailable")
		}
		return true, nil
	})
	classifier := ClassifierFunc(func(context.Context, string) (Classification, error) {
		return Classification{Category: CategoryHard, Confidence: 0.95}, nil
	})
	r := newTestRouter(t, cfg, classifier)

	route, err := r.Route(context.Background(), "task")
	if err != nil {
		t.Fatalf("Route() error: %v", err)
	}
	if route.Model != "model-fallback" {
		t.Errorf("model = %q, want %q", route.Model, "model-fallback")
	}
}

func TestRouteFallbackBudgetRejectionFailsClosed(t *testing.T) {
	cfg := testConfig()
	cfg.Budget = ConstraintFunc(func(context.Context, Route) (bool, error) {
		return false, nil
	})
	classifier := ClassifierFunc(func(context.Context, string) (Classification, error) {
		return Classification{Category: CategoryHard, Confidence: 0.95}, nil
	})
	r := newTestRouter(t, cfg, classifier)

	_, err := r.Route(context.Background(), "task")
	if !errors.Is(err, ErrNoRoute) {
		t.Fatalf("error = %v, want ErrNoRoute", err)
	}
	if !errors.Is(err, ErrBudgetExceeded) {
		t.Fatalf("error = %v, want ErrBudgetExceeded", err)
	}
}

func TestRoutePermissionDenialFallsBack(t *testing.T) {
	cfg := testConfig()
	cfg.Permission = ConstraintFunc(func(_ context.Context, route Route) (bool, error) {
		return route.Model != "model-implement", nil
	})
	classifier := ClassifierFunc(func(context.Context, string) (Classification, error) {
		return Classification{Category: CategoryImplement, Confidence: 0.95}, nil
	})
	r := newTestRouter(t, cfg, classifier)

	route, err := r.Route(context.Background(), "task")
	if err != nil {
		t.Fatalf("Route() error: %v", err)
	}
	if route.Model != "model-fallback" {
		t.Errorf("model = %q, want %q", route.Model, "model-fallback")
	}
}

func TestRouteFallbackPermissionDenialFailsClosed(t *testing.T) {
	cfg := testConfig()
	cfg.Permission = ConstraintFunc(func(context.Context, Route) (bool, error) {
		return false, nil
	})
	r := newTestRouter(t, cfg, nil)

	_, err := r.Route(context.Background(), "task")
	if !errors.Is(err, ErrNoRoute) {
		t.Fatalf("error = %v, want ErrNoRoute", err)
	}
	if !errors.Is(err, ErrPermissionDenied) {
		t.Fatalf("error = %v, want ErrPermissionDenied", err)
	}
}

func TestRouteCanceledContextReturnsError(t *testing.T) {
	var called bool
	classifier := ClassifierFunc(func(context.Context, string) (Classification, error) {
		called = true
		return Classification{Category: CategoryHard, Confidence: 0.95}, nil
	})
	r := newTestRouter(t, testConfig(), classifier)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := r.Route(ctx, "task")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
	if called {
		t.Error("classifier was called with a canceled context")
	}
}

func TestNewCopiesRouteMap(t *testing.T) {
	cfg := testConfig()
	classifier := ClassifierFunc(func(context.Context, string) (Classification, error) {
		return Classification{Category: CategoryTrivial, Confidence: 0.95}, nil
	})
	r := newTestRouter(t, cfg, classifier)

	cfg.Routes[CategoryTrivial] = Route{Model: "mutated"}

	route, err := r.Route(context.Background(), "task")
	if err != nil {
		t.Fatalf("Route() error: %v", err)
	}
	if route.Model != "model-trivial" {
		t.Errorf("model = %q, want %q", route.Model, "model-trivial")
	}
}
