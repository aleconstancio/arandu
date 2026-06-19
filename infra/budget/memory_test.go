package budget

import (
	"context"
	"testing"
	"time"
)

func TestInMemoryTrackerRecordAndGetCost(t *testing.T) {
	tr := NewInMemoryTracker()
	ctx := context.Background()

	if err := tr.RecordTurn(ctx, "turn-1", "tenant-A", "gpt-4", 100, 50, 0.05); err != nil {
		t.Fatalf("RecordTurn: %v", err)
	}
	if err := tr.RecordTurn(ctx, "turn-2", "tenant-A", "gpt-4", 200, 100, 0.12); err != nil {
		t.Fatalf("RecordTurn: %v", err)
	}

	total, err := tr.GetTenantCost(ctx, "tenant-A", 1*time.Minute)
	if err != nil {
		t.Fatalf("GetTenantCost: %v", err)
	}
	if diff := total - 0.17; diff > 0.0001 || diff < -0.0001 {
		t.Errorf("total = %f, want 0.17", total)
	}
}

func TestInMemoryTrackerGetTenantCostEmpty(t *testing.T) {
	tr := NewInMemoryTracker()
	total, err := tr.GetTenantCost(context.Background(), "unknown", 1*time.Minute)
	if err != nil {
		t.Fatalf("GetTenantCost: %v", err)
	}
	if total != 0 {
		t.Errorf("total = %f, want 0", total)
	}
}

func TestInMemoryTrackerGetTurnCost(t *testing.T) {
	tr := NewInMemoryTracker()
	ctx := context.Background()

	_ = tr.RecordTurn(ctx, "turn-42", "tenant-B", "gpt-4", 10, 5, 0.01)

	tc, err := tr.GetTurnCost(ctx, "turn-42")
	if err != nil {
		t.Fatalf("GetTurnCost: %v", err)
	}
	if tc.TenantID != "tenant-B" {
		t.Errorf("TenantID = %q, want %q", tc.TenantID, "tenant-B")
	}
	if tc.CostUSD != 0.01 {
		t.Errorf("CostUSD = %f, want 0.01", tc.CostUSD)
	}
}

func TestInMemoryTrackerGetTurnCostNotFound(t *testing.T) {
	tr := NewInMemoryTracker()
	_, err := tr.GetTurnCost(context.Background(), "nonexistent")
	if err == nil {
		t.Fatal("expected error for missing turn")
	}
}

func TestInMemoryTrackerCheckBudgetNoLimit(t *testing.T) {
	tr := NewInMemoryTracker()
	status, err := tr.CheckBudget(context.Background(), "tenant-X")
	if err != nil {
		t.Fatalf("CheckBudget: %v", err)
	}
	if status.Exceeded {
		t.Error("expected not exceeded when no budget set")
	}
}

func TestInMemoryTrackerCheckBudgetWithinLimit(t *testing.T) {
	tr := NewInMemoryTracker()
	ctx := context.Background()

	_ = tr.SetBudget(ctx, BudgetLimit{
		Key:        "tenant-Y",
		MaxCostUSD: 1.00,
		Period:     24 * time.Hour,
		AlertAt:    0.8,
	})
	_ = tr.RecordTurn(ctx, "t1", "tenant-Y", "gpt-4", 10, 5, 0.50)

	status, err := tr.CheckBudget(ctx, "tenant-Y")
	if err != nil {
		t.Fatalf("CheckBudget: %v", err)
	}
	if status.Exceeded {
		t.Error("expected not exceeded")
	}
	if status.Current != 0.50 {
		t.Errorf("Current = %f, want 0.50", status.Current)
	}
	if status.Remaining != 0.50 {
		t.Errorf("Remaining = %f, want 0.50", status.Remaining)
	}
	if status.AlertFired {
		t.Error("expected alert not fired at 50% with 80% threshold")
	}
}

func TestInMemoryTrackerCheckBudgetExceeded(t *testing.T) {
	tr := NewInMemoryTracker()
	ctx := context.Background()

	_ = tr.SetBudget(ctx, BudgetLimit{
		Key:        "tenant-Z",
		MaxCostUSD: 1.00,
		Period:     24 * time.Hour,
		AlertAt:    0.5,
	})
	_ = tr.RecordTurn(ctx, "t1", "tenant-Z", "gpt-4", 10, 5, 1.50)

	status, err := tr.CheckBudget(ctx, "tenant-Z")
	if err != nil {
		t.Fatalf("CheckBudget: %v", err)
	}
	if !status.Exceeded {
		t.Error("expected exceeded")
	}
	if !status.AlertFired {
		t.Error("expected alert fired")
	}
}

func TestInMemoryTrackerCheckBudgetAlertFiredNotExceeded(t *testing.T) {
	tr := NewInMemoryTracker()
	ctx := context.Background()

	_ = tr.SetBudget(ctx, BudgetLimit{
		Key:        "tenant-W",
		MaxCostUSD: 1.00,
		Period:     24 * time.Hour,
		AlertAt:    0.8,
	})
	_ = tr.RecordTurn(ctx, "t1", "tenant-W", "gpt-4", 10, 5, 0.90)

	status, err := tr.CheckBudget(ctx, "tenant-W")
	if err != nil {
		t.Fatalf("CheckBudget: %v", err)
	}
	if status.Exceeded {
		t.Error("expected not exceeded at 90%")
	}
	if !status.AlertFired {
		t.Error("expected alert fired at 90% with 80% threshold")
	}
}

func TestInMemoryTrackerMultipleTenants(t *testing.T) {
	tr := NewInMemoryTracker()
	ctx := context.Background()

	_ = tr.RecordTurn(ctx, "t1", "A", "gpt-4", 10, 5, 0.10)
	_ = tr.RecordTurn(ctx, "t2", "B", "gpt-4", 10, 5, 0.20)

	costA, _ := tr.GetTenantCost(ctx, "A", 1*time.Minute)
	costB, _ := tr.GetTenantCost(ctx, "B", 1*time.Minute)

	if costA != 0.10 {
		t.Errorf("costA = %f, want 0.10", costA)
	}
	if costB != 0.20 {
		t.Errorf("costB = %f, want 0.20", costB)
	}
}
