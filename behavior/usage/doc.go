// Package usage aggregates token usage and cost for agent runs.
//
// A UsageRecord reports one provider call: input, output, reasoning, cache-read
// and cache-write tokens, plus an optional cost. The Aggregator validates and
// prices records, stores them through an injected Store and answers grouped
// queries by run, tenant, model and calendar period. Records are idempotent by
// (tenant, run, attempt, event), so a retried event never double counts.
//
// Cost is integer micro-cents (1,000,000 micro-cents per cent) everywhere in
// the package. Provider prices in USD per million tokens enter through
// NewModelRate or MicroCentsFromUSD and are converted once at that boundary;
// aggregation performs no floating-point arithmetic. ModelRate prices are
// micro-cents per million tokens.
//
// Periods are half-open UTC windows. The package never calls a provider,
// performs no network I/O and never tokenizes content. Hosts inject a Store;
// MemoryStore is an in-process implementation. A quota hook runs after each
// newly stored record so a product can enforce budgets without coupling them to
// this package; the hook reports exhaustion after commit, and the host stops
// issuing further provider calls.
package usage
