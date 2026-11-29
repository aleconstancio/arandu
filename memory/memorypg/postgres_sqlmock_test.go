package memorypg

import (
	"context"
	"crypto/sha256"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"

	"github.com/aleconstancio/arandu"
	"github.com/aleconstancio/arandu/memory"
)

func claimMockColumns() []string {
	return []string{
		"id", "space_id", "agent_id", "evidence_id", "evidence_hash",
		"span_start", "span_end", "verbatim_quote",
		"subject_canonical", "predicate", "object_canonical", "natural_text",
		"trust_level", "source_precedence", "status",
		"valid_from", "valid_until", "ingested_at",
		"superseded_by_id", "conflict_group_id", "cited_count", "embedding",
	}
}

func TestPostgresStore_SQLMock(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	scope := arandu.Scope{TenantID: "org-1", SpaceID: "sp-1", AgentID: "agent-7"}

	t.Run("CommitClaim acquires advisory lock and writes evidence and claim", func(t *testing.T) {
		conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
		if err != nil {
			t.Fatalf("sqlmock.New: %v", err)
		}
		defer func() { _ = conn.Close() }()

		store := NewPostgresStore(conn)
		raw := "Contract C-100 status is active"
		hash := sha256.Sum256([]byte(raw))

		mock.ExpectBegin()
		mock.ExpectExec(`SELECT set_config\('app\.current_organization'`).
			WithArgs("org-1").
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectExec(`SELECT pg_advisory_xact_lock`).
			WithArgs(sqlmock.AnyArg()).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectQuery(`SELECT .* FROM memory_claims`).
			WithArgs("org-1", "sp-1", sqlmock.AnyArg(), "status").
			WillReturnRows(sqlmock.NewRows(claimMockColumns()))
		mock.ExpectExec(`INSERT INTO memory_evidence`).
			WithArgs(
				"org-1", "ev-1", "sp-1", "agent-7", "doc://c-100",
				hash[:], raw, int(arandu.TrustSystemVerified), 100, "", sqlmock.AnyArg(),
			).
			WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectExec(`INSERT INTO memory_claims`).
			WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectCommit()

		outcome, err := store.CommitClaim(context.Background(), memory.ClaimCandidate{
			ID: "clm-1",
			Evidence: memory.EvidenceRef{
				ID:               "ev-1",
				Scope:            scope,
				SourceURI:        "doc://c-100",
				ContentSHA256:    hash,
				RawContent:       raw,
				Trust:            arandu.TrustSystemVerified,
				SourcePrecedence: 100,
				CapturedAt:       now,
			},
			SubjectRaw:     "contract:c-100",
			Predicate:      "status",
			ObjectRaw:      "active",
			NaturalText:    raw,
			Quote:          raw,
			ValidFrom:      now,
			RequestedTrust: arandu.TrustSystemVerified,
		})
		if err != nil {
			t.Fatalf("CommitClaim error: %v", err)
		}
		if outcome.Action != memory.CommitAccepted || outcome.Claim == nil || outcome.Claim.ID != "clm-1" {
			t.Fatalf("unexpected outcome: %+v", outcome)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet SQL expectations: %v", err)
		}
	})

	t.Run("QueryMemory binds agent_id and bi-temporal AsOf", func(t *testing.T) {
		conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
		if err != nil {
			t.Fatalf("sqlmock.New: %v", err)
		}
		defer func() { _ = conn.Close() }()

		store := NewPostgresStore(conn)
		asOf := now.Add(time.Hour)
		hash := sha256.Sum256([]byte("active quote"))

		mock.ExpectBegin()
		mock.ExpectExec(`SELECT set_config\('app\.current_organization'`).
			WithArgs("org-1").
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectQuery(`SELECT .* FROM memory_claims`).
			WithArgs("org-1", "sp-1", "agent-7", int(arandu.TrustAgentInference), nil, asOf, "contract", string(memory.ClaimActive), 30).
			WillReturnRows(sqlmock.NewRows(claimMockColumns()).AddRow(
				"clm-1", "sp-1", "agent-7", "ev-1", hash[:],
				0, 12, "active quote",
				"contract:c-100", "status", "active", "Contract is active",
				int(arandu.TrustSystemVerified), 100, string(memory.ClaimActive),
				now, nil, now, "", "", int64(2), nil,
			))
		mock.ExpectCommit()

		bundle, err := store.QueryMemory(context.Background(), memory.RecallQuery{
			Scope:    scope,
			Text:     "contract",
			AsOf:     &asOf,
			MinTrust: arandu.TrustAgentInference,
		})
		if err != nil {
			t.Fatalf("QueryMemory error: %v", err)
		}
		if len(bundle.Claims) != 1 || bundle.Claims[0].Scope.AgentID != "agent-7" {
			t.Fatalf("unexpected claims: %+v", bundle.Claims)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet SQL expectations: %v", err)
		}
	})

	t.Run("RevokeEvidence cascades stale claims", func(t *testing.T) {
		conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
		if err != nil {
			t.Fatalf("sqlmock.New: %v", err)
		}
		defer func() { _ = conn.Close() }()

		store := NewPostgresStore(conn)

		mock.ExpectBegin()
		mock.ExpectExec(`SELECT set_config\('app\.current_organization'`).
			WithArgs("org-1").
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectExec(`UPDATE memory_evidence SET revoked_by`).
			WithArgs("ev-rev", "org-1", "ev-1", "sp-1").
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectQuery(`UPDATE memory_claims`).
			WithArgs("ev-rev", "org-1", "ev-1", "sp-1").
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("clm-1"))
		mock.ExpectExec(`INSERT INTO outbox`).
			WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectCommit()

		report, err := store.RevokeEvidence(context.Background(), scope, "ev-1", "ev-rev")
		if err != nil {
			t.Fatalf("RevokeEvidence error: %v", err)
		}
		if len(report.RevokedClaimIDs) != 1 || report.RevokedClaimIDs[0] != "clm-1" {
			t.Fatalf("unexpected revoked claims: %+v", report)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet SQL expectations: %v", err)
		}
	})

	t.Run("EnsureSchema executes embedded epistemic DDL", func(t *testing.T) {
		conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
		if err != nil {
			t.Fatalf("sqlmock.New: %v", err)
		}
		defer func() { _ = conn.Close() }()

		mock.ExpectExec(`CREATE TABLE IF NOT EXISTS memory_evidence`).
			WillReturnResult(sqlmock.NewResult(0, 0))

		store := NewPostgresStore(conn)
		if err := store.EnsureSchema(context.Background()); err != nil {
			t.Fatalf("EnsureSchema error: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet SQL expectations: %v", err)
		}
	})
}
