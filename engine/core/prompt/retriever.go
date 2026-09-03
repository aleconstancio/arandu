package prompt

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"strings"

	"github.com/aleconstancio/arandu/v2/engine/core/errors"
)

// StaticRetriever returns a fixed set of context items. Useful for injecting
// static knowledge (e.g., legal taxonomy, system rules) into the context.
type StaticRetriever struct {
	Items []ContextItem
}

// Retrieve returns the fixed set of context items. It ignores params and budgetHint
// since the items are pre-defined. Satisfies the Retriever interface.
func (r *StaticRetriever) Retrieve(_ context.Context, _ map[string]string, _ int) ([]ContextItem, error) {
	return r.Items, nil
}

// DefaultTokensPerRow is the heuristic token count per database row used for budget-based LIMIT.
const DefaultTokensPerRow = 50

// DefaultMaxRows is the maximum rows any single retrieval query can return.
const DefaultMaxRows = 500

// PostgresRetriever executes a parameterized SQL query against a Postgres
// connection to retrieve context items.
//
// IMPORTANT: Queries use $1, $2, ... placeholders. The ParamOrder field
// defines which params map keys map to which positional argument.
// This prevents SQL injection by construction — no string interpolation.
type PostgresRetriever struct {
	DB           *sql.DB
	Query        string   // SQL with $1, $2, ... placeholders
	ParamOrder   []string // Keys from params map, in positional order
	ContentField string   // Column name to use as ContextItem.Content
	IDField      string   // Column name to use as ContextItem.ID (default: "id")
	Logger       *slog.Logger
}

// Retrieve executes the parameterized SQL query against the Postgres connection,
// maps result columns to ContextItem fields, and returns them within the budget hint.
// Satisfies the Retriever interface.
func (r *PostgresRetriever) Retrieve(ctx context.Context, params map[string]string, budgetHint int) ([]ContextItem, error) {
	logger := r.Logger
	if logger == nil {
		logger = slog.Default()
	}

	if r.DB == nil {
		return nil, errors.E("PostgresRetriever.Retrieve", "nil DB connection", nil)
	}

	// Build positional args from params map using ParamOrder.
	args := make([]any, len(r.ParamOrder))
	for i, key := range r.ParamOrder {
		val, ok := params[key]
		if !ok {
			return nil, errors.E("PostgresRetriever.Retrieve", fmt.Sprintf("missing param %q", key), nil)
		}
		args[i] = val
	}

	// Add LIMIT if the query doesn't already have one.
	query := r.Query
	if !strings.Contains(strings.ToUpper(query), "LIMIT") && budgetHint > 0 {
		maxRows := (budgetHint / DefaultTokensPerRow) + 1
		if maxRows > DefaultMaxRows {
			maxRows = DefaultMaxRows
		}
		query = fmt.Sprintf("%s LIMIT %d", query, maxRows)
	}

	logger.Debug("executing database query for PostgresRetriever",
		"query", query,
		"args", args,
	)

	var rows *sql.Rows
	var err error

	organizationID, hasOrganization := params["organization_id"]
	if hasOrganization && organizationID != "" {
		tx, txErr := r.DB.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
		if txErr != nil {
			return nil, errors.E("PostgresRetriever.Retrieve", "failed to start transaction", txErr)
		}
		defer tx.Rollback()

		_, setErr := tx.ExecContext(ctx, "SELECT set_config('app.current_organization', $1, true)", organizationID)
		if setErr != nil {
			return nil, errors.E("PostgresRetriever.Retrieve", "failed to set organization config", setErr)
		}

		rows, err = tx.QueryContext(ctx, query, args...)
	} else {
		rows, err = r.DB.QueryContext(ctx, query, args...)
	}

	if err != nil {
		logger.Error("PostgresRetriever database query failed",
			"error", err,
			"query", query,
		)
		return nil, errors.E("PostgresRetriever.Retrieve", "query failed", err)
	}
	defer rows.Close()

	cols, err := rows.Columns()
	if err != nil {
		return nil, errors.E("PostgresRetriever.Retrieve", "columns failed", err)
	}

	idField := r.IDField
	if idField == "" {
		idField = "id"
	}

	var items []ContextItem
	for rows.Next() {
		// Scan all columns into a map.
		values := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range values {
			ptrs[i] = &values[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, errors.E("PostgresRetriever.Retrieve", "scan failed", err)
		}

		colMap := make(map[string]string, len(cols))
		for i, col := range cols {
			if values[i] == nil {
				colMap[col] = ""
				continue
			}
			switch v := values[i].(type) {
			case []byte:
				colMap[col] = string(v)
			default:
				colMap[col] = fmt.Sprintf("%v", values[i])
			}
		}

		item := ContextItem{
			ID:        colMap[idField],
			Content:   colMap[r.ContentField],
			Relevance: 1.0,
		}
		items = append(items, item)
	}

	logger.Info("successfully retrieved and scanned database items",
		"retrieved_count", len(items),
	)

	return items, rows.Err()
}
