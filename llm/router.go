package llm

import (
	"fmt"
	"sync"
)

// Router selects models by explicit ID, category override, or economic Tier.
type Router struct {
	mu           sync.RWMutex
	registry     *Registry
	categoryTier map[string]Tier
	tierOrder    map[Tier][]string
}

// NewRouter creates a Router backed by registry.
func NewRouter(registry *Registry) *Router {
	return &Router{
		registry:     registry,
		categoryTier: make(map[string]Tier),
		tierOrder:    make(map[Tier][]string),
	}
}

// BindCategory maps a task category (e.g. "extract", "plan") to a Tier.
func (r *Router) BindCategory(category string, tier Tier) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.categoryTier[category] = tier
}

// SetTierModels sets the ordered fallback list of model IDs for a Tier.
func (r *Router) SetTierModels(tier Tier, modelIDs ...string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := make([]string, len(modelIDs))
	copy(cp, modelIDs)
	r.tierOrder[tier] = cp
}

// Select resolves the best matching RoutedModel honoring capabilities and MaxCostMicro.
func (r *Router) Select(req RouteRequest) (RoutedModel, error) {
	if req.ModelID != "" {
		rm, ok := r.registry.Get(req.ModelID)
		if !ok {
			return RoutedModel{}, fmt.Errorf("llm: model %q not registered", req.ModelID)
		}
		return rm, nil
	}

	r.mu.RLock()
	tier := req.Tier
	if tier == "" && req.Category != "" {
		tier = r.categoryTier[req.Category]
	}
	if tier == "" {
		tier = TierStandard
	}
	candidates := append([]string(nil), r.tierOrder[tier]...)
	r.mu.RUnlock()

	for _, id := range candidates {
		rm, ok := r.registry.Get(id)
		if !ok {
			continue
		}
		if matchesRoute(rm.Spec, req) {
			return rm, nil
		}
	}

	for _, spec := range r.registry.List() {
		if spec.Tier != tier {
			continue
		}
		if rm, ok := r.registry.Get(spec.ID); ok && matchesRoute(rm.Spec, req) {
			return rm, nil
		}
	}

	return RoutedModel{}, fmt.Errorf("llm: no model available for tier %q", tier)
}

func matchesRoute(spec ModelSpec, req RouteRequest) bool {
	if req.RequireTools && !spec.CanCallTools {
		return false
	}
	if req.RequireReasoning && !spec.CanReason {
		return false
	}
	if req.MaxCostMicro > 0 && req.EstimatedTokens > 0 {
		est := spec.EstimateCostMicroCents(req.EstimatedTokens, req.EstimatedTokens/2)
		if est > req.MaxCostMicro {
			return false
		}
	}
	return true
}
