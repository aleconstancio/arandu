package providers

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aleconstancio/thoth/go-libs/memory"
)

// PostgresProvider implements memory.MemoryProvider backed by PostgreSQL.
type PostgresProvider struct {
	DB *sql.DB
	// TableName is the name of the memory_units table. Defaults to "memory_units".
	TableName string
}

func (p *PostgresProvider) table() string {
	if p.TableName != "" {
		return p.TableName
	}
	return "memory_units"
}

// EnsureSchema creates the memory_units table if it doesn't exist.
func (p *PostgresProvider) EnsureSchema(ctx context.Context) error {
	query := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %[1]s (
			id TEXT PRIMARY KEY,
			tier TEXT NOT NULL,
			kind TEXT NOT NULL,
			content TEXT NOT NULL DEFAULT '',
			main_topic TEXT NOT NULL DEFAULT '',
			participants TEXT[] NOT NULL DEFAULT '{}',
			mood TEXT NOT NULL DEFAULT '',
			typed_facts JSONB NOT NULL DEFAULT '{}',
			open_loops JSONB NOT NULL DEFAULT '[]',
			category TEXT NOT NULL DEFAULT '',
			tags TEXT[] NOT NULL DEFAULT '{}',
			source TEXT NOT NULL DEFAULT '',
			salience DOUBLE PRECISION NOT NULL DEFAULT 0.0,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			accessed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			access_count INTEGER NOT NULL DEFAULT 0,
			decayed_at TIMESTAMPTZ
		);
		CREATE INDEX IF NOT EXISTS idx_%[1]s_tier ON %[1]s(tier);
		CREATE INDEX IF NOT EXISTS idx_%[1]s_salience ON %[1]s(salience DESC);
		CREATE INDEX IF NOT EXISTS idx_%[1]s_created_at ON %[1]s(created_at DESC);
		CREATE INDEX IF NOT EXISTS idx_%[1]s_search ON %[1]s USING GIN(to_tsvector('portuguese', content || ' ' || main_topic));
	`, p.table())
	_, err := p.DB.ExecContext(ctx, query)
	return err
}

func (p *PostgresProvider) Store(ctx context.Context, unit memory.MemoryUnit) error {
	query := fmt.Sprintf(`
		INSERT INTO %s (id, tier, kind, content, main_topic, participants, mood, typed_facts, open_loops, category, tags, source, salience, created_at, accessed_at, access_count)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8::jsonb, $9::jsonb, $10, $11, $12, $13, $14, $15, $16)
		ON CONFLICT (id) DO UPDATE SET
			content = EXCLUDED.content,
			main_topic = EXCLUDED.main_topic,
			salience = EXCLUDED.salience,
			accessed_at = EXCLUDED.accessed_at,
			access_count = %s.access_count + 1
	`, p.table(), p.table())
	_, err := p.DB.ExecContext(ctx, query,
		unit.ID, string(unit.Tier), string(unit.Kind), unit.Content, unit.MainTopic,
		toPgArray(unit.Participants), unit.Mood,
		toJSONB(unit.TypedFacts), toJSONB(unit.OpenLoops),
		unit.Category, toPgArray(unit.Tags), unit.Source,
		unit.Salience, unit.CreatedAt, unit.AccessedAt, unit.AccessCount,
	)
	return err
}

func (p *PostgresProvider) Recall(ctx context.Context, query string, opts memory.RecallOptions) ([]memory.MemoryUnit, error) {
	var conditions []string
	var args []any
	argIdx := 1

	if query != "" {
		conditions = append(conditions, fmt.Sprintf("to_tsvector('portuguese', content || ' ' || main_topic) @@ plainto_tsquery('portuguese', $%d)", argIdx))
		args = append(args, query)
		argIdx++
	}

	if opts.MinSalience > 0 {
		conditions = append(conditions, fmt.Sprintf("salience >= $%d", argIdx))
		args = append(args, opts.MinSalience)
		argIdx++
	}
	if len(opts.Tiers) > 0 {
		tierStrs := make([]string, len(opts.Tiers))
		for i, t := range opts.Tiers {
			tierStrs[i] = fmt.Sprintf("$%d", argIdx)
			args = append(args, string(t))
			argIdx++
		}
		conditions = append(conditions, fmt.Sprintf("tier IN (%s)", strings.Join(tierStrs, ",")))
	}
	if opts.Before != nil {
		conditions = append(conditions, fmt.Sprintf("created_at < $%d", argIdx))
		args = append(args, *opts.Before)
		argIdx++
	}
	if opts.After != nil {
		conditions = append(conditions, fmt.Sprintf("created_at > $%d", argIdx))
		args = append(args, *opts.After)
		argIdx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = " WHERE " + strings.Join(conditions, " AND ")
	}

	limit := 20
	if opts.Limit > 0 {
		limit = opts.Limit
	}

	sqlQuery := fmt.Sprintf("SELECT id, tier, kind, content, main_topic, participants, mood, typed_facts, open_loops, category, tags, source, salience, created_at, accessed_at, access_count FROM %s%s ORDER BY salience DESC LIMIT %d", p.table(), whereClause, limit)

	rows, err := p.DB.QueryContext(ctx, sqlQuery, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanMemoryUnits(rows)
}

func (p *PostgresProvider) GetByTier(ctx context.Context, tier memory.MemoryTier, opts memory.RecallOptions) ([]memory.MemoryUnit, error) {
	limit := 20
	if opts.Limit > 0 {
		limit = opts.Limit
	}
	query := fmt.Sprintf("SELECT id, tier, kind, content, main_topic, participants, mood, typed_facts, open_loops, category, tags, source, salience, created_at, accessed_at, access_count FROM %s WHERE tier = $1 ORDER BY salience DESC LIMIT %d", p.table(), limit)
	rows, err := p.DB.QueryContext(ctx, query, string(tier))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanMemoryUnits(rows)
}

func (p *PostgresProvider) Forget(ctx context.Context, threshold float64) (int, error) {
	query := fmt.Sprintf("DELETE FROM %s WHERE salience < $1 OR (decayed_at IS NOT NULL AND decayed_at < NOW())", p.table())
	result, err := p.DB.ExecContext(ctx, query, threshold)
	if err != nil {
		return 0, err
	}
	n, _ := result.RowsAffected()
	return int(n), nil
}

func (p *PostgresProvider) Count(ctx context.Context) (int64, error) {
	var count int64
	query := fmt.Sprintf("SELECT COUNT(*) FROM %s", p.table())
	err := p.DB.QueryRowContext(ctx, query).Scan(&count)
	return count, err
}

func toPgArray(s []string) string {
	if len(s) == 0 {
		return "{}"
	}
	escaped := make([]string, len(s))
	for i, v := range s {
		v = strings.ReplaceAll(v, `\`, `\\`)
		v = strings.ReplaceAll(v, `"`, `\"`)
		escaped[i] = `"` + v + `"`
	}
	return "{" + strings.Join(escaped, ",") + "}"
}

func toJSONB(v any) []byte {
	data, err := json.Marshal(v)
	if err != nil {
		return []byte("{}")
	}
	return data
}

func scanMemoryUnits(rows *sql.Rows) ([]memory.MemoryUnit, error) {
	var units []memory.MemoryUnit
	for rows.Next() {
		var u memory.MemoryUnit
		var tier, kind string
		var participants, tags []string
		var typedFactsJSON, openLoopsJSON []byte

		err := rows.Scan(&u.ID, &tier, &kind, &u.Content, &u.MainTopic,
			&participants, &u.Mood, &typedFactsJSON, &openLoopsJSON,
			&u.Category, &tags, &u.Source, &u.Salience,
			&u.CreatedAt, &u.AccessedAt, &u.AccessCount)
		if err != nil {
			return nil, err
		}

		u.Tier = memory.MemoryTier(tier)
		u.Kind = memory.MemoryCapsuleKind(kind)
		u.Participants = participants
		u.Tags = tags
		if len(typedFactsJSON) > 0 {
			json.Unmarshal(typedFactsJSON, &u.TypedFacts)
		}
		if len(openLoopsJSON) > 0 {
			json.Unmarshal(openLoopsJSON, &u.OpenLoops)
		}
		units = append(units, u)
	}
	return units, rows.Err()
}

// Compile-time interface check.
var _ memory.MemoryProvider = (*PostgresProvider)(nil)
