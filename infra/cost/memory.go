package cost

import (
	"context"
	"sync"
	"time"
)

const maxUsageHistory = 10000

// InMemoryTracker is a thread-safe in-memory cost tracker.
type InMemoryTracker struct {
	mu      sync.RWMutex
	usages  []TokenUsage
	budgets map[string]BudgetLimit
}

func NewInMemoryTracker() *InMemoryTracker {
	return &InMemoryTracker{
		budgets: make(map[string]BudgetLimit),
	}
}

func (t *InMemoryTracker) RecordUsage(ctx context.Context, usage TokenUsage) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if usage.Timestamp.IsZero() {
		usage.Timestamp = time.Now()
	}
	t.usages = append(t.usages, usage)
	// Evict old entries if too many
	if len(t.usages) > maxUsageHistory {
		t.usages = t.usages[len(t.usages)-maxUsageHistory:]
	}
	return nil
}

func (t *InMemoryTracker) RecordSessionUsage(ctx context.Context, sessionID string, usage TokenUsage) error {
	usage.Metadata = map[string]any{"session_id": sessionID}
	return t.RecordUsage(ctx, usage)
}

func (t *InMemoryTracker) GetTenantCost(ctx context.Context, tenantID string, period time.Duration) (float64, error) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	cutoff := time.Now().Add(-period)
	var total float64
	for _, u := range t.usages {
		if u.TenantID == tenantID && u.Timestamp.After(cutoff) {
			total += u.CostUSD
		}
	}
	return total, nil
}

func (t *InMemoryTracker) CheckBudget(ctx context.Context, tenantID string) (*BudgetStatus, error) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	budget, ok := t.budgets[tenantID]
	if !ok {
		return &BudgetStatus{OrganizationID: tenantID, Exceeded: false}, nil
	}

	cutoff := time.Now().Add(-budget.Period)
	var total float64
	for _, u := range t.usages {
		if u.TenantID == tenantID && u.Timestamp.After(cutoff) {
			total += u.CostUSD
		}
	}

	return &BudgetStatus{
		OrganizationID: tenantID,
		PeriodStart:    time.Now().Add(-budget.Period),
		PeriodEnd:      time.Now(),
		TotalCost:      total,
		Limit:          budget.MaxCost,
		Exceeded:       total >= budget.MaxCost,
	}, nil
}

func (t *InMemoryTracker) SetBudget(ctx context.Context, limit BudgetLimit) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.budgets[limit.OrganizationID] = limit
	return nil
}
