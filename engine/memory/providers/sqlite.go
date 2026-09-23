package providers

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/urupedev/arandu/v2/engine/memory"
)

// SQLiteProvider implements memory.MemoryProvider backed by SQLite.
// Designed for local development and single-organization deployments.
type SQLiteProvider struct {
	DB        *sql.DB
	TableName string
}

func (p *SQLiteProvider) table() string {
	if p.TableName != "" {
		return p.TableName
	}
	return "memory_units"
}

// validateTable checks the configured table name against the allowlist.
func (p *SQLiteProvider) validateTable() error {
	return ValidateTableName(p.table())
}

// EnsureSchema creates the memory_units table if it doesn't exist.
func (p *SQLiteProvider) EnsureSchema(ctx context.Context) error {
	if err := p.validateTable(); err != nil {
		return err
	}
	query := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %[1]s (
			id TEXT PRIMARY KEY,
			tier TEXT NOT NULL,
			kind TEXT NOT NULL,
			content TEXT NOT NULL DEFAULT '',
			main_topic TEXT NOT NULL DEFAULT '',
			participants TEXT NOT NULL DEFAULT '[]',
			mood TEXT NOT NULL DEFAULT '',
			typed_facts TEXT NOT NULL DEFAULT '{}',
			open_loops TEXT NOT NULL DEFAULT '[]',
			category TEXT NOT NULL DEFAULT '',
			tags TEXT NOT NULL DEFAULT '[]',
			source TEXT NOT NULL DEFAULT '',
			salience REAL NOT NULL DEFAULT 0.0,
			created_at TEXT NOT NULL,
			accessed_at TEXT NOT NULL,
			access_count INTEGER NOT NULL DEFAULT 0,
			decayed_at TEXT
		);
		CREATE INDEX IF NOT EXISTS idx_%[1]s_tier ON %[1]s(tier);
		CREATE INDEX IF NOT EXISTS idx_%[1]s_salience ON %[1]s(salience DESC);
		CREATE INDEX IF NOT EXISTS idx_%[1]s_created ON %[1]s(created_at DESC);
	`, p.table())
	_, err := p.DB.ExecContext(ctx, query)
	return err
}

func (p *SQLiteProvider) Store(ctx context.Context, unit memory.MemoryUnit) error {
	if err := p.validateTable(); err != nil {
		return err
	}
	query := fmt.Sprintf(`
		INSERT OR REPLACE INTO %s (id, tier, kind, content, main_topic, participants, mood, typed_facts, open_loops, category, tags, source, salience, created_at, accessed_at, access_count)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, p.table())
	_, err := p.DB.ExecContext(ctx, query,
		unit.ID, string(unit.Tier), string(unit.Kind), unit.Content, unit.MainTopic,
		toSQLiteArray(unit.Participants), unit.Mood,
		toSQLiteJSON(unit.TypedFacts), toSQLiteJSON(unit.OpenLoops),
		unit.Category, toSQLiteArray(unit.Tags), unit.Source,
		unit.Salience, unit.CreatedAt.Format(time.RFC3339), time.Now().Format(time.RFC3339), unit.AccessCount+1,
	)
	return err
}

func (p *SQLiteProvider) Recall(ctx context.Context, query string, opts memory.RecallOptions) ([]memory.MemoryUnit, error) {
	if err := p.validateTable(); err != nil {
		return nil, err
	}
	var conditions []string
	var args []any

	if query != "" {
		conditions = append(conditions, "(content LIKE ? OR main_topic LIKE ?)")
		args = append(args, "%"+query+"%", "%"+query+"%")
	}
	if opts.MinSalience > 0 {
		conditions = append(conditions, "salience >= ?")
		args = append(args, opts.MinSalience)
	}
	if len(opts.Tiers) > 0 {
		placeholders := make([]string, len(opts.Tiers))
		for i, t := range opts.Tiers {
			placeholders[i] = "?"
			args = append(args, string(t))
		}
		conditions = append(conditions, fmt.Sprintf("tier IN (%s)", strings.Join(placeholders, ",")))
	}
	if opts.Before != nil {
		conditions = append(conditions, "created_at < ?")
		args = append(args, opts.Before.Format(time.RFC3339))
	}
	if opts.After != nil {
		conditions = append(conditions, "created_at > ?")
		args = append(args, opts.After.Format(time.RFC3339))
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
	return scanSQLiteUnits(rows)
}

func (p *SQLiteProvider) GetByTier(ctx context.Context, tier memory.MemoryTier, opts memory.RecallOptions) ([]memory.MemoryUnit, error) {
	if err := p.validateTable(); err != nil {
		return nil, err
	}
	limit := 20
	if opts.Limit > 0 {
		limit = opts.Limit
	}
	query := fmt.Sprintf("SELECT id, tier, kind, content, main_topic, participants, mood, typed_facts, open_loops, category, tags, source, salience, created_at, accessed_at, access_count FROM %s WHERE tier = ? ORDER BY salience DESC LIMIT %d", p.table(), limit)
	rows, err := p.DB.QueryContext(ctx, query, string(tier))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanSQLiteUnits(rows)
}

func (p *SQLiteProvider) Forget(ctx context.Context, threshold float64) (int, error) {
	if err := p.validateTable(); err != nil {
		return 0, err
	}
	query := fmt.Sprintf("DELETE FROM %s WHERE salience < ? OR (decayed_at IS NOT NULL AND decayed_at < datetime('now'))", p.table())
	result, err := p.DB.ExecContext(ctx, query, threshold)
	if err != nil {
		return 0, err
	}
	n, _ := result.RowsAffected()
	return int(n), nil
}

func (p *SQLiteProvider) Count(ctx context.Context) (int64, error) {
	if err := p.validateTable(); err != nil {
		return 0, err
	}
	var count int64
	query := fmt.Sprintf("SELECT COUNT(*) FROM %s", p.table())
	err := p.DB.QueryRowContext(ctx, query).Scan(&count)
	return count, err
}

func (p *SQLiteProvider) DeleteByID(ctx context.Context, id string) error {
	if err := p.validateTable(); err != nil {
		return err
	}
	query := fmt.Sprintf("DELETE FROM %s WHERE id = ?", p.table())
	_, err := p.DB.ExecContext(ctx, query, id)
	return err
}

func toSQLiteArray(s []string) string {
	if len(s) == 0 {
		return "[]"
	}
	parts := make([]string, len(s))
	for i, v := range s {
		v = strings.ReplaceAll(v, `\`, `\\`)
		v = strings.ReplaceAll(v, `"`, `\"`)
		parts[i] = `"` + v + `"`
	}
	return "[" + strings.Join(parts, ",") + "]"
}

func toSQLiteJSON(v any) string {
	data, err := json.Marshal(v)
	if err != nil {
		return "{}"
	}
	return string(data)
}

func scanSQLiteUnits(rows *sql.Rows) ([]memory.MemoryUnit, error) {
	var units []memory.MemoryUnit
	for rows.Next() {
		var u memory.MemoryUnit
		var tier, kind, createdAt, accessedAt string
		var participantsStr, tagsStr, typedFactsStr, openLoopsStr string

		err := rows.Scan(&u.ID, &tier, &kind, &u.Content, &u.MainTopic,
			&participantsStr, &u.Mood, &typedFactsStr, &openLoopsStr,
			&u.Category, &tagsStr, &u.Source, &u.Salience,
			&createdAt, &accessedAt, &u.AccessCount)
		if err != nil {
			return nil, err
		}

		u.Tier = memory.MemoryTier(tier)
		u.Kind = memory.MemoryCapsuleKind(kind)
		if t, err := time.Parse(time.RFC3339, createdAt); err == nil {
			u.CreatedAt = t
		}
		if t, err := time.Parse(time.RFC3339, accessedAt); err == nil {
			u.AccessedAt = t
		}
		if err := json.Unmarshal([]byte(participantsStr), &u.Participants); err != nil {
			slog.Warn("scan memory units: participants", "error", err)
		}
		if err := json.Unmarshal([]byte(tagsStr), &u.Tags); err != nil {
			slog.Warn("scan memory units: tags", "error", err)
		}
		if err := json.Unmarshal([]byte(typedFactsStr), &u.TypedFacts); err != nil {
			slog.Warn("scan memory units: typed_facts", "error", err)
		}
		if err := json.Unmarshal([]byte(openLoopsStr), &u.OpenLoops); err != nil {
			slog.Warn("scan memory units: open_loops", "error", err)
		}
		units = append(units, u)
	}
	return units, rows.Err()
}

// Compile-time interface check.
var _ memory.MemoryProvider = (*SQLiteProvider)(nil)
