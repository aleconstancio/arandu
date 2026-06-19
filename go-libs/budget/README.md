# budget — Cost Tracking and Budget Enforcement

Package `budget` (github.com/aleconstancio/thoth/go-libs/budget) records LLM token
usage per turn and enforces tenant-level spending caps with configurable alert thresholds.

## Key Types

| Type | Purpose |
|---|---|
| `CostTracker` | Interface: record usage, query costs, check/set budget limits |
| `InMemoryTracker` | Thread-safe map-backed implementation (dev/testing) |
| `PostgresTracker` | PostgreSQL-backed implementation with schema migration |
| `TokenCost` | A single completion's token counts and USD cost |
| `BudgetLimit` | Spending cap with period and alert fraction |
| `BudgetStatus` | Current spend vs. limit (remaining, exceeded, alert fired) |

## Usage

```go
import "github.com/aleconstancio/thoth/go-libs/budget"

// In-memory tracker (single-process / tests)
tracker := budget.NewInMemoryTracker()

// Or PostgreSQL tracker
tracker := budget.NewPostgresTracker(db)
tracker.Migrate(ctx) // creates tables on first run

// Set a budget: $50/day per tenant
tracker.SetBudget(ctx, budget.BudgetLimit{
    Key:        "tenant:acme",
    MaxCostUSD: 50,
    Period:     24 * time.Hour,
    AlertAt:    0.8, // alert at 80%
})

// Record LLM usage after each completion
tracker.RecordTurn(ctx, turnID, "acme", "gpt-4", 1200, 340, 0.042)

// Check budget before generating
status, _ := tracker.CheckBudget(ctx, "tenant:acme")
if status.Exceeded {
    // reject or degrade
}
```

## Package Path

```
github.com/aleconstancio/thoth/go-libs/budget
```
