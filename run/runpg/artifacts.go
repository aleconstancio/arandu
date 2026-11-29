package runpg

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/aleconstancio/arandu"
	"github.com/aleconstancio/arandu/run"
)

// PutArtifact persists a new version of a named artifact for runID inside FORCE RLS.
func (s *PostgresStore) PutArtifact(ctx context.Context, tenantID string, art run.Artifact) (run.Artifact, error) {
	if s == nil || s.DB == nil {
		return run.Artifact{}, fmt.Errorf("%w: database connection is required", run.ErrInvalidRequest)
	}
	if err := validateScope(tenantID, art.RunID); err != nil {
		return run.Artifact{}, err
	}
	if art.Name == "" {
		return run.Artifact{}, fmt.Errorf("%w: artifact name is required", run.ErrInvalidRequest)
	}
	if art.ID == "" {
		id, err := randomID("art_")
		if err != nil {
			return run.Artifact{}, err
		}
		art.ID = id
	}
	if art.MediaType == "" {
		art.MediaType = "text/plain"
	}
	if art.Status == "" {
		art.Status = arandu.ArtifactDraft
	}
	if art.Trust == 0 {
		art.Trust = arandu.TrustAgentInference
	}
	if len(art.Body) > 0 {
		sum := sha256.Sum256(art.Body)
		art.ContentSHA256 = hex.EncodeToString(sum[:])
		art.SizeBytes = int64(len(art.Body))
	}

	var stored run.Artifact
	err := s.withTenantTx(ctx, tenantID, func(tx *sql.Tx) error {
		if _, err := s.lockRun(ctx, tx, tenantID, art.RunID); err != nil {
			return err
		}
		var maxVer int
		if err := tx.QueryRowContext(ctx,
			`SELECT COALESCE(MAX(version), 0) FROM run_artifacts WHERE tenant_id = $1 AND run_id = $2 AND name = $3`,
			tenantID, art.RunID, art.Name,
		).Scan(&maxVer); err != nil {
			return fmt.Errorf("read artifact version: %w", err)
		}
		art.TenantID = tenantID
		art.Version = maxVer + 1
		art.CreatedAt = s.nowTime().UTC()

		srcJSON, _ := json.Marshal(art.SourceIDs)
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO run_artifacts (
				tenant_id, id, run_id, name, media_type, version,
				content_sha256, size_bytes, body, uri, trust_level, status,
				source_ids, created_by, created_at
			) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13::jsonb,$14,$15)
		`,
			tenantID, art.ID, art.RunID, art.Name, art.MediaType, art.Version,
			art.ContentSHA256, art.SizeBytes, art.Body, art.URI, int(art.Trust), string(art.Status),
			string(srcJSON), art.CreatedBy, art.CreatedAt,
		); err != nil {
			return fmt.Errorf("insert artifact: %w", err)
		}
		stored = art
		return nil
	})
	return stored, err
}

// GetArtifact loads a single artifact by ID for tenantID.
func (s *PostgresStore) GetArtifact(ctx context.Context, tenantID, runID, artifactID string) (*run.Artifact, error) {
	if s == nil || s.DB == nil {
		return nil, fmt.Errorf("%w: database connection is required", run.ErrInvalidRequest)
	}
	if err := validateScope(tenantID, runID); err != nil {
		return nil, err
	}
	if artifactID == "" {
		return nil, fmt.Errorf("%w: artifact id is required", run.ErrInvalidRequest)
	}

	var out *run.Artifact
	err := s.withTenantTx(ctx, tenantID, func(tx *sql.Tx) error {
		row := tx.QueryRowContext(ctx, `
			SELECT id, run_id, tenant_id, name, media_type, version, content_sha256,
			       size_bytes, body, uri, trust_level, status, source_ids, created_by, created_at
			FROM run_artifacts
			WHERE tenant_id = $1 AND run_id = $2 AND id = $3
		`, tenantID, runID, artifactID)
		art, err := scanArtifact(row)
		if errors.Is(err, sql.ErrNoRows) {
			return arandu.ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("get artifact: %w", err)
		}
		out = &art
		return nil
	})
	return out, err
}

// ListArtifacts lists all artifacts for runID in creation order.
func (s *PostgresStore) ListArtifacts(ctx context.Context, tenantID, runID string) ([]run.Artifact, error) {
	if s == nil || s.DB == nil {
		return nil, fmt.Errorf("%w: database connection is required", run.ErrInvalidRequest)
	}
	if err := validateScope(tenantID, runID); err != nil {
		return nil, err
	}

	var out []run.Artifact
	err := s.withTenantTx(ctx, tenantID, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx, `
			SELECT id, run_id, tenant_id, name, media_type, version, content_sha256,
			       size_bytes, body, uri, trust_level, status, source_ids, created_by, created_at
			FROM run_artifacts
			WHERE tenant_id = $1 AND run_id = $2
			ORDER BY created_at ASC, version ASC
		`, tenantID, runID)
		if err != nil {
			return fmt.Errorf("list artifacts: %w", err)
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			art, scanErr := scanArtifact(rows)
			if scanErr != nil {
				return fmt.Errorf("scan artifact: %w", scanErr)
			}
			out = append(out, art)
		}
		return rows.Err()
	})
	return out, err
}

// AddUsage atomically increments durable micro-cent cost on a run inside FORCE RLS.
func (s *PostgresStore) AddUsage(ctx context.Context, tenantID, runID string, usage arandu.Usage) error {
	if s == nil || s.DB == nil {
		return fmt.Errorf("%w: database connection is required", run.ErrInvalidRequest)
	}
	if err := validateScope(tenantID, runID); err != nil {
		return err
	}
	return s.withTenantTx(ctx, tenantID, func(tx *sql.Tx) error {
		now := s.nowTime().UTC()
		res, err := tx.ExecContext(ctx, `
			UPDATE runs
			SET cost_micro_cents = cost_micro_cents + $1,
			    cost_cents = (cost_micro_cents + $1) / 10000,
			    updated_at = $2
			WHERE tenant_id = $3 AND id = $4
		`, usage.CostMicroCents, now, tenantID, runID)
		if err != nil {
			return fmt.Errorf("add usage: %w", err)
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return run.ErrRunNotFound
		}
		return nil
	})
}

func scanArtifact(row interface{ Scan(dest ...any) error }) (run.Artifact, error) {
	var (
		art    run.Artifact
		trust  int
		status string
		rawSrc []byte
	)
	if err := row.Scan(
		&art.ID, &art.RunID, &art.TenantID, &art.Name, &art.MediaType, &art.Version,
		&art.ContentSHA256, &art.SizeBytes, &art.Body, &art.URI,
		&trust, &status, &rawSrc, &art.CreatedBy, &art.CreatedAt,
	); err != nil {
		return run.Artifact{}, err
	}
	if trust < 0 {
		trust = 0
	} else if trust > 255 {
		trust = 255
	}
	art.Trust = arandu.TrustLevel(trust)
	art.Status = arandu.ArtifactStatus(status)
	if len(rawSrc) > 0 {
		_ = json.Unmarshal(rawSrc, &art.SourceIDs)
	}
	return art, nil
}
