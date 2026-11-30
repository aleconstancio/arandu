package memorypg

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/aleconstancio/probat"
	"github.com/aleconstancio/probat/internal/id"
	"github.com/aleconstancio/probat/memory"
)

// RecordCitations increments cited_count for verified claim citations within scope.
func (s *PostgresStore) RecordCitations(ctx context.Context, scope probat.Scope, claimIDs []string) error {
	if err := scope.Validate(); err != nil || len(claimIDs) == 0 {
		return err
	}
	return s.withTenantTx(ctx, scope.TenantID, func(tx *sql.Tx) error {
		arr := toPGTextArray(claimIDs)
		_, err := tx.ExecContext(ctx,
			`UPDATE memory_claims SET cited_count = cited_count + 1
			 WHERE tenant_id = $1 AND ($2 = '' OR space_id = $2) AND id = ANY($3::text[])`,
			scope.TenantID, scope.SpaceID, arr,
		)
		return err
	})
}

// SubmitArbitration records an unresolved conflict within the tenant's daily digest cap.
func (s *PostgresStore) SubmitArbitration(ctx context.Context, item memory.HumanArbitrationItem) error {
	if err := item.Scope.Validate(); err != nil {
		return err
	}
	if item.ID == "" {
		item.ID = id.New("arb-")
	}
	return s.withTenantTx(ctx, item.Scope.TenantID, func(tx *sql.Tx) error {
		return s.insertDigestTx(ctx, tx, item)
	})
}

func (s *PostgresStore) insertDigestTx(ctx context.Context, tx *sql.Tx, item memory.HumanArbitrationItem) error {
	if s.digestCap > 0 {
		var pendingToday int
		if err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM memory_human_digest
			 WHERE tenant_id = $1 AND resolved = FALSE AND created_at >= CURRENT_DATE`,
			item.Scope.TenantID,
		).Scan(&pendingToday); err == nil && pendingToday >= s.digestCap {
			return nil
		}
	}
	var dup int
	if err := tx.QueryRowContext(ctx,
		`SELECT 1 FROM memory_human_digest
		 WHERE tenant_id = $1 AND target_id = $2 AND kind = $3 AND resolved = FALSE LIMIT 1`,
		item.Scope.TenantID, item.TargetID, item.Kind,
	).Scan(&dup); err == nil {
		return nil
	}
	cands, _ := json.Marshal(item.CandidateIDs)
	_, err := tx.ExecContext(ctx, `
		INSERT INTO memory_human_digest (tenant_id, id, space_id, kind, target_id, summary, candidate_ids)
		VALUES ($1,$2,$3,$4,$5,$6,$7::jsonb)
		ON CONFLICT (tenant_id, id) DO NOTHING
	`, item.Scope.TenantID, item.ID, item.Scope.SpaceID, item.Kind, item.TargetID, item.Summary, string(cands))
	return err
}

// PendingArbitrations returns unresolved human arbitration items for the scope.
func (s *PostgresStore) PendingArbitrations(ctx context.Context, scope probat.Scope, limit int) ([]memory.HumanArbitrationItem, error) {
	if err := scope.Validate(); err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 20
	}
	var out []memory.HumanArbitrationItem
	err := s.withTenantTx(ctx, scope.TenantID, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx, `
			SELECT id, space_id, kind, target_id, summary, candidate_ids, resolved, resolution, created_at
			FROM memory_human_digest
			WHERE tenant_id = $1 AND ($2 = '' OR space_id = '' OR space_id = $2) AND resolved = FALSE
			ORDER BY created_at DESC LIMIT $3
		`, scope.TenantID, scope.SpaceID, limit)
		if err != nil {
			return err
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var it memory.HumanArbitrationItem
			var rawCands []byte
			it.Scope.TenantID = scope.TenantID
			if err := rows.Scan(&it.ID, &it.Scope.SpaceID, &it.Kind, &it.TargetID, &it.Summary, &rawCands, &it.Resolved, &it.Resolution, &it.CreatedAt); err != nil {
				return err
			}
			_ = json.Unmarshal(rawCands, &it.CandidateIDs)
			out = append(out, it)
		}
		return rows.Err()
	})
	return out, err
}

// ResolveArbitration marks a human digest item resolved with the given decision text.
func (s *PostgresStore) ResolveArbitration(ctx context.Context, scope probat.Scope, itemID, resolution string) error {
	if err := scope.Validate(); err != nil {
		return err
	}
	return s.withTenantTx(ctx, scope.TenantID, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `
			UPDATE memory_human_digest
			SET resolved = TRUE, resolution = $1
			WHERE tenant_id = $2 AND id = $3 AND ($4 = '' OR space_id = $4)
		`, resolution, scope.TenantID, itemID, scope.SpaceID)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return fmt.Errorf("%w: arbitration item %q not found", probat.ErrNotFound, itemID)
		}
		return nil
	})
}
