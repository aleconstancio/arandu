package usage

import (
	"context"
	"errors"
	"math"
	"testing"
	"time"
)

var fixedNow = time.Date(2026, 11, 8, 12, 0, 0, 0, time.UTC)

func newTestAggregator(t *testing.T, opts ...Option) *Aggregator {
	t.Helper()
	clock := func() time.Time { return fixedNow }
	store := NewMemoryStore(WithStoreClock(clock))
	options := append([]Option{WithClock(clock)}, opts...)
	aggregator, err := NewAggregator(store, options...)
	if err != nil {
		t.Fatalf("NewAggregator: %v", err)
	}
	return aggregator
}

func mustRate(t *testing.T, provider, model string, prices USDPerMillion) ModelRate {
	t.Helper()
	rate, err := NewModelRate(provider, model, prices)
	if err != nil {
		t.Fatalf("NewModelRate(%s): %v", model, err)
	}
	return rate
}

func mustRegisterRates(t *testing.T, aggregator *Aggregator, rates ...ModelRate) {
	t.Helper()
	for i := range rates {
		if err := aggregator.RegisterRate(&rates[i]); err != nil {
			t.Fatalf("RegisterRate(%s): %v", rates[i].Model, err)
		}
	}
}

func testRecord(eventID, tenantID, runID, model string, at time.Time, tokens Tokens) UsageRecord {
	return UsageRecord{
		EventID:  eventID,
		TenantID: tenantID,
		RunID:    runID,
		Attempt:  1,
		Model:    model,
		At:       at,
		Tokens:   tokens,
	}
}

func mustRecord(t *testing.T, aggregator *Aggregator, record UsageRecord) RecordResult {
	t.Helper()
	result, err := aggregator.Record(context.Background(), &record)
	if err != nil {
		t.Fatalf("Record(%s): %v", record.EventID, err)
	}
	return result
}

func mustAggregate(t *testing.T, aggregator *Aggregator, query *Query) []Aggregate {
	t.Helper()
	rows, err := aggregator.Aggregate(context.Background(), query)
	if err != nil {
		t.Fatalf("Aggregate: %v", err)
	}
	return rows
}

func assertAggregate(t *testing.T, got, want Aggregate) {
	t.Helper()
	if got.TenantID != want.TenantID {
		t.Errorf("tenant = %q, want %q", got.TenantID, want.TenantID)
	}
	if got.RunID != want.RunID {
		t.Errorf("run = %q, want %q", got.RunID, want.RunID)
	}
	if got.Model != want.Model {
		t.Errorf("model = %q, want %q", got.Model, want.Model)
	}
	if !got.Period.Start.Equal(want.Period.Start) {
		t.Errorf("period start = %s, want %s", got.Period.Start, want.Period.Start)
	}
	if !got.Period.End.Equal(want.Period.End) {
		t.Errorf("period end = %s, want %s", got.Period.End, want.Period.End)
	}
	if got.Records != want.Records {
		t.Errorf("records = %d, want %d", got.Records, want.Records)
	}
	if got.Tokens != want.Tokens {
		t.Errorf("tokens = %+v, want %+v", got.Tokens, want.Tokens)
	}
	if got.CostMicroCents != want.CostMicroCents {
		t.Errorf("cost = %d micro-cents, want %d", got.CostMicroCents, want.CostMicroCents)
	}
}

func TestAggregatorTotalsAndGrouping(t *testing.T) {
	aggregator := newTestAggregator(t)
	alphaRate := mustRate(t, "openrouter", "alpha", USDPerMillion{
		Input:      3.00,
		Output:     15.00,
		Reasoning:  15.00,
		CacheRead:  0.30,
		CacheWrite: 3.75,
	})
	betaRate := mustRate(t, "", "beta", USDPerMillion{Input: 1.00, Output: 2.00})
	mustRegisterRates(t, aggregator, alphaRate, betaRate)

	day1 := time.Date(2026, 11, 8, 0, 0, 0, 0, time.UTC)
	day2 := time.Date(2026, 11, 9, 0, 0, 0, 0, time.UTC)
	recordA := testRecord("evt-a", "tenant-a", "run-1", "alpha", day1.Add(9*time.Hour+15*time.Minute), Tokens{
		InputTokens:      1_000_000,
		OutputTokens:     200_000,
		ReasoningTokens:  100_000,
		CacheReadTokens:  1_000_000,
		CacheWriteTokens: 400_000,
	})
	recordA.Provider = "openrouter"
	recordB := testRecord("evt-b", "tenant-a", "run-1", "alpha", day1.Add(23*time.Hour+59*time.Minute+59*time.Second), Tokens{
		InputTokens:  500_000,
		OutputTokens: 100_000,
	})
	recordB.Provider = "openrouter"
	recordC := testRecord("evt-c", "tenant-a", "run-2", "beta", day1.Add(10*time.Hour+30*time.Minute), Tokens{
		InputTokens:  250_000,
		OutputTokens: 50_000,
	})
	recordC.Provider = "other"
	recordD := testRecord("evt-d", "tenant-a", "run-1", "alpha", day2, Tokens{
		InputTokens:  100_000,
		OutputTokens: 10_000,
	})
	recordD.Provider = "openrouter"
	for _, record := range []UsageRecord{recordA, recordB, recordC, recordD} {
		if result := mustRecord(t, aggregator, record); !result.Created {
			t.Fatalf("record %s was not created", record.EventID)
		}
	}

	totalTokens := Tokens{
		InputTokens:      1_850_000,
		OutputTokens:     360_000,
		ReasoningTokens:  100_000,
		CacheReadTokens:  1_000_000,
		CacheWriteTokens: 400_000,
	}
	totals := mustAggregate(t, aggregator, &Query{Filter: Filter{TenantID: "tenant-a"}})
	if len(totals) != 1 {
		t.Fatalf("tenant totals rows = %d, want 1", len(totals))
	}
	assertAggregate(t, totals[0], Aggregate{
		TenantID:       "tenant-a",
		Records:        4,
		Tokens:         totalTokens,
		CostMicroCents: 1_310_000_000,
	})

	byRun := mustAggregate(t, aggregator, &Query{
		Filter:  Filter{TenantID: "tenant-a"},
		GroupBy: []Dimension{DimensionRun},
	})
	if len(byRun) != 2 {
		t.Fatalf("run rows = %d, want 2", len(byRun))
	}
	assertAggregate(t, byRun[0], Aggregate{
		TenantID: "tenant-a",
		RunID:    "run-1",
		Records:  3,
		Tokens: Tokens{
			InputTokens:      1_600_000,
			OutputTokens:     310_000,
			ReasoningTokens:  100_000,
			CacheReadTokens:  1_000_000,
			CacheWriteTokens: 400_000,
		},
		CostMicroCents: 1_275_000_000,
	})
	assertAggregate(t, byRun[1], Aggregate{
		TenantID:       "tenant-a",
		RunID:          "run-2",
		Records:        1,
		Tokens:         Tokens{InputTokens: 250_000, OutputTokens: 50_000},
		CostMicroCents: 35_000_000,
	})

	byModel := mustAggregate(t, aggregator, &Query{
		Filter:  Filter{TenantID: "tenant-a"},
		GroupBy: []Dimension{DimensionModel},
	})
	if len(byModel) != 2 {
		t.Fatalf("model rows = %d, want 2", len(byModel))
	}
	assertAggregate(t, byModel[0], Aggregate{
		TenantID:       "tenant-a",
		Model:          "alpha",
		Records:        3,
		Tokens:         Tokens{InputTokens: 1_600_000, OutputTokens: 310_000, ReasoningTokens: 100_000, CacheReadTokens: 1_000_000, CacheWriteTokens: 400_000},
		CostMicroCents: 1_275_000_000,
	})
	assertAggregate(t, byModel[1], Aggregate{
		TenantID:       "tenant-a",
		Model:          "beta",
		Records:        1,
		Tokens:         Tokens{InputTokens: 250_000, OutputTokens: 50_000},
		CostMicroCents: 35_000_000,
	})

	byDay := mustAggregate(t, aggregator, &Query{
		Filter:  Filter{TenantID: "tenant-a"},
		GroupBy: []Dimension{DimensionPeriod},
		Bucket:  GranularityDay,
	})
	if len(byDay) != 2 {
		t.Fatalf("day rows = %d, want 2", len(byDay))
	}
	assertAggregate(t, byDay[0], Aggregate{
		TenantID:       "tenant-a",
		Period:         Period{Start: day1, End: day2},
		Records:        3,
		Tokens:         Tokens{InputTokens: 1_750_000, OutputTokens: 350_000, ReasoningTokens: 100_000, CacheReadTokens: 1_000_000, CacheWriteTokens: 400_000},
		CostMicroCents: 1_265_000_000,
	})
	assertAggregate(t, byDay[1], Aggregate{
		TenantID:       "tenant-a",
		Period:         Period{Start: day2, End: day2.AddDate(0, 0, 1)},
		Records:        1,
		Tokens:         Tokens{InputTokens: 100_000, OutputTokens: 10_000},
		CostMicroCents: 45_000_000,
	})

	byRunDay := mustAggregate(t, aggregator, &Query{
		Filter:  Filter{TenantID: "tenant-a"},
		GroupBy: []Dimension{DimensionRun, DimensionPeriod},
		Bucket:  GranularityDay,
	})
	if len(byRunDay) != 3 {
		t.Fatalf("run/day rows = %d, want 3", len(byRunDay))
	}
	assertAggregate(t, byRunDay[0], Aggregate{
		TenantID:       "tenant-a",
		RunID:          "run-1",
		Period:         Period{Start: day1, End: day2},
		Records:        2,
		Tokens:         Tokens{InputTokens: 1_500_000, OutputTokens: 300_000, ReasoningTokens: 100_000, CacheReadTokens: 1_000_000, CacheWriteTokens: 400_000},
		CostMicroCents: 1_230_000_000,
	})
	assertAggregate(t, byRunDay[1], Aggregate{
		TenantID:       "tenant-a",
		RunID:          "run-2",
		Period:         Period{Start: day1, End: day2},
		Records:        1,
		Tokens:         Tokens{InputTokens: 250_000, OutputTokens: 50_000},
		CostMicroCents: 35_000_000,
	})
	assertAggregate(t, byRunDay[2], Aggregate{
		TenantID:       "tenant-a",
		RunID:          "run-1",
		Period:         Period{Start: day2, End: day2.AddDate(0, 0, 1)},
		Records:        1,
		Tokens:         Tokens{InputTokens: 100_000, OutputTokens: 10_000},
		CostMicroCents: 45_000_000,
	})
}

func TestAggregatorFilterBoundaries(t *testing.T) {
	aggregator := newTestAggregator(t)
	day1 := time.Date(2026, 11, 8, 0, 0, 0, 0, time.UTC)
	day2 := day1.AddDate(0, 0, 1)
	records := []UsageRecord{
		testRecord("early", "tenant-a", "run-1", "m", day1.Add(9*time.Hour+15*time.Minute), Tokens{InputTokens: 10}),
		testRecord("at-from", "tenant-a", "run-1", "m", day1.Add(10*time.Hour), Tokens{InputTokens: 20}),
		testRecord("before-to", "tenant-a", "run-1", "m", day2.Add(-time.Nanosecond), Tokens{InputTokens: 30}),
		testRecord("at-to", "tenant-a", "run-1", "m", day2, Tokens{InputTokens: 40}),
	}
	for _, record := range records {
		mustRecord(t, aggregator, record)
	}

	rows := mustAggregate(t, aggregator, &Query{Filter: Filter{
		TenantID: "tenant-a",
		From:     day1.Add(10 * time.Hour),
		To:       day2,
	}})
	if len(rows) != 1 {
		t.Fatalf("rows = %d, want 1", len(rows))
	}
	if rows[0].Records != 2 || rows[0].Tokens.InputTokens != 50 {
		t.Errorf("window totals = %+v, want 2 records and 50 input tokens", rows[0])
	}

	byRun := mustAggregate(t, aggregator, &Query{Filter: Filter{TenantID: "tenant-a", RunID: "run-1"}})
	if len(byRun) != 1 || byRun[0].Records != 4 {
		t.Fatalf("run filter = %+v, want 4 records", byRun)
	}
}

func TestAggregatorTenantIsolation(t *testing.T) {
	aggregator := newTestAggregator(t)
	mustRecord(t, aggregator, testRecord("a-1", "tenant-a", "run-1", "m", fixedNow, Tokens{InputTokens: 10}))
	mustRecord(t, aggregator, testRecord("b-1", "tenant-b", "run-1", "m", fixedNow, Tokens{InputTokens: 20}))

	tenantA := mustAggregate(t, aggregator, &Query{Filter: Filter{TenantID: "tenant-a"}})
	tenantB := mustAggregate(t, aggregator, &Query{Filter: Filter{TenantID: "tenant-b"}})
	if tenantA[0].Records != 1 || tenantA[0].Tokens.InputTokens != 10 {
		t.Errorf("tenant-a totals = %+v", tenantA[0])
	}
	if tenantB[0].Records != 1 || tenantB[0].Tokens.InputTokens != 20 {
		t.Errorf("tenant-b totals = %+v", tenantB[0])
	}
}

func TestAggregatorIdempotentRecord(t *testing.T) {
	aggregator := newTestAggregator(t)
	base := testRecord("evt-1", "tenant-a", "run-1", "m", fixedNow.Add(-time.Minute), Tokens{InputTokens: 100, OutputTokens: 10})

	first := mustRecord(t, aggregator, base)
	if !first.Created {
		t.Fatal("first record was not created")
	}
	retry := base
	retry.At = fixedNow
	second := mustRecord(t, aggregator, retry)
	if second.Created {
		t.Fatal("duplicate record was reported as created")
	}

	rows := mustAggregate(t, aggregator, &Query{Filter: Filter{TenantID: "tenant-a"}})
	if rows[0].Records != 1 || rows[0].Tokens.InputTokens != 100 {
		t.Fatalf("totals after duplicate = %+v, want one record", rows[0])
	}

	nextAttempt := base
	nextAttempt.Attempt = 2
	if result := mustRecord(t, aggregator, nextAttempt); !result.Created {
		t.Fatal("same event on another attempt should be a distinct record")
	}

	nextRun := base
	nextRun.RunID = "run-2"
	if result := mustRecord(t, aggregator, nextRun); !result.Created {
		t.Fatal("same event on another run should be a distinct record")
	}

	conflict := base
	conflict.Tokens.InputTokens++
	if _, err := aggregator.Record(context.Background(), &conflict); !errors.Is(err, ErrRecordConflict) {
		t.Fatalf("conflicting record error = %v, want ErrRecordConflict", err)
	}
}

func TestAggregatorEmptyData(t *testing.T) {
	aggregator := newTestAggregator(t)

	rows := mustAggregate(t, aggregator, &Query{Filter: Filter{TenantID: "tenant-a"}})
	if len(rows) != 1 {
		t.Fatalf("ungrouped rows = %d, want 1", len(rows))
	}
	assertAggregate(t, rows[0], Aggregate{TenantID: "tenant-a"})

	byModel := mustAggregate(t, aggregator, &Query{
		Filter:  Filter{TenantID: "tenant-a"},
		GroupBy: []Dimension{DimensionModel},
	})
	if len(byModel) != 0 {
		t.Fatalf("grouped rows = %d, want 0", len(byModel))
	}

	byPeriod := mustAggregate(t, aggregator, &Query{
		Filter:  Filter{TenantID: "tenant-a"},
		GroupBy: []Dimension{DimensionPeriod},
		Bucket:  GranularityMonth,
	})
	if len(byPeriod) != 0 {
		t.Fatalf("period rows = %d, want 0", len(byPeriod))
	}
}

func TestAggregatorPeriodBoundaries(t *testing.T) {
	aggregator := newTestAggregator(t)
	hourStart := time.Date(2026, 11, 8, 10, 0, 0, 0, time.UTC)
	mustRecord(t, aggregator, testRecord("last-ns", "tenant-a", "run-1", "m", hourStart.Add(time.Hour-time.Nanosecond), Tokens{InputTokens: 1}))
	mustRecord(t, aggregator, testRecord("next-hour", "tenant-a", "run-1", "m", hourStart.Add(time.Hour), Tokens{InputTokens: 2}))

	hourly := mustAggregate(t, aggregator, &Query{
		Filter:  Filter{TenantID: "tenant-a"},
		GroupBy: []Dimension{DimensionPeriod},
		Bucket:  GranularityHour,
	})
	if len(hourly) != 2 {
		t.Fatalf("hourly rows = %d, want 2", len(hourly))
	}
	if !hourly[0].Period.Start.Equal(hourStart) || !hourly[0].Period.End.Equal(hourStart.Add(time.Hour)) {
		t.Errorf("first hour period = %+v", hourly[0].Period)
	}
	if !hourly[1].Period.Start.Equal(hourStart.Add(time.Hour)) {
		t.Errorf("second hour start = %s", hourly[1].Period.Start)
	}

	newYear := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	mustRecord(t, aggregator, testRecord("dec", "tenant-a", "run-1", "m", newYear.Add(-time.Nanosecond), Tokens{InputTokens: 3}))
	mustRecord(t, aggregator, testRecord("jan", "tenant-a", "run-1", "m", newYear, Tokens{InputTokens: 4}))

	monthly := mustAggregate(t, aggregator, &Query{
		Filter: Filter{
			TenantID: "tenant-a",
			From:     time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
		},
		GroupBy: []Dimension{DimensionPeriod},
		Bucket:  GranularityMonth,
	})
	if len(monthly) != 2 {
		t.Fatalf("monthly rows = %d, want 2", len(monthly))
	}
	if !monthly[0].Period.Start.Equal(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("December start = %s", monthly[0].Period.Start)
	}
	if !monthly[1].Period.Start.Equal(newYear) {
		t.Errorf("January start = %s", monthly[1].Period.Start)
	}
}

func TestAggregatorOverflowGuard(t *testing.T) {
	half := int64(math.MaxInt64/2 + 1)

	t.Run("tokens", func(t *testing.T) {
		aggregator := newTestAggregator(t)
		mustRecord(t, aggregator, testRecord("t1", "tenant-a", "run-1", "m", fixedNow, Tokens{InputTokens: half}))
		mustRecord(t, aggregator, testRecord("t2", "tenant-a", "run-1", "m", fixedNow, Tokens{InputTokens: half}))

		if _, err := aggregator.Aggregate(context.Background(), &Query{Filter: Filter{TenantID: "tenant-a"}}); !errors.Is(err, ErrOverflow) {
			t.Fatalf("token aggregate error = %v, want ErrOverflow", err)
		}
	})

	t.Run("cost", func(t *testing.T) {
		aggregator := newTestAggregator(t)
		first := testRecord("c1", "tenant-a", "run-1", "m", fixedNow, Tokens{})
		first.CostReported = true
		first.CostMicroCents = half
		second := first
		second.EventID = "c2"
		mustRecord(t, aggregator, first)
		mustRecord(t, aggregator, second)

		if _, err := aggregator.Aggregate(context.Background(), &Query{Filter: Filter{TenantID: "tenant-a"}}); !errors.Is(err, ErrOverflow) {
			t.Fatalf("cost aggregate error = %v, want ErrOverflow", err)
		}
	})

	t.Run("tokens total", func(t *testing.T) {
		tokens := Tokens{InputTokens: math.MaxInt64, OutputTokens: 1}
		if _, err := tokens.Total(); !errors.Is(err, ErrOverflow) {
			t.Fatalf("Tokens.Total error = %v, want ErrOverflow", err)
		}
	})
}

func TestAggregatorQuotaHook(t *testing.T) {
	var (
		calls    int
		statuses []BudgetStatus
		last     *QuotaRequest
	)
	hook := func(_ context.Context, request *QuotaRequest) error {
		calls++
		copied := *request
		last = &copied
		status, err := request.Run.CheckBudget(Budget{MaxCostMicroCents: 100})
		if err != nil {
			return err
		}
		statuses = append(statuses, status)
		if status.Exceeded {
			return ErrQuotaExceeded
		}
		return nil
	}
	aggregator := newTestAggregator(t, WithHooks(Hooks{Quota: hook}))

	recordCost := func(eventID string, cost int64) UsageRecord {
		record := testRecord(eventID, "tenant-a", "run-1", "m", fixedNow, Tokens{InputTokens: 1})
		record.CostReported = true
		record.CostMicroCents = cost
		return record
	}

	if result := mustRecord(t, aggregator, recordCost("e1", 60)); !result.Created {
		t.Fatal("first record was not created")
	}
	if calls != 1 || statuses[0].Warning || statuses[0].Exceeded {
		t.Fatalf("first hook status = %+v, calls = %d", statuses[0], calls)
	}
	if last.Run.CostMicroCents != 60 || last.Tenant.CostMicroCents != 60 {
		t.Fatalf("first request budgets = run %d, tenant %d", last.Run.CostMicroCents, last.Tenant.CostMicroCents)
	}

	mustRecord(t, aggregator, recordCost("e2", 30))
	if calls != 2 || !statuses[1].Warning || statuses[1].Exceeded {
		t.Fatalf("second hook status = %+v, calls = %d", statuses[1], calls)
	}

	third := recordCost("e3", 20)
	result, err := aggregator.Record(context.Background(), &third)
	if !errors.Is(err, ErrQuotaExceeded) {
		t.Fatalf("third record error = %v, want ErrQuotaExceeded", err)
	}
	if !result.Created || result.Record.EventID != "e3" {
		t.Fatalf("quota-rejected record result = %+v, want committed e3", result)
	}
	if calls != 3 || !statuses[2].Exceeded || last.Run.CostMicroCents != 110 {
		t.Fatalf("third hook status = %+v, calls = %d", statuses[2], calls)
	}

	retry := recordCost("e3", 20)
	retried, err := aggregator.Record(context.Background(), &retry)
	if err != nil {
		t.Fatalf("retry after quota error: %v", err)
	}
	if retried.Created || calls != 3 {
		t.Fatalf("retry created = %v, calls = %d; want idempotent duplicate without hook", retried.Created, calls)
	}

	rows := mustAggregate(t, aggregator, &Query{Filter: Filter{TenantID: "tenant-a"}})
	if rows[0].Records != 3 || rows[0].CostMicroCents != 110 {
		t.Errorf("totals after quota = %+v, want 3 records and 110 micro-cents", rows[0])
	}
}

func TestBudgetStatus(t *testing.T) {
	aggregate := &Aggregate{
		CostMicroCents: 80,
		Tokens:         Tokens{InputTokens: 50, OutputTokens: 30},
	}
	status, err := aggregate.CheckBudget(Budget{MaxCostMicroCents: 100, MaxTokens: 100})
	if err != nil {
		t.Fatalf("CheckBudget: %v", err)
	}
	if !status.Warning || status.Exceeded {
		t.Errorf("status = %+v, want warning without exceeded", status)
	}
	if status.RemainingCostMicroCents != 20 || status.RemainingTokens != 20 {
		t.Errorf("remaining = %d/%d, want 20/20", status.RemainingCostMicroCents, status.RemainingTokens)
	}

	aggregate.CostMicroCents = 100
	status, err = aggregate.CheckBudget(Budget{MaxCostMicroCents: 100, MaxTokens: 100})
	if err != nil {
		t.Fatalf("CheckBudget at limit: %v", err)
	}
	if !status.Exceeded || status.Warning {
		t.Errorf("status at limit = %+v, want exceeded without warning", status)
	}
	if status.RemainingCostMicroCents != 0 {
		t.Errorf("remaining at limit = %d, want 0", status.RemainingCostMicroCents)
	}

	status, err = aggregate.CheckBudget(Budget{})
	if err != nil {
		t.Fatalf("CheckBudget unbounded: %v", err)
	}
	if status.Exceeded || status.Warning {
		t.Errorf("unbounded status = %+v, want neither exceeded nor warning", status)
	}

	for _, budget := range []Budget{
		{MaxCostMicroCents: -1},
		{MaxTokens: -1},
		{WarnAtBasisPoints: -1},
		{WarnAtBasisPoints: 10_001},
	} {
		if _, err := aggregate.CheckBudget(budget); !errors.Is(err, ErrInvalidBudget) {
			t.Errorf("CheckBudget(%+v) error = %v, want ErrInvalidBudget", budget, err)
		}
	}
}

func TestReportedCostWinsOverRate(t *testing.T) {
	aggregator := newTestAggregator(t)
	rate := mustRate(t, "", "m", USDPerMillion{Input: 3.00, Output: 15.00})
	mustRegisterRates(t, aggregator, rate)

	record := testRecord("evt", "tenant-a", "run-1", "m", fixedNow, Tokens{InputTokens: 1_000_000})
	record.CostReported = true
	record.CostMicroCents = 7
	result := mustRecord(t, aggregator, record)
	if result.Record.CostMicroCents != 7 {
		t.Fatalf("cost = %d, want provider-reported 7", result.Record.CostMicroCents)
	}

	rows := mustAggregate(t, aggregator, &Query{Filter: Filter{TenantID: "tenant-a"}})
	if rows[0].CostMicroCents != 7 {
		t.Fatalf("aggregated cost = %d, want 7", rows[0].CostMicroCents)
	}
}

func TestAggregatorRateFallbackAndUnpricedReset(t *testing.T) {
	aggregator := newTestAggregator(t)
	wildcard := mustRate(t, "", "alpha", USDPerMillion{Input: 1.00})
	specific := mustRate(t, "openrouter", "alpha", USDPerMillion{Input: 2.00})
	mustRegisterRates(t, aggregator, wildcard, specific)

	exact := testRecord("exact", "tenant-a", "run-1", "alpha", fixedNow, Tokens{InputTokens: 1_000_000})
	exact.Provider = "openrouter"
	if result := mustRecord(t, aggregator, exact); result.Record.CostMicroCents != 200_000_000 {
		t.Errorf("exact rate cost = %d, want 200000000", result.Record.CostMicroCents)
	}

	fallback := testRecord("fallback", "tenant-a", "run-1", "alpha", fixedNow, Tokens{InputTokens: 1_000_000})
	fallback.Provider = "other"
	if result := mustRecord(t, aggregator, fallback); result.Record.CostMicroCents != 100_000_000 {
		t.Errorf("wildcard rate cost = %d, want 100000000", result.Record.CostMicroCents)
	}

	unpriced := testRecord("unpriced", "tenant-a", "run-1", "unknown", fixedNow, Tokens{InputTokens: 1_000_000})
	unpriced.CostMicroCents = 123
	if result := mustRecord(t, aggregator, unpriced); result.Record.CostMicroCents != 0 {
		t.Errorf("unpriced cost = %d, want 0", result.Record.CostMicroCents)
	}
}
