package memorypg

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/aleconstancio/arandu"
	"github.com/aleconstancio/arandu/internal/id"
	"github.com/aleconstancio/arandu/internal/sqlutil"
	"github.com/aleconstancio/arandu/memory"
	"github.com/aleconstancio/arandu/migrations"
)

// PostgresStore is the ACID PostgreSQL implementation of the epistemic memory kernel.
// It uses sqlutil.RunInTenantTx (PostgreSQL RLS via app.current_organization),
// pg_advisory_xact_lock per (tenant, space, subject, predicate) slot, bi-temporal
// immutable history, single-query CTE cascade invalidation, and transactional outbox events.
type PostgresStore struct {
	DB        *sql.DB
	gate      *memory.QuarantineGate
	digestCap int
}

// PostgresOption configures a PostgresStore.
type PostgresOption func(*PostgresStore)

// WithPostgresQuarantine sets a custom QuarantineGate.
func WithPostgresQuarantine(g *memory.QuarantineGate) PostgresOption {
	return func(s *PostgresStore) {
		if g != nil {
			s.gate = g
		}
	}
}

// WithPostgresDigestCap caps unresolved items surfaced per tenant per day.
func WithPostgresDigestCap(dailyCap int) PostgresOption {
	return func(s *PostgresStore) {
		if dailyCap > 0 {
			s.digestCap = dailyCap
		}
	}
}

// NewPostgresStore wraps an existing *sql.DB connection.
func NewPostgresStore(conn *sql.DB, opts ...PostgresOption) *PostgresStore {
	s := &PostgresStore{
		DB:        conn,
		gate:      memory.NewQuarantineGate(memory.QuarantineConfig{}),
		digestCap: 20,
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

func (s *PostgresStore) withTenantTx(ctx context.Context, tenantID string, fn func(tx *sql.Tx) error) error {
	return sqlutil.RunInTenantTx(ctx, s.DB, tenantID, fn)
}

// EnsureSchema applies the embedded epistemic memory schema idempotently.
func (s *PostgresStore) EnsureSchema(ctx context.Context) error {
	if s == nil || s.DB == nil {
		return fmt.Errorf("%w: database connection is required", arandu.ErrValidation)
	}
	ddl, err := migrations.EpistemicUpSQL()
	if err != nil {
		return fmt.Errorf("load epistemic schema: %w", err)
	}
	if _, err := s.DB.ExecContext(ctx, ddl); err != nil {
		return fmt.Errorf("migrate epistemic schema: %w", err)
	}
	return nil
}

// CommitClaim validates candidate through quarantine, acquires a transaction-scoped
// advisory lock on the canonical slot, resolves contradictions, and emits outbox events.
func (s *PostgresStore) CommitClaim(ctx context.Context, candidate memory.ClaimCandidate) (memory.CommitOutcome, error) {
	claim, ev, baseOutcome, stageErr := s.gate.Stage(ctx, candidate)
	if stageErr != nil {
		return memory.CommitOutcome{}, stageErr
	}
	if baseOutcome.Action == memory.CommitRejected {
		return baseOutcome, nil
	}

	var outcome memory.CommitOutcome
	txErr := s.withTenantTx(ctx, claim.Scope.TenantID, func(tx *sql.Tx) error {
		lockKey := sqlutil.AdvisoryLockKey(claim.Scope.TenantID, claim.Scope.SpaceID, claim.SubjectCanonical, claim.Predicate)
		if _, lockErr := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1)`, lockKey); lockErr != nil {
			return fmt.Errorf("advisory lock: %w", lockErr)
		}

		active, slotErr := s.selectActiveSlotTx(ctx, tx, claim.Scope, claim.SubjectCanonical, claim.Predicate)
		if slotErr != nil {
			return slotErr
		}

		action, supersede, conflict, adjErr := s.gate.Adjudicate(ctx, claim, active)
		if adjErr != nil {
			return adjErr
		}
		if action == memory.CommitDuplicate {
			outcome = memory.CommitOutcome{Action: memory.CommitDuplicate, EntailmentScore: baseOutcome.EntailmentScore}
			return nil
		}
		if action == memory.CommitRejected {
			outcome = memory.CommitOutcome{
				Action:          memory.CommitRejected,
				EntailmentScore: baseOutcome.EntailmentScore,
				RejectionReason: "lower_precedence_than_active_claim",
			}
			return nil
		}

		if err := insertEvidenceTx(ctx, tx, ev); err != nil {
			return err
		}

		outcome = memory.CommitOutcome{
			Action:          action,
			EntailmentScore: baseOutcome.EntailmentScore,
		}

		if action == memory.CommitConflict {
			groupID := id.New("conf-")
			claim.Status = memory.ClaimConflict
			claim.ConflictGroupID = groupID
			if err := insertClaimTx(ctx, tx, claim); err != nil {
				return err
			}
			candIDs := []string{claim.ID}
			for i := range conflict {
				if _, err := tx.ExecContext(ctx,
					`UPDATE memory_claims SET status = 'conflict', conflict_group_id = $1 WHERE tenant_id = $2 AND id = $3`,
					groupID, claim.Scope.TenantID, conflict[i].ID,
				); err != nil {
					return fmt.Errorf("mark conflict: %w", err)
				}
				candIDs = append(candIDs, conflict[i].ID)
			}
			outcome.Claim = claim
			outcome.ConflictGroupID = groupID

			if err := s.insertDigestTx(ctx, tx, memory.HumanArbitrationItem{
				ID:           id.New("arb-"),
				Scope:        claim.Scope,
				Kind:         "conflict",
				TargetID:     groupID,
				Summary:      fmt.Sprintf("Conflict on %s.%s: %q", claim.SubjectCanonical, claim.Predicate, claim.NaturalText),
				CandidateIDs: candIDs,
				CreatedAt:    time.Now().UTC(),
			}); err != nil {
				return fmt.Errorf("enqueue conflict arbitration: %w", err)
			}
			if err := enqueueOutboxTx(ctx, tx, claim.Scope.TenantID, "memory.claim.conflict", map[string]any{
				"tenant_id":         claim.Scope.TenantID,
				"conflict_group_id": groupID,
				"claim_ids":         candIDs,
			}); err != nil {
				return fmt.Errorf("enqueue conflict outbox: %w", err)
			}
			return nil
		}

		var changedIDs []string
		for i := range supersede {
			if _, err := tx.ExecContext(ctx,
				`UPDATE memory_claims SET valid_until = $1, status = 'superseded', superseded_by_id = $2 WHERE tenant_id = $3 AND id = $4`,
				claim.ValidFrom, claim.ID, claim.Scope.TenantID, supersede[i].ID,
			); err != nil {
				return fmt.Errorf("supersede claim %s: %w", supersede[i].ID, err)
			}
			outcome.SupersededIDs = append(outcome.SupersededIDs, supersede[i].ID)
			changedIDs = append(changedIDs, supersede[i].ID)
		}

		if err := insertClaimTx(ctx, tx, claim); err != nil {
			return err
		}
		outcome.Claim = claim

		if len(changedIDs) > 0 {
			if err := enqueueOutboxTx(ctx, tx, claim.Scope.TenantID, "memory.claim.superseded", map[string]any{
				"tenant_id":         claim.Scope.TenantID,
				"space_id":          claim.Scope.SpaceID,
				"subject_canonical": claim.SubjectCanonical,
				"predicate":         claim.Predicate,
				"new_claim_id":      claim.ID,
				"superseded_ids":    changedIDs,
			}); err != nil {
				return fmt.Errorf("enqueue superseded outbox: %w", err)
			}
		}
		return nil
	})
	return outcome, txErr
}

// PutEvidence persists raw tool or document content as an immutable Tier 0 EvidenceRef (implements tool.SpillStore).
func (s *PostgresStore) PutEvidence(ctx context.Context, scope arandu.Scope, sourceURI, content string, trust arandu.TrustLevel) (string, error) {
	if err := scope.Validate(); err != nil {
		return "", err
	}
	evID := id.New("ev_")
	ev := &memory.EvidenceRef{
		ID:            evID,
		Scope:         scope,
		SourceURI:     sourceURI,
		ContentSHA256: sha256.Sum256([]byte(content)),
		RawContent:    content,
		Trust:         trust,
		CapturedAt:    time.Now().UTC(),
	}
	err := s.withTenantTx(ctx, scope.TenantID, func(tx *sql.Tx) error {
		return insertEvidenceTx(ctx, tx, ev)
	})
	if err != nil {
		return "", err
	}
	return evID, nil
}

func (s *PostgresStore) selectActiveSlotTx(ctx context.Context, tx *sql.Tx, scope arandu.Scope, subject, predicate string) ([]memory.Claim, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT id, space_id, agent_id, evidence_id, evidence_hash, span_start, span_end, verbatim_quote,
		       subject_canonical, predicate, object_canonical, natural_text, trust_level, source_precedence,
		       status, valid_from, valid_until, ingested_at, superseded_by_id, conflict_group_id, cited_count, embedding
		FROM memory_claims
		WHERE tenant_id = $1 AND space_id = $2 AND subject_canonical = $3 AND predicate = $4
		  AND status = 'active' AND valid_until IS NULL
	`, scope.TenantID, scope.SpaceID, subject, predicate)
	if err != nil {
		return nil, fmt.Errorf("select active slot: %w", err)
	}
	defer func() { _ = rows.Close() }()
	return scanClaims(scope.TenantID, rows)
}

func insertEvidenceTx(ctx context.Context, tx *sql.Tx, ev *memory.EvidenceRef) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO memory_evidence (tenant_id, id, space_id, agent_id, source_uri, content_sha256, raw_content, trust_level, source_precedence, revokes_id, captured_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		ON CONFLICT (tenant_id, id) DO NOTHING
	`, ev.Scope.TenantID, ev.ID, ev.Scope.SpaceID, ev.Scope.AgentID, ev.SourceURI,
		ev.ContentSHA256[:], ev.RawContent, int(ev.Trust), int(ev.SourcePrecedence), ev.RevokesID, ev.CapturedAt)
	if err != nil {
		return fmt.Errorf("insert evidence: %w", err)
	}
	return nil
}

func insertClaimTx(ctx context.Context, tx *sql.Tx, c *memory.Claim) error {
	var embParam any
	if len(c.Embedding) > 0 {
		embParam = formatPGFloatArray(c.Embedding)
	}
	_, err := tx.ExecContext(ctx, `
		INSERT INTO memory_claims (
			tenant_id, id, space_id, agent_id, evidence_id, evidence_hash, span_start, span_end, verbatim_quote,
			subject_canonical, predicate, object_canonical, natural_text, trust_level, source_precedence,
			status, valid_from, valid_until, ingested_at, superseded_by_id, conflict_group_id, cited_count, embedding
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23::double precision[])
	`, c.Scope.TenantID, c.ID, c.Scope.SpaceID, c.Scope.AgentID, c.Proof.EvidenceID, c.Proof.EvidenceHash[:],
		c.Proof.ByteStart, c.Proof.ByteEnd, c.Proof.Quote,
		c.SubjectCanonical, c.Predicate, c.ObjectCanonical, c.NaturalText,
		int(c.Trust), int(c.SourcePrecedence), string(c.Status),
		c.ValidFrom, c.ValidUntil, c.IngestedAt, c.SupersededByID, c.ConflictGroupID, c.CitedCount, embParam)
	if err != nil {
		return fmt.Errorf("insert claim: %w", err)
	}
	return nil
}

// QueryMemory executes bi-temporal, scope-strict FTS + vector retrieval in PostgreSQL.
func (s *PostgresStore) QueryMemory(ctx context.Context, query memory.RecallQuery) (memory.RecallBundle, error) {
	if err := query.Scope.Validate(); err != nil {
		return memory.RecallBundle{}, err
	}
	limit := query.Limit
	if limit <= 0 {
		limit = 15
	}

	var bundle memory.RecallBundle
	err := s.withTenantTx(ctx, query.Scope.TenantID, func(tx *sql.Tx) error {
		var subjectsParam any
		if len(query.Subjects) > 0 {
			norm := make([]string, len(query.Subjects))
			for i, sub := range query.Subjects {
				norm[i] = canonicalText(sub)
			}
			subjectsParam = toPGTextArray(norm)
		}

		var asOfParam any
		if query.AsOf != nil {
			asOfParam = *query.AsOf
		}

		baseArgs := []any{
			query.Scope.TenantID,
			query.Scope.SpaceID,
			query.Scope.AgentID,
			int(query.MinTrust),
			subjectsParam,
			asOfParam,
			query.Text,
		}

		const claimQuery = `
			SELECT id, space_id, agent_id, evidence_id, evidence_hash, span_start, span_end, verbatim_quote,
			       subject_canonical, predicate, object_canonical, natural_text, trust_level, source_precedence,
			       status, valid_from, valid_until, ingested_at, superseded_by_id, conflict_group_id, cited_count, embedding
			FROM memory_claims
			WHERE tenant_id = $1
			  AND ($2 = '' OR space_id = '' OR space_id = $2)
			  AND ($3 = '' OR agent_id = '' OR agent_id = $3)
			  AND trust_level >= $4
			  AND ($5::text[] IS NULL OR subject_canonical = ANY($5::text[]))
			  AND (
			    ($6::timestamptz IS NULL AND valid_until IS NULL)
			    OR ($6::timestamptz IS NOT NULL AND ingested_at <= $6::timestamptz AND valid_from <= $6::timestamptz AND (valid_until IS NULL OR valid_until > $6::timestamptz))
			  )
			  AND ($7 = '' OR search_vector @@ websearch_to_tsquery('simple', $7))
			  AND status = $8
			ORDER BY trust_level DESC, cited_count DESC, valid_from DESC
			LIMIT $9`

		rows, err := tx.QueryContext(ctx, claimQuery, append(append([]any{}, baseArgs...), string(memory.ClaimActive), limit*2)...)
		if err != nil {
			return fmt.Errorf("query claims: %w", err)
		}
		claims, err := scanClaims(query.Scope.TenantID, rows)
		_ = rows.Close()
		if err != nil {
			return err
		}

		if len(query.Embedding) > 0 {
			semanticPool := claims
			if len(semanticPool) < limit && query.Text != "" {
				semArgs := append([]any{}, baseArgs...)
				semArgs[6] = "" // widen candidate pool to active claims with stored embeddings
				sRows, semErr := tx.QueryContext(ctx, claimQuery, append(semArgs, string(memory.ClaimActive), limit*4)...)
				if semErr != nil {
					return fmt.Errorf("query semantic claims: %w", semErr)
				}
				extra, scanErr := scanClaims(query.Scope.TenantID, sRows)
				_ = sRows.Close()
				if scanErr != nil {
					return scanErr
				}
				semanticPool = extra
			}
			claims = mergeRRFClaims(claims, semanticPool, query.Embedding, limit)
		} else if len(claims) > limit {
			claims = claims[:limit]
		}
		bundle.Claims = claims

		if query.IncludeConflicts {
			cRows, err := tx.QueryContext(ctx, claimQuery, append(append([]any{}, baseArgs...), string(memory.ClaimConflict), limit)...)
			if err != nil {
				return fmt.Errorf("query conflicts: %w", err)
			}
			bundle.Conflicts, err = scanClaims(query.Scope.TenantID, cRows)
			_ = cRows.Close()
			if err != nil {
				return err
			}
		}

		return nil
	})
	return bundle, err
}

// RevokeEvidence marks a Tier 0 EvidenceRef revoked and cascades STALE to derived Tier 1 claims inside one transaction.
func (s *PostgresStore) RevokeEvidence(ctx context.Context, scope arandu.Scope, evidenceID, revokingEvidenceID string) (memory.InvalidationReport, error) {
	if err := scope.Validate(); err != nil {
		return memory.InvalidationReport{}, err
	}
	if revokingEvidenceID == "" {
		revokingEvidenceID = "revoked"
	}
	report := memory.InvalidationReport{EvidenceID: evidenceID}

	err := s.withTenantTx(ctx, scope.TenantID, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `
			UPDATE memory_evidence SET revoked_by = $1
			WHERE tenant_id = $2 AND id = $3 AND ($4 = '' OR space_id = $4) AND revoked_by IS NULL
		`, revokingEvidenceID, scope.TenantID, evidenceID, scope.SpaceID)
		if err != nil {
			return fmt.Errorf("revoke evidence: %w", err)
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return fmt.Errorf("%w: evidence %q not found or already revoked", arandu.ErrNotFound, evidenceID)
		}

		rows, err := tx.QueryContext(ctx, `
			UPDATE memory_claims
			SET valid_until = NOW(), status = 'stale', superseded_by_id = $1
			WHERE tenant_id = $2 AND evidence_id = $3 AND ($4 = '' OR space_id = $4) AND status IN ('active', 'conflict')
			RETURNING id
		`, revokingEvidenceID, scope.TenantID, evidenceID, scope.SpaceID)
		if err != nil {
			return fmt.Errorf("invalidate derived claims: %w", err)
		}
		for rows.Next() {
			var cid string
			if err := rows.Scan(&cid); err != nil {
				_ = rows.Close()
				return err
			}
			report.RevokedClaimIDs = append(report.RevokedClaimIDs, cid)
		}
		if err := rows.Close(); err != nil {
			return err
		}

		if err := enqueueOutboxTx(ctx, tx, scope.TenantID, "memory.evidence.revoked", report); err != nil {
			return fmt.Errorf("enqueue revocation outbox: %w", err)
		}
		return nil
	})
	return report, err
}

func enqueueOutboxTx(ctx context.Context, tx *sql.Tx, tenantID, eventType string, payload any) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	meta, _ := json.Marshal(map[string]any{"organization_id": tenantID})
	_, err = tx.ExecContext(ctx,
		`INSERT INTO outbox_events (id, tenant_id, event_type, payload, metadata, created_at)
		 VALUES ($1, $2, $3, $4, $5, NOW())`,
		id.New("obx_"), tenantID, eventType, raw, meta,
	)
	return err
}

var (
	_ memory.EpistemicStore   = (*PostgresStore)(nil)
	_ memory.CitationRecorder = (*PostgresStore)(nil)
	_ memory.DigestSink       = (*PostgresStore)(nil)
)
