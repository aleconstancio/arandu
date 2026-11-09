package usage

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"
)

// Dimension is one grouping axis for an aggregation query. Tenant is always a
// scope, never a dimension.
type Dimension string

const (
	// DimensionRun groups records by run.
	DimensionRun Dimension = "run"
	// DimensionModel groups records by model.
	DimensionModel Dimension = "model"
	// DimensionPeriod groups records by calendar bucket.
	DimensionPeriod Dimension = "period"
)

// Valid reports whether d is a defined dimension.
func (d Dimension) Valid() bool {
	switch d {
	case DimensionRun, DimensionModel, DimensionPeriod:
		return true
	default:
		return false
	}
}

// Query selects and groups usage records for one tenant. From is inclusive and
// To is exclusive. GroupBy may be empty for a single tenant total; otherwise
// every listed dimension becomes part of the grouping key.
type Query struct {
	Filter
	GroupBy []Dimension `json:"group_by,omitempty"`
	Bucket  Granularity `json:"bucket,omitempty"`
}

// Validate reports whether the query is usable. A period grouping requires a
// valid Bucket; a Bucket without a period grouping is rejected so a typo does
// not silently produce tenant totals.
func (q *Query) Validate() error {
	if q == nil {
		return fmt.Errorf("%w: query is required", ErrInvalidQuery)
	}
	if err := q.Filter.Validate(); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidQuery, err)
	}

	seen := make(map[Dimension]struct{}, len(q.GroupBy))
	for _, dimension := range q.GroupBy {
		if !dimension.Valid() {
			return fmt.Errorf("%w: unknown dimension %q", ErrInvalidQuery, dimension)
		}
		if _, ok := seen[dimension]; ok {
			return fmt.Errorf("%w: duplicate dimension %q", ErrInvalidQuery, dimension)
		}
		seen[dimension] = struct{}{}
	}

	periodGrouped := slices.Contains(q.GroupBy, DimensionPeriod)
	if q.Bucket != "" && !q.Bucket.Valid() {
		return fmt.Errorf("%w: unknown bucket %q", ErrInvalidQuery, q.Bucket)
	}
	if periodGrouped && q.Bucket == "" {
		return fmt.Errorf("%w: period grouping requires a bucket", ErrInvalidQuery)
	}
	if !periodGrouped && q.Bucket != "" {
		return fmt.Errorf("%w: bucket requires period grouping", ErrInvalidQuery)
	}
	return nil
}

// Aggregate is one grouped total. RunID, Model and Period are populated only
// when their dimension is in the query's GroupBy.
type Aggregate struct {
	TenantID       string `json:"tenant_id"`
	RunID          string `json:"run_id,omitempty"`
	Model          string `json:"model,omitempty"`
	Period         Period `json:"period,omitzero"`
	Records        int64  `json:"records"`
	Tokens         Tokens `json:"tokens"`
	CostMicroCents int64  `json:"cost_micro_cents"`
}

// RecordResult reports one stored usage record and whether this call inserted
// it. Created is false for an idempotent duplicate.
type RecordResult struct {
	Record  UsageRecord `json:"record"`
	Created bool        `json:"created"`
}

// QuotaRequest is passed to a quota hook after a new record is stored. Run and
// Tenant are cumulative aggregates that include Record.
type QuotaRequest struct {
	Record UsageRecord `json:"record"`
	Run    Aggregate   `json:"run"`
	Tenant Aggregate   `json:"tenant"`
}

// Hooks observes committed usage records. Callbacks are synchronous and must
// not retain the request after returning; a slow hook delays Record.
type Hooks struct {
	// Quota runs after a new record is stored with the cumulative run and tenant
	// aggregates. A returned error is passed back from Record, but the record
	// remains committed; retrying the same event ID is idempotent and does not
	// invoke the hook again. Use Aggregate.CheckBudget to implement a ceiling.
	Quota func(ctx context.Context, request *QuotaRequest) error
}

// Option configures an Aggregator.
type Option func(*Aggregator)

// WithClock injects the Aggregator's clock for records that arrive without a
// timestamp. A nil clock is ignored.
func WithClock(now func() time.Time) Option {
	return func(a *Aggregator) {
		if now != nil {
			a.now = now
		}
	}
}

// WithHooks installs record hooks.
func WithHooks(hooks Hooks) Option {
	return func(a *Aggregator) {
		a.hooks = hooks
	}
}

// Aggregator validates, prices and stores usage records and answers grouped
// aggregation queries. It performs no provider or network calls.
type Aggregator struct {
	store Store
	now   func() time.Time
	hooks Hooks

	mu    sync.RWMutex
	rates map[rateKey]ModelRate
}

type rateKey struct {
	provider string
	model    string
}

// NewAggregator returns an aggregator backed by store. A nil store is an error.
func NewAggregator(store Store, opts ...Option) (*Aggregator, error) {
	if store == nil {
		return nil, ErrNoStore
	}
	aggregator := &Aggregator{
		store: store,
		now:   time.Now,
		rates: make(map[rateKey]ModelRate),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(aggregator)
		}
	}
	if aggregator.now == nil {
		aggregator.now = time.Now
	}
	return aggregator, nil
}

// RegisterRate stores or replaces the rate for its provider and model. An empty
// provider registers a wildcard rate for the model.
func (a *Aggregator) RegisterRate(rate *ModelRate) error {
	if err := rate.Validate(); err != nil {
		return err
	}
	key := rateKey{provider: rate.Provider, model: rate.Model}
	a.mu.Lock()
	a.rates[key] = *rate
	a.mu.Unlock()
	return nil
}

// Rate returns the provider-specific rate when present, falling back to the
// model's wildcard rate.
func (a *Aggregator) Rate(provider, model string) (ModelRate, bool) {
	a.mu.RLock()
	defer a.mu.RUnlock()

	rate, ok := a.rates[rateKey{provider: provider, model: model}]
	if ok || provider == "" {
		return rate, ok
	}
	rate, ok = a.rates[rateKey{model: model}]
	return rate, ok
}

// Record validates and prices rec, stores it idempotently and runs the quota
// hook for a newly inserted record. A provider-reported cost is kept as is; a
// record without one is priced from the registered rate, if any.
func (a *Aggregator) Record(ctx context.Context, rec *UsageRecord) (RecordResult, error) {
	if err := ctx.Err(); err != nil {
		return RecordResult{}, err
	}
	if rec == nil {
		return RecordResult{}, fmt.Errorf("%w: record is required", ErrInvalidRecord)
	}

	normalized := *rec
	if normalized.At.IsZero() {
		normalized.At = a.now().UTC()
	} else {
		normalized.At = normalized.At.UTC()
	}
	if err := normalized.Validate(); err != nil {
		return RecordResult{}, err
	}
	if !normalized.CostReported {
		normalized.CostMicroCents = 0
		if rate, ok := a.Rate(normalized.Provider, normalized.Model); ok {
			cost, err := rate.Cost(normalized.Tokens)
			if err != nil {
				return RecordResult{}, fmt.Errorf("usage: price model %q: %w", normalized.Model, err)
			}
			normalized.CostMicroCents = cost
		}
	}

	stored, created, err := a.store.Append(ctx, &normalized)
	if err != nil {
		return RecordResult{}, err
	}
	result := RecordResult{Record: stored, Created: created}
	if !created || a.hooks.Quota == nil {
		return result, nil
	}

	run, err := a.total(ctx, &Filter{TenantID: stored.TenantID, RunID: stored.RunID})
	if err != nil {
		return result, fmt.Errorf("usage: quota run aggregate: %w", err)
	}
	tenant, err := a.total(ctx, &Filter{TenantID: stored.TenantID})
	if err != nil {
		return result, fmt.Errorf("usage: quota tenant aggregate: %w", err)
	}
	if err := a.hooks.Quota(ctx, &QuotaRequest{Record: stored, Run: run, Tenant: tenant}); err != nil {
		return result, fmt.Errorf("usage: quota hook: %w", err)
	}
	return result, nil
}

// Aggregate returns grouped totals. An ungrouped query always returns exactly
// one row, even when no record matches; a grouped query returns no rows for
// empty data. Rows are sorted by period start, then run ID, then model.
func (a *Aggregator) Aggregate(ctx context.Context, query *Query) ([]Aggregate, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := query.Validate(); err != nil {
		return nil, err
	}
	records, err := a.store.Records(ctx, &query.Filter)
	if err != nil {
		return nil, err
	}
	return aggregateRecords(query, records)
}

func (a *Aggregator) total(ctx context.Context, filter *Filter) (Aggregate, error) {
	rows, err := a.Aggregate(ctx, &Query{Filter: *filter})
	if err != nil {
		return Aggregate{}, err
	}
	return rows[0], nil
}

type aggregateKey struct {
	runID       string
	model       string
	periodStart time.Time
}

type groupPlan struct {
	byRun    bool
	byModel  bool
	byPeriod bool
	bucket   Granularity
}

func planFor(query *Query) groupPlan {
	plan := groupPlan{bucket: query.Bucket}
	for _, dimension := range query.GroupBy {
		switch dimension {
		case DimensionRun:
			plan.byRun = true
		case DimensionModel:
			plan.byModel = true
		case DimensionPeriod:
			plan.byPeriod = true
		}
	}
	return plan
}

func aggregateRecords(query *Query, records []UsageRecord) ([]Aggregate, error) {
	if len(query.GroupBy) == 0 {
		total := Aggregate{TenantID: query.TenantID}
		for i := range records {
			if err := total.add(&records[i]); err != nil {
				return nil, err
			}
		}
		return []Aggregate{total}, nil
	}

	plan := planFor(query)
	indexes := make(map[aggregateKey]int)
	rows := make([]Aggregate, 0)
	for i := range records {
		key, period, err := plan.key(&records[i])
		if err != nil {
			return nil, err
		}
		index, ok := indexes[key]
		if !ok {
			rows = append(rows, Aggregate{
				TenantID: query.TenantID,
				RunID:    key.runID,
				Model:    key.model,
				Period:   period,
			})
			index = len(rows) - 1
			indexes[key] = index
		}
		if err := rows[index].add(&records[i]); err != nil {
			return nil, err
		}
	}

	slices.SortFunc(rows, func(a, b Aggregate) int {
		if order := a.Period.Start.Compare(b.Period.Start); order != 0 {
			return order
		}
		if order := strings.Compare(a.RunID, b.RunID); order != 0 {
			return order
		}
		return strings.Compare(a.Model, b.Model)
	})
	return rows, nil
}

func (p groupPlan) key(record *UsageRecord) (aggregateKey, Period, error) {
	key := aggregateKey{}
	if p.byRun {
		key.runID = record.RunID
	}
	if p.byModel {
		key.model = record.Model
	}

	var period Period
	if p.byPeriod {
		bucket, err := PeriodOf(p.bucket, record.At)
		if err != nil {
			return aggregateKey{}, Period{}, err
		}
		period = bucket
		key.periodStart = bucket.Start
	}
	return key, period, nil
}

func (a *Aggregate) add(record *UsageRecord) error {
	records, err := addInt64(a.Records, 1)
	if err != nil {
		return fmt.Errorf("%w: record count", ErrOverflow)
	}
	tokens, err := a.Tokens.Add(record.Tokens)
	if err != nil {
		return err
	}
	cost, err := addInt64(a.CostMicroCents, record.CostMicroCents)
	if err != nil {
		return fmt.Errorf("%w: cost total", ErrOverflow)
	}

	a.Records = records
	a.Tokens = tokens
	a.CostMicroCents = cost
	return nil
}
