package budget

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/aleconstancio/talos/util/idgen"
)

// InMemoryTracker is a thread-safe CostTracker backed by maps. Suitable for
// development, testing, and single-process deployments.
type InMemoryTracker struct {
	mu     sync.RWMutex
	costs  map[string][]TokenCost // keyed by organizationID
	budgets map[string]BudgetLimit // keyed by limit key
}

// NewInMemoryTracker returns a ready-to-use in-memory tracker.
func NewInMemoryTracker() *InMemoryTracker {
	return &InMemoryTracker{
		costs:  make(map[string][]TokenCost),
		budgets: make(map[string]BudgetLimit),
	}
}

func (t *InMemoryTracker) RecordTurn(_ context.Context, turnID, organizationID, model string, inputTokens, outputTokens int, costUSD float64) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	tc := TokenCost{
		ID:           idgen.NewID(),
		TurnID:       turnID,
		OrganizationID:     organizationID,
		Model:        model,
		InputTokens:  inputTokens,
		OutputTokens: outputTokens,
		CostUSD:      costUSD,
		Timestamp:    time.Now().UTC(),
	}
	t.costs[organizationID] = append(t.costs[organizationID], tc)
	const maxEntriesPerOrganization = 1000
	if len(t.costs[organizationID]) > maxEntriesPerOrganization {
		t.costs[organizationID] = t.costs[organizationID][len(t.costs[organizationID])-maxEntriesPerOrganization:]
	}
	return nil
}

func (t *InMemoryTracker) GetOrganizationCost(_ context.Context, organizationID string, period time.Duration) (float64, error) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	cutoff := time.Now().UTC().Add(-period)
	var total float64
	for _, tc := range t.costs[organizationID] {
		if tc.Timestamp.After(cutoff) {
			total += tc.CostUSD
		}
	}
	return total, nil
}

func (t *InMemoryTracker) GetTurnCost(_ context.Context, turnID string) (*TokenCost, error) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	for _, entries := range t.costs {
		for i := range entries {
			if entries[i].TurnID == turnID {
				tc := entries[i]
				return &tc, nil
			}
		}
	}
	return nil, fmt.Errorf("turn %s not found", turnID)
}

func (t *InMemoryTracker) CheckBudget(_ context.Context, organizationID string) (*BudgetStatus, error) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	limit, ok := t.budgets[organizationID]
	if !ok {
		return &BudgetStatus{Exceeded: false}, nil
	}

	cutoff := time.Now().UTC().Add(-limit.Period)
	var current float64
	for _, tc := range t.costs[organizationID] {
		if tc.Timestamp.After(cutoff) {
			current += tc.CostUSD
		}
	}

	remaining := limit.MaxCostUSD - current
	exceeded := current >= limit.MaxCostUSD
	alertFired := limit.AlertAt > 0 && current >= limit.MaxCostUSD*limit.AlertAt

	return &BudgetStatus{
		Limit:      limit,
		Current:    current,
		Remaining:  remaining,
		Exceeded:   exceeded,
		AlertFired: alertFired,
	}, nil
}

func (t *InMemoryTracker) SetBudget(_ context.Context, limit BudgetLimit) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.budgets[limit.Key] = limit
	return nil
}
