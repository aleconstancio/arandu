package maat

import "sort"

// AllocateResult holds the output of the priority-weighted allocation.
type AllocateResult struct {
	// Items contains the final items per layer after budget truncation.
	Items map[string][]ContextItem
	// TokenUsage records actual tokens consumed per layer.
	TokenUsage map[string]int
	// Truncated lists layer names that had items dropped due to budget.
	Truncated []string
}

// Allocate executes priority-weighted proportional allocation with surplus
// redistribution. This is the core budgeting algorithm:
//
//  1. Initial Proportionality: each layer gets (priority / totalPriority) * budget.
//  2. Surplus Harvesting: layers needing fewer tokens release their surplus.
//  3. Priority-Ordered Redistribution: surplus goes to over-budget layers (highest first).
//  4. Floor Enforcement: layers below min_tokens are dropped, budget reclaimed.
//  5. Truncation: items within each layer are cut to fit the layer's budget.
func Allocate(budget int, layers []Layer, retrieved map[string][]ContextItem) AllocateResult {
	if len(layers) == 0 {
		return AllocateResult{
			Items:      make(map[string][]ContextItem),
			TokenUsage: make(map[string]int),
		}
	}

	// Sort layers by priority descending for stable processing.
	sorted := make([]Layer, len(layers))
	copy(sorted, layers)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Priority > sorted[j].Priority
	})

	// Step 0.5: Global deduplication by ID (highest priority wins).
	seenIDs := make(map[string]bool)
	working := make(map[string][]ContextItem, len(sorted))
	for _, layer := range sorted {
		var deduped []ContextItem
		for _, item := range retrieved[layer.Name] {
			if !seenIDs[item.ID] {
				seenIDs[item.ID] = true
				deduped = append(deduped, item)
			}
		}
		working[layer.Name] = deduped
	}

	// Pre-calculate actual token needs per layer.
	needs := make(map[string]int, len(sorted))
	for name, items := range working {
		total := 0
		for _, item := range items {
			total += item.TokenCount
		}
		needs[name] = total
	}

	// Step 1: Calculate initial proportional allocations.
	totalWeight := 0
	for _, layer := range sorted {
		totalWeight += layer.Priority
	}
	if totalWeight == 0 {
		totalWeight = 1 // Avoid division by zero.
	}

	allocated := make(map[string]int, len(sorted))
	for _, layer := range sorted {
		ideal := (float64(layer.Priority) / float64(totalWeight)) * float64(budget)
		actual := needs[layer.Name]
		alloc := int(ideal)
		if actual < alloc {
			alloc = actual
		}
		if layer.MaxTokens < alloc {
			alloc = layer.MaxTokens
		}
		allocated[layer.Name] = alloc
	}

	// Step 2 & 3: Redistribute surplus.
	usedTotal := 0
	for _, v := range allocated {
		usedTotal += v
	}
	surplus := budget - usedTotal
	surplus = redistribute(surplus, sorted, needs, allocated, false)

	// Step 3.5: Enforce minimum floors.
	surplus = enforceFloors(surplus, sorted, needs, allocated)

	// Step 4: Truncate items to fit budgets.
	return truncateToBudget(sorted, working, allocated)
}

// redistribute gives leftover tokens to over-budget layers in priority order.
func redistribute(surplus int, layers []Layer, needs, allocated map[string]int, excludeDropped bool) int {
	for _, layer := range layers {
		if surplus <= 0 {
			break
		}
		if needs[layer.Name] <= allocated[layer.Name] {
			continue
		}
		if excludeDropped && allocated[layer.Name] == 0 && layer.MinTokens > 0 {
			continue
		}
		shortfall := needs[layer.Name] - allocated[layer.Name]
		maxGrant := layer.MaxTokens - allocated[layer.Name]
		grant := surplus
		if shortfall < grant {
			grant = shortfall
		}
		if maxGrant < grant {
			grant = maxGrant
		}
		if grant > 0 {
			allocated[layer.Name] += grant
			surplus -= grant
		}
	}
	return surplus
}

// enforceFloors drops layers that don't meet min_tokens and reclaims their budget.
func enforceFloors(surplus int, layers []Layer, needs, allocated map[string]int) int {
	maxIter := len(layers) * 2
	for iter := 0; iter < maxIter; iter++ {
		changed := false
		for _, layer := range layers {
			if allocated[layer.Name] > 0 && allocated[layer.Name] < layer.MinTokens {
				surplus += allocated[layer.Name]
				allocated[layer.Name] = 0
				changed = true
				surplus = redistribute(surplus, layers, needs, allocated, true)
			}
		}
		if !changed {
			break
		}
	}
	return surplus
}

// truncateToBudget selects items within each layer's allocated budget, sorted by relevance.
func truncateToBudget(layers []Layer, items map[string][]ContextItem, allocated map[string]int) AllocateResult {
	result := AllocateResult{
		Items:      make(map[string][]ContextItem, len(layers)),
		TokenUsage: make(map[string]int, len(layers)),
	}

	for _, layer := range layers {
		layerItems := items[layer.Name]

		// Sort by relevance descending (highest relevance kept first).
		sorted := make([]ContextItem, len(layerItems))
		copy(sorted, layerItems)
		sort.Slice(sorted, func(i, j int) bool {
			return sorted[i].Relevance > sorted[j].Relevance
		})

		layerBudget := allocated[layer.Name]
		var kept []ContextItem
		usedTokens := 0

		for _, item := range sorted {
			if usedTokens+item.TokenCount <= layerBudget {
				kept = append(kept, item)
				usedTokens += item.TokenCount
			} else {
				if !containsStr(result.Truncated, layer.Name) {
					result.Truncated = append(result.Truncated, layer.Name)
				}
			}
		}

		// Re-check floor after truncation.
		if usedTokens > 0 && usedTokens < layer.MinTokens {
			kept = nil
			usedTokens = 0
			if !containsStr(result.Truncated, layer.Name) {
				result.Truncated = append(result.Truncated, layer.Name)
			}
		}

		result.Items[layer.Name] = kept
		result.TokenUsage[layer.Name] = usedTokens
	}

	return result
}

func containsStr(s []string, val string) bool {
	for _, v := range s {
		if v == val {
			return true
		}
	}
	return false
}
