package billing

import (
	"context"
	"testing"
	"time"
)

func TestInMemoryRecordUsage(t *testing.T) {
	tr := NewInMemoryTracker()
	ctx := context.Background()

	err := tr.RecordUsage(ctx, Usage{
		OrganizationID: "org-1",
		Model:          "gpt-4",
		InputTokens:    100,
		OutputTokens:   50,
		CostUSD:        0.01,
	})
	if err != nil {
		t.Fatal(err)
	}

	cost, err := tr.GetOrganizationCost(ctx, "org-1", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if cost != 0.01 {
		t.Errorf("cost = %f, want 0.01", cost)
	}
}

func TestInMemoryRecordTurn(t *testing.T) {
	tr := NewInMemoryTracker()
	ctx := context.Background()

	err := tr.RecordTurn(ctx, "turn-1", "org-1", "gpt-4", 100, 50, 0.01)
	if err != nil {
		t.Fatal(err)
	}

	tc, err := tr.GetTurnCost(ctx, "turn-1")
	if err != nil {
		t.Fatal(err)
	}
	if tc == nil {
		t.Fatal("turn cost not found")
	}
	if tc.CostUSD != 0.01 {
		t.Errorf("cost = %f, want 0.01", tc.CostUSD)
	}
}

func TestInMemoryBudget(t *testing.T) {
	tr := NewInMemoryTracker()
	ctx := context.Background()

	err := tr.SetBudget(ctx, BudgetLimit{
		Key:        "org-1",
		MaxCostUSD: 1.0,
		Period:     24 * time.Hour,
		AlertAt:    0.8,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Record usage below budget
	tr.RecordTurn(ctx, "t1", "org-1", "gpt-4", 100, 50, 0.5)

	status, err := tr.CheckBudget(ctx, "org-1")
	if err != nil {
		t.Fatal(err)
	}
	if status.Exceeded {
		t.Error("should not be exceeded")
	}
	if status.AlertFired {
		t.Error("alert should not have fired")
	}

	// Record usage above alert threshold
	tr.RecordTurn(ctx, "t2", "org-1", "gpt-4", 100, 50, 0.4)

	status, err = tr.CheckBudget(ctx, "org-1")
	if err != nil {
		t.Fatal(err)
	}
	if !status.AlertFired {
		t.Error("alert should have fired at 90%")
	}
	if status.Exceeded {
		t.Error("should not be exceeded yet")
	}

	// Exceed budget
	tr.RecordTurn(ctx, "t3", "org-1", "gpt-4", 100, 50, 0.2)

	status, err = tr.CheckBudget(ctx, "org-1")
	if err != nil {
		t.Fatal(err)
	}
	if !status.Exceeded {
		t.Error("should be exceeded")
	}
}

func TestInMemoryNoBudget(t *testing.T) {
	tr := NewInMemoryTracker()
	ctx := context.Background()

	status, err := tr.CheckBudget(ctx, "nonexistent")
	if err != nil {
		t.Fatal(err)
	}
	if status.Exceeded {
		t.Error("should not be exceeded when no budget set")
	}
}
