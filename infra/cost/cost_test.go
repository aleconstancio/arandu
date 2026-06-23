package cost

import (
	"context"
	"testing"
	"time"
)

func TestRecordAndGetCost(t *testing.T) {
	tracker := NewInMemoryTracker()
	ctx := context.Background()

	tracker.RecordUsage(ctx, TokenUsage{
		OrganizationID:  "organization-1",
		Model:     "gpt-4o",
		CostUSD:   0.05,
		Timestamp: time.Now(),
	})

	cost, err := tracker.GetOrganizationCost(ctx, "organization-1", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if cost != 0.05 {
		t.Errorf("expected 0.05, got %f", cost)
	}
}

func TestBudgetCheck(t *testing.T) {
	tracker := NewInMemoryTracker()
	ctx := context.Background()

	tracker.SetBudget(ctx, BudgetLimit{
		OrganizationID: "organization-1",
		MaxCost:  0.10,
		Period:   time.Hour,
	})

	tracker.RecordUsage(ctx, TokenUsage{
		OrganizationID:  "organization-1",
		CostUSD:   0.05,
		Timestamp: time.Now(),
	})

	status, err := tracker.CheckBudget(ctx, "organization-1")
	if err != nil {
		t.Fatal(err)
	}
	if status.Exceeded {
		t.Error("should not be exceeded at 0.05/0.10")
	}

	tracker.RecordUsage(ctx, TokenUsage{
		OrganizationID:  "organization-1",
		CostUSD:   0.06,
		Timestamp: time.Now(),
	})

	status, _ = tracker.CheckBudget(ctx, "organization-1")
	if !status.Exceeded {
		t.Error("should be exceeded at 0.11/0.10")
	}
}
