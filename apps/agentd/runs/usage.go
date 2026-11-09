package runs

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/urupedev/arandu/v2/behavior/usage"
	"github.com/urupedev/arandu/v2/infra/httperror"
)

const codeUsageDisabled = "USAGE_DISABLED"

// defaultUsageBucket is used when the caller groups by period without naming a
// bucket. Daily buckets match the usual billing view.
const defaultUsageBucket = usage.GranularityDay

// UsageQuerier is the consumer-side usage aggregation surface. A
// *usage.Aggregator satisfies it.
type UsageQuerier interface {
	Aggregate(ctx context.Context, query *usage.Query) ([]usage.Aggregate, error)
}

// UsagePeriod describes the requested calendar bucket and the optional filter
// window. Rows carry their own concrete period when period grouping is used.
type UsagePeriod struct {
	Bucket usage.Granularity `json:"bucket,omitempty"`
	From   time.Time         `json:"from,omitzero"`
	To     time.Time         `json:"to,omitzero"`
}

// UsageResponse is the grouped usage report for one tenant. Cost is always an
// integer number of micro-cents and token buckets are reported independently.
type UsageResponse struct {
	TenantID string            `json:"tenant_id"`
	Period   UsagePeriod       `json:"period"`
	GroupBy  []usage.Dimension `json:"group_by,omitempty"`
	Rows     []usage.Aggregate `json:"rows"`
}

// Usage handles GET /v1/usage. The tenant always comes from the JWT; query
// parameters only narrow the data inside that tenant.
//
// Parameters:
//
//	run_id    optional run filter
//	model     optional model filter
//	from      optional inclusive lower bound (RFC 3339 or YYYY-MM-DD, UTC)
//	to        optional exclusive upper bound (RFC 3339 or YYYY-MM-DD, UTC)
//	group_by  comma-separated run, model and/or period dimensions
//	period    hour, day, week or month; implies period grouping and defaults
//	          the bucket to day when group_by already contains period
func (h *Handler) Usage(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := h.requireTenant(w, r)
	if !ok {
		return
	}
	if h.usage == nil {
		httperror.SendErrorContext(r.Context(), w, codeUsageDisabled,
			"usage aggregation is not configured", http.StatusServiceUnavailable)
		return
	}

	query, err := parseUsageQuery(r, tenantID)
	if err != nil {
		h.sendUsageError(w, r, err)
		return
	}
	rows, err := h.usage.Aggregate(r.Context(), query)
	if err != nil {
		h.sendUsageError(w, r, err)
		return
	}
	if rows == nil {
		rows = []usage.Aggregate{}
	}

	response := UsageResponse{
		TenantID: tenantID,
		Period: UsagePeriod{
			Bucket: query.Bucket,
			From:   query.From,
			To:     query.To,
		},
		GroupBy: query.GroupBy,
		Rows:    rows,
	}
	writeJSON(w, http.StatusOK, response)
}

func parseUsageQuery(r *http.Request, tenantID string) (*usage.Query, error) {
	values := r.URL.Query()
	query := &usage.Query{
		Filter: usage.Filter{
			TenantID: tenantID,
			RunID:    strings.TrimSpace(values.Get("run_id")),
			Model:    strings.TrimSpace(values.Get("model")),
		},
	}

	from, err := parseUsageTime("from", values.Get("from"))
	if err != nil {
		return nil, err
	}
	to, err := parseUsageTime("to", values.Get("to"))
	if err != nil {
		return nil, err
	}
	query.From = from
	query.To = to
	query.GroupBy = parseUsageDimensions(values["group_by"])
	if bucket := strings.TrimSpace(values.Get("period")); bucket != "" {
		query.Bucket = usage.Granularity(bucket)
	}

	periodGrouped := slices.Contains(query.GroupBy, usage.DimensionPeriod)
	if query.Bucket != "" && !periodGrouped {
		query.GroupBy = append(query.GroupBy, usage.DimensionPeriod)
		periodGrouped = true
	}
	if periodGrouped && query.Bucket == "" {
		query.Bucket = defaultUsageBucket
	}
	if err := query.Validate(); err != nil {
		return nil, err
	}
	return query, nil
}

func parseUsageDimensions(raw []string) []usage.Dimension {
	dimensions := make([]usage.Dimension, 0, len(raw))
	for _, value := range raw {
		for _, part := range strings.Split(value, ",") {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			dimensions = append(dimensions, usage.Dimension(part))
		}
	}
	return dimensions
}

func parseUsageTime(name, raw string) (time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, nil
	}
	if parsed, err := time.Parse(time.RFC3339, raw); err == nil {
		return parsed.UTC(), nil
	}
	if parsed, err := time.Parse("2006-01-02", raw); err == nil {
		return parsed.UTC(), nil
	}
	return time.Time{}, fmt.Errorf("%w: %s must be RFC 3339 or YYYY-MM-DD", usage.ErrInvalidQuery, name)
}

func (h *Handler) sendUsageError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, usage.ErrInvalidQuery),
		errors.Is(err, usage.ErrInvalidFilter),
		errors.Is(err, usage.ErrInvalidPeriod):
		httperror.SendErrorContext(r.Context(), w, codeValidation, err.Error(), http.StatusBadRequest)
	case errors.Is(err, usage.ErrNoStore):
		httperror.SendErrorContext(r.Context(), w, codeUsageDisabled,
			"usage aggregation is not configured", http.StatusServiceUnavailable)
	default:
		httperror.SendInternalError(w, r, codeInternal, err, http.StatusInternalServerError)
	}
}
