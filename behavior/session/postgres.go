package session

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/urupedev/arandu/v2/engine/memory/providers"
	"github.com/urupedev/arandu/v2/infra/db"
)

// PostgresStore implements session.Store backed by PostgreSQL.
type PostgresStore struct {
	DB        *sql.DB
	TableName string
}

func (s *PostgresStore) table() string {
	name := s.TableName
	if name == "" {
		name = "agent_sessions"
	}
	return name
}

func (s *PostgresStore) turnsTable() string {
	return s.table() + "_turns"
}

// EnsureSchema creates the sessions and turns tables.
func (s *PostgresStore) EnsureSchema(ctx context.Context) error {
	if err := providers.ValidateTableName(s.table()); err != nil {
		return err
	}

	sessionsTable := s.table()
	turnsTable := s.turnsTable()

	queries := []string{
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (
			id TEXT PRIMARY KEY,
			organization_id TEXT NOT NULL,
			user_id TEXT,
			title TEXT,
			pinned BOOLEAN NOT NULL DEFAULT FALSE,
			archived BOOLEAN NOT NULL DEFAULT FALSE,
			metadata JSONB,
			status TEXT NOT NULL DEFAULT 'active',
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`, sessionsTable),
		fmt.Sprintf(`ALTER TABLE %s ADD COLUMN IF NOT EXISTS user_id TEXT`, sessionsTable),
		fmt.Sprintf(`ALTER TABLE %s ADD COLUMN IF NOT EXISTS title TEXT`, sessionsTable),
		fmt.Sprintf(`ALTER TABLE %s ADD COLUMN IF NOT EXISTS pinned BOOLEAN NOT NULL DEFAULT FALSE`, sessionsTable),
		fmt.Sprintf(`ALTER TABLE %s ADD COLUMN IF NOT EXISTS archived BOOLEAN NOT NULL DEFAULT FALSE`, sessionsTable),
		fmt.Sprintf(`ALTER TABLE %s ADD COLUMN IF NOT EXISTS metadata JSONB`, sessionsTable),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_%s_organization ON %s(organization_id)`, sessionsTable, sessionsTable),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (
			id TEXT PRIMARY KEY,
			session_id TEXT NOT NULL REFERENCES %s(id) ON DELETE CASCADE,
			role TEXT NOT NULL,
			content TEXT NOT NULL,
			tool_calls JSONB,
			tool_results JSONB,
			timestamp TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`, turnsTable, sessionsTable),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_%s_session ON %s(session_id)`, turnsTable, turnsTable),
	}

	for _, q := range queries {
		if _, err := s.DB.ExecContext(ctx, q); err != nil {
			return fmt.Errorf("schema step failed: %w", err)
		}
	}
	return nil
}

func (s *PostgresStore) Create(ctx context.Context, organizationID string) (*Session, error) {
	id := "sess_" + uuid.New().String()
	now := time.Now()

	query := fmt.Sprintf(`INSERT INTO %s (id, organization_id, status, created_at, updated_at) VALUES ($1, $2, $3, $4, $5)`, s.table())
	_, err := s.DB.ExecContext(ctx, query, id, organizationID, StatusActive, now, now)
	if err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}

	return &Session{
		ID:             id,
		OrganizationID: organizationID,
		CreatedAt:      now,
		UpdatedAt:      now,
		Turns:          make([]Turn, 0),
		Status:         StatusActive,
	}, nil
}

func (s *PostgresStore) Get(ctx context.Context, organizationID, sessionID string) (*Session, error) {
	query := fmt.Sprintf(`SELECT id, organization_id, COALESCE(user_id, ''), COALESCE(title, ''), COALESCE(pinned, FALSE), COALESCE(archived, FALSE), metadata, status, created_at, updated_at FROM %s WHERE id = $1 AND organization_id = $2`, s.table())

	var sesh Session
	var metadataJSON []byte
	err := s.DB.QueryRowContext(ctx, query, sessionID, organizationID).Scan(
		&sesh.ID, &sesh.OrganizationID, &sesh.UserID, &sesh.Title, &sesh.Pinned, &sesh.Archived, &metadataJSON, &sesh.Status, &sesh.CreatedAt, &sesh.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, ErrSessionNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get session: %w", err)
	}

	if len(metadataJSON) > 0 {
		if err := json.Unmarshal(metadataJSON, &sesh.Metadata); err != nil {
			return nil, fmt.Errorf("unmarshal metadata: %w", err)
		}
	}

	// Load turns
	turnsQuery := fmt.Sprintf(`SELECT id, role, content, tool_calls, tool_results, timestamp FROM %s WHERE session_id = $1 ORDER BY timestamp`, s.turnsTable())
	rows, err := s.DB.QueryContext(ctx, turnsQuery, sessionID)
	if err != nil {
		return nil, fmt.Errorf("get turns: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var t Turn
		var toolCallsJSON, toolResultsJSON []byte

		err := rows.Scan(&t.ID, &t.Role, &t.Content, &toolCallsJSON, &toolResultsJSON, &t.Timestamp)
		if err != nil {
			return nil, fmt.Errorf("scan turn: %w", err)
		}

		if len(toolCallsJSON) > 0 {
			if err := json.Unmarshal(toolCallsJSON, &t.ToolCalls); err != nil {
				return nil, fmt.Errorf("unmarshal tool_calls: %w", err)
			}
		}
		if len(toolResultsJSON) > 0 {
			if err := json.Unmarshal(toolResultsJSON, &t.ToolResults); err != nil {
				return nil, fmt.Errorf("unmarshal tool_results: %w", err)
			}
		}

		sesh.Turns = append(sesh.Turns, t)
	}

	if sesh.Turns == nil {
		sesh.Turns = make([]Turn, 0)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate turns: %w", err)
	}

	return &sesh, nil
}

func (s *PostgresStore) List(ctx context.Context, organizationID string) ([]Session, error) {
	query := fmt.Sprintf(`SELECT id, organization_id, COALESCE(user_id, ''), COALESCE(title, ''), COALESCE(pinned, FALSE), COALESCE(archived, FALSE), metadata, status, created_at, updated_at FROM %s WHERE organization_id = $1 ORDER BY created_at DESC`, s.table())

	rows, err := s.DB.QueryContext(ctx, query, organizationID)
	if err != nil {
		return nil, fmt.Errorf("list sessions: %w", err)
	}
	defer rows.Close()

	var sessions []Session
	for rows.Next() {
		var sesh Session
		var metadataJSON []byte
		if err := rows.Scan(&sesh.ID, &sesh.OrganizationID, &sesh.UserID, &sesh.Title, &sesh.Pinned, &sesh.Archived, &metadataJSON, &sesh.Status, &sesh.CreatedAt, &sesh.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan session: %w", err)
		}
		if len(metadataJSON) > 0 {
			if err := json.Unmarshal(metadataJSON, &sesh.Metadata); err != nil {
				return nil, fmt.Errorf("unmarshal metadata: %w", err)
			}
		}
		sessions = append(sessions, sesh)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate sessions: %w", err)
	}

	return sessions, nil
}

func (s *PostgresStore) Update(ctx context.Context, organizationID, sessionID string, updates SessionUpdates) (*Session, error) {
	var setClauses []string
	var args []any
	argIdx := 1

	if updates.Title != nil {
		setClauses = append(setClauses, fmt.Sprintf("title = $%d", argIdx))
		args = append(args, *updates.Title)
		argIdx++
	}
	if updates.Pinned != nil {
		setClauses = append(setClauses, fmt.Sprintf("pinned = $%d", argIdx))
		args = append(args, *updates.Pinned)
		argIdx++
	}
	if updates.Archived != nil {
		setClauses = append(setClauses, fmt.Sprintf("archived = $%d", argIdx))
		args = append(args, *updates.Archived)
		argIdx++
	}
	if updates.Status != nil {
		setClauses = append(setClauses, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, *updates.Status)
		argIdx++
	}
	if updates.Metadata != nil {
		metaBytes, err := json.Marshal(updates.Metadata)
		if err != nil {
			return nil, fmt.Errorf("marshal metadata: %w", err)
		}
		setClauses = append(setClauses, fmt.Sprintf("metadata = $%d::jsonb", argIdx))
		args = append(args, metaBytes)
		argIdx++
	}

	setClauses = append(setClauses, fmt.Sprintf("updated_at = $%d", argIdx))
	args = append(args, time.Now())
	argIdx++

	query := fmt.Sprintf(`UPDATE %s SET %s WHERE id = $%d AND organization_id = $%d`,
		s.table(),
		strings.Join(setClauses, ", "),
		argIdx,
		argIdx+1,
	)
	args = append(args, sessionID, organizationID)

	res, err := s.DB.ExecContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("update session: %w", err)
	}
	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return nil, ErrSessionNotFound
	}

	return s.Get(ctx, organizationID, sessionID)
}

func (s *PostgresStore) AddTurn(ctx context.Context, organizationID, sessionID string, turn Turn, maxTurns int) error {
	return db.RunInTx(s.DB, ctx, func(tx *sql.Tx) error {
		// Check existence
		var exists bool
		err := tx.QueryRowContext(ctx,
			fmt.Sprintf(`SELECT EXISTS(SELECT 1 FROM %s WHERE id = $1 AND organization_id = $2)`, s.table()),
			sessionID, organizationID,
		).Scan(&exists)
		if err != nil {
			return fmt.Errorf("check session: %w", err)
		}
		if !exists {
			return ErrSessionNotFound
		}

		toolCallsJSON, err := json.Marshal(turn.ToolCalls)
		if err != nil {
			return fmt.Errorf("marshal tool_calls: %w", err)
		}
		toolResultsJSON, err := json.Marshal(turn.ToolResults)
		if err != nil {
			return fmt.Errorf("marshal tool_results: %w", err)
		}

		// Insert turn
		_, err = tx.ExecContext(ctx,
			fmt.Sprintf(`INSERT INTO %s (id, session_id, role, content, tool_calls, tool_results, timestamp) VALUES ($1, $2, $3, $4, $5::jsonb, $6::jsonb, $7)`, s.turnsTable()),
			turn.ID, sessionID, turn.Role, turn.Content,
			toolCallsJSON, toolResultsJSON, turn.Timestamp,
		)
		if err != nil {
			return fmt.Errorf("insert turn: %w", err)
		}

		// Evict old turns if maxTurns limit
		if maxTurns > 0 {
			_, err = tx.ExecContext(ctx,
				fmt.Sprintf(`DELETE FROM %s WHERE session_id = $1 AND id NOT IN (SELECT id FROM %s WHERE session_id = $1 ORDER BY timestamp DESC LIMIT $2)`, s.turnsTable(), s.turnsTable()),
				sessionID, maxTurns,
			)
			if err != nil {
				return fmt.Errorf("evict turns: %w", err)
			}
		}

		// Update timestamp
		_, err = tx.ExecContext(ctx,
			fmt.Sprintf(`UPDATE %s SET updated_at = $1 WHERE id = $2`, s.table()),
			time.Now(), sessionID,
		)
		if err != nil {
			return fmt.Errorf("update timestamp: %w", err)
		}

		return nil
	})
}

func (s *PostgresStore) ReplaceTurns(ctx context.Context, organizationID, sessionID string, turns []Turn) error {
	return db.RunInTx(s.DB, ctx, func(tx *sql.Tx) error {
		var exists bool
		err := tx.QueryRowContext(ctx,
			fmt.Sprintf(`SELECT EXISTS(SELECT 1 FROM %s WHERE id = $1 AND organization_id = $2)`, s.table()),
			sessionID, organizationID,
		).Scan(&exists)
		if err != nil {
			return fmt.Errorf("check session: %w", err)
		}
		if !exists {
			return ErrSessionNotFound
		}

		if _, err := tx.ExecContext(ctx,
			fmt.Sprintf(`DELETE FROM %s WHERE session_id = $1`, s.turnsTable()),
			sessionID,
		); err != nil {
			return fmt.Errorf("delete turns: %w", err)
		}

		for _, turn := range turns {
			toolCallsJSON, err := json.Marshal(turn.ToolCalls)
			if err != nil {
				return fmt.Errorf("marshal tool_calls: %w", err)
			}
			toolResultsJSON, err := json.Marshal(turn.ToolResults)
			if err != nil {
				return fmt.Errorf("marshal tool_results: %w", err)
			}
			if _, err := tx.ExecContext(ctx,
				fmt.Sprintf(`INSERT INTO %s (id, session_id, role, content, tool_calls, tool_results, timestamp) VALUES ($1, $2, $3, $4, $5::jsonb, $6::jsonb, $7)`, s.turnsTable()),
				turn.ID, sessionID, turn.Role, turn.Content,
				toolCallsJSON, toolResultsJSON, turn.Timestamp,
			); err != nil {
				return fmt.Errorf("insert turn: %w", err)
			}
		}

		if _, err := tx.ExecContext(ctx,
			fmt.Sprintf(`UPDATE %s SET updated_at = $1 WHERE id = $2`, s.table()),
			time.Now(), sessionID,
		); err != nil {
			return fmt.Errorf("update timestamp: %w", err)
		}
		return nil
	})
}

func (s *PostgresStore) Delete(ctx context.Context, organizationID, sessionID string) error {
	query := fmt.Sprintf(`DELETE FROM %s WHERE id = $1 AND organization_id = $2`, s.table())
	_, err := s.DB.ExecContext(ctx, query, sessionID, organizationID)
	return err
}

func (s *PostgresStore) UpdateStatus(ctx context.Context, organizationID, sessionID string, status Status) error {
	query := fmt.Sprintf(`UPDATE %s SET status = $1, updated_at = NOW() WHERE id = $2 AND organization_id = $3`, s.table())
	result, err := s.DB.ExecContext(ctx, query, status, sessionID, organizationID)
	if err != nil {
		return fmt.Errorf("update status: %w", err)
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return ErrSessionNotFound
	}
	return nil
}

// CleanupExpired removes sessions older than the given duration.
func (s *PostgresStore) CleanupExpired(ctx context.Context, maxAge time.Duration) (int, error) {
	cutoff := time.Now().Add(-maxAge)

	// Delete turns first (due to FK constraint)
	turnsQuery := fmt.Sprintf(`DELETE FROM %s WHERE session_id IN (SELECT id FROM %s WHERE updated_at < $1)`, s.turnsTable(), s.table())
	_, err := s.DB.ExecContext(ctx, turnsQuery, cutoff)
	if err != nil {
		return 0, fmt.Errorf("cleanup turns: %w", err)
	}

	// Delete sessions
	sessionsQuery := fmt.Sprintf(`DELETE FROM %s WHERE updated_at < $1`, s.table())
	result, err := s.DB.ExecContext(ctx, sessionsQuery, cutoff)
	if err != nil {
		return 0, fmt.Errorf("cleanup sessions: %w", err)
	}
	n, _ := result.RowsAffected()
	return int(n), nil
}

var _ Store = (*PostgresStore)(nil)
