package session

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"regexp"
	"time"

	"github.com/google/uuid"
	"github.com/urupedev/arandu/v2/infra/db"
)

var validTableName = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

func validateTableName(name string) error {
	if !validTableName.MatchString(name) {
		return fmt.Errorf("invalid table name: %q", name)
	}
	return nil
}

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
	if err := validateTableName(name); err != nil {
		panic("arandu: invalid session table name: " + err.Error())
	}
	return name
}

func (s *PostgresStore) turnsTable() string {
	return s.table() + "_turns"
}

// EnsureSchema creates the sessions and turns tables.
func (s *PostgresStore) EnsureSchema(ctx context.Context) error {
	if err := validateTableName(s.TableName); err != nil {
		return err
	}

	sessionsTable := s.table()
	turnsTable := s.turnsTable()

	queries := []string{
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (
			id TEXT PRIMARY KEY,
			organization_id TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'active',
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`, sessionsTable),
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
	query := fmt.Sprintf(`SELECT id, organization_id, status, created_at, updated_at FROM %s WHERE id = $1 AND organization_id = $2`, s.table())

	var sesh Session
	err := s.DB.QueryRowContext(ctx, query, sessionID, organizationID).Scan(
		&sesh.ID, &sesh.OrganizationID, &sesh.Status, &sesh.CreatedAt, &sesh.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, ErrSessionNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get session: %w", err)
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
	query := fmt.Sprintf(`SELECT id, organization_id, status, created_at, updated_at FROM %s WHERE organization_id = $1 ORDER BY created_at DESC`, s.table())

	rows, err := s.DB.QueryContext(ctx, query, organizationID)
	if err != nil {
		return nil, fmt.Errorf("list sessions: %w", err)
	}
	defer rows.Close()

	var sessions []Session
	for rows.Next() {
		var sesh Session
		if err := rows.Scan(&sesh.ID, &sesh.OrganizationID, &sesh.Status, &sesh.CreatedAt, &sesh.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan session: %w", err)
		}
		sessions = append(sessions, sesh)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate sessions: %w", err)
	}

	return sessions, nil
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
