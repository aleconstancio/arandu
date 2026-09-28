package providers

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/urupedev/arandu/v2/engine/memory"
)

// PostgresProvider implements memory.MemoryProvider backed by PostgreSQL.
// When AvailableLanguage is set, Recall uses language-aware full-text search
// (tsvector + ts_rank). Default is "portuguese".
type PostgresProvider struct {
	DB             *sql.DB
	TableName      string
	SearchLanguage string
}

func (p *PostgresProvider) table() string {
	if p.TableName != "" {
		return p.TableName
	}
	return "memory_units"
}

// validateTable checks the configured table name against the allowlist.
func (p *PostgresProvider) validateTable() error {
	return ValidateTableName(p.table())
}

func (p *PostgresProvider) lang() string {
	if p.SearchLanguage != "" {
		return p.SearchLanguage
	}
	return "portuguese"
}

// validSearchLanguages is the whitelist of allowed PostgreSQL text search configurations.
var validSearchLanguages = map[string]bool{
	"portuguese": true, "english": true, "spanish": true, "french": true,
	"german": true, "italian": true, "dutch": true, "russian": true,
	"simple": true, "arabic": true, "armenian": true, "basque": true,
	"catalan": true, "danish": true, "finnish": true, "greek": true,
	"hindi": true, "hungarian": true, "indonesian": true, "irish": true,
	"lithuanian": true, "nepali": true, "norwegian": true, "romanian": true,
	"serbian": true, "swedish": true, "turkish": true, "yiddish": true,
}

func validateSearchLanguage(lang string) error {
	if !validSearchLanguages[lang] {
		return fmt.Errorf("invalid search language: %q", lang)
	}
	return nil
}

// EnsureSchema creates the memory_units table with a tsvector search_vector
// column, GIN index, and auto-update trigger.
func (p *PostgresProvider) EnsureSchema(ctx context.Context) error {
	if err := p.validateTable(); err != nil {
		return err
	}
	table := p.table()
	lang := p.lang()

	queries := []string{
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (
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
			search_vector tsvector,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			accessed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			access_count INTEGER NOT NULL DEFAULT 0,
			decayed_at TIMESTAMPTZ
		)`, table),

		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_%s_tier ON %s(tier)`, table, table),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_%s_salience ON %s(salience DESC)`, table, table),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_%s_created ON %s(created_at DESC)`, table, table),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_%s_search ON %s USING GIN(search_vector)`, table, table),

		fmt.Sprintf(`CREATE OR REPLACE FUNCTION %[1]s_update_search_vector() RETURNS trigger AS $$
		BEGIN
			NEW.search_vector :=
				to_tsvector('%[2]s', coalesce(NEW.content, '')) ||
				to_tsvector('%[2]s', coalesce(NEW.main_topic, '')) ||
				to_tsvector('%[2]s', coalesce(NEW.mood, '')) ||
				to_tsvector('%[2]s', coalesce(NEW.category, '')) ||
				to_tsvector('%[2]s', coalesce(array_to_string(NEW.participants, ' '), '')) ||
				coalesce(jsonb_to_tsvector('%[2]s', NEW.typed_facts, '["all"]'), ''::tsvector);
			RETURN NEW;
		END;
		$$ LANGUAGE plpgsql`, table, lang),

		fmt.Sprintf(`DROP TRIGGER IF EXISTS trg_%s_search_vector ON %s`, table, table),
		fmt.Sprintf(`CREATE TRIGGER trg_%s_search_vector
			BEFORE INSERT OR UPDATE ON %s
			FOR EACH ROW EXECUTE FUNCTION %s_update_search_vector()`, table, table, table),
	}

	for _, q := range queries {
		if _, err := p.DB.ExecContext(ctx, q); err != nil {
			return fmt.Errorf("schema step failed: %w", err)
		}
	}
	return nil
}

func (p *PostgresProvider) Store(ctx context.Context, unit memory.MemoryUnit) error {
	if err := p.validateTable(); err != nil {
		return err
	}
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
	if err := p.validateTable(); err != nil {
		return nil, err
	}
	var conditions []string
	var args []any
	argIdx := 1
	lang := p.lang()
	if err := validateSearchLanguage(lang); err != nil {
		return nil, err
	}
	table := p.table()

	hasFTS := query != ""
	if hasFTS {
		conditions = append(conditions, fmt.Sprintf("search_vector @@ websearch_to_tsquery('%s', $%d)", lang, argIdx))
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

	orderBy := "salience DESC"
	if hasFTS {
		orderBy = fmt.Sprintf("ts_rank(search_vector, websearch_to_tsquery('%s', $%d)) DESC, salience DESC", lang, argIdx)
		args = append(args, query)
		argIdx++
	}

	limit := 20
	if opts.Limit > 0 {
		limit = opts.Limit
	}

	sqlQuery := fmt.Sprintf("SELECT id, tier, kind, content, main_topic, participants, mood, typed_facts, open_loops, category, tags, source, salience, created_at, accessed_at, access_count FROM %s%s ORDER BY %s LIMIT %d", table, whereClause, orderBy, limit)

	rows, err := p.DB.QueryContext(ctx, sqlQuery, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	return scanMemoryUnits(rows)
}

func (p *PostgresProvider) GetByTier(ctx context.Context, tier memory.MemoryTier, opts memory.RecallOptions) ([]memory.MemoryUnit, error) {
	if err := p.validateTable(); err != nil {
		return nil, err
	}
	limit := 20
	if opts.Limit > 0 {
		limit = opts.Limit
	}
	query := fmt.Sprintf("SELECT id, tier, kind, content, main_topic, participants, mood, typed_facts, open_loops, category, tags, source, salience, created_at, accessed_at, access_count FROM %s WHERE tier = $1 ORDER BY salience DESC LIMIT %d", p.table(), limit)
	rows, err := p.DB.QueryContext(ctx, query, string(tier))
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	return scanMemoryUnits(rows)
}

func (p *PostgresProvider) Forget(ctx context.Context, threshold float64) (int, error) {
	if err := p.validateTable(); err != nil {
		return 0, err
	}
	query := fmt.Sprintf("DELETE FROM %s WHERE salience < $1 OR (decayed_at IS NOT NULL AND decayed_at < NOW())", p.table())
	result, err := p.DB.ExecContext(ctx, query, threshold)
	if err != nil {
		return 0, err
	}
	n, _ := result.RowsAffected()
	return int(n), nil
}

func (p *PostgresProvider) Count(ctx context.Context) (int64, error) {
	if err := p.validateTable(); err != nil {
		return 0, err
	}
	var count int64
	query := fmt.Sprintf("SELECT COUNT(*) FROM %s", p.table())
	err := p.DB.QueryRowContext(ctx, query).Scan(&count)
	return count, err
}

func (p *PostgresProvider) DeleteByID(ctx context.Context, id string) error {
	if err := p.validateTable(); err != nil {
		return err
	}
	query := fmt.Sprintf("DELETE FROM %s WHERE id = $1", p.table())
	_, err := p.DB.ExecContext(ctx, query, id)
	return err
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

// parsePGArray decodes a PostgreSQL array literal (`{a,"b c"}`) into a slice.
// It is intentionally tolerant: malformed input yields the raw segments.
func parsePGArray(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "{}" {
		return nil
	}
	raw = strings.TrimPrefix(raw, "{")
	raw = strings.TrimSuffix(raw, "}")
	var out []string
	var cur strings.Builder
	inQuotes := false
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		switch {
		case inQuotes && c == '\\' && i+1 < len(raw):
			i++
			cur.WriteByte(raw[i])
		case c == '"':
			inQuotes = !inQuotes
		case c == ',' && !inQuotes:
			out = append(out, cur.String())
			cur.Reset()
		default:
			cur.WriteByte(c)
		}
	}
	if cur.Len() > 0 || len(out) > 0 {
		out = append(out, cur.String())
	}
	return out
}

func scanMemoryUnits(rows *sql.Rows) ([]memory.MemoryUnit, error) {
	var units []memory.MemoryUnit
	for rows.Next() {
		var u memory.MemoryUnit
		var tier, kind string
		// TEXT[] columns come back from the driver as "{a,b}" strings;
		// parse them instead of scanning straight into []string.
		var participantsRaw, tagsRaw string
		var typedFactsJSON, openLoopsJSON []byte

		err := rows.Scan(&u.ID, &tier, &kind, &u.Content, &u.MainTopic,
			&participantsRaw, &u.Mood, &typedFactsJSON, &openLoopsJSON,
			&u.Category, &tagsRaw, &u.Source, &u.Salience,
			&u.CreatedAt, &u.AccessedAt, &u.AccessCount)
		if err != nil {
			return nil, err
		}

		u.Tier = memory.MemoryTier(tier)
		u.Kind = memory.MemoryCapsuleKind(kind)
		u.Participants = parsePGArray(participantsRaw)
		u.Tags = parsePGArray(tagsRaw)
		if len(typedFactsJSON) > 0 {
			if err := json.Unmarshal(typedFactsJSON, &u.TypedFacts); err != nil {
				return nil, fmt.Errorf("scan memory units: typed_facts: %w", err)
			}
		}
		if len(openLoopsJSON) > 0 {
			if err := json.Unmarshal(openLoopsJSON, &u.OpenLoops); err != nil {
				return nil, fmt.Errorf("scan memory units: open_loops: %w", err)
			}
		}
		units = append(units, u)
	}
	return units, rows.Err()
}

var _ memory.MemoryProvider = (*PostgresProvider)(nil)
