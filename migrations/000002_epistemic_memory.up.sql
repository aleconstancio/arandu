-- Epistemic Proof-Carrying Memory Schema (Tier 0 EvidenceRef + Tier 1 Claim + Human Arbitration Digest)

CREATE TABLE IF NOT EXISTS memory_evidence (
    tenant_id         TEXT NOT NULL,
    id                TEXT NOT NULL,
    space_id          TEXT NOT NULL DEFAULT '',
    agent_id          TEXT NOT NULL DEFAULT '',
    source_uri        TEXT NOT NULL,
    content_sha256    BYTEA NOT NULL,
    raw_content       TEXT NOT NULL DEFAULT '',
    trust_level       SMALLINT NOT NULL,
    source_precedence SMALLINT NOT NULL DEFAULT 0,
    revokes_id        TEXT NOT NULL DEFAULT '',
    revoked_by        TEXT CHECK (revoked_by IS NULL OR revoked_by <> ''),
    captured_at       TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (tenant_id, id)
);

CREATE INDEX IF NOT EXISTS idx_memory_evidence_scope
    ON memory_evidence (tenant_id, space_id, captured_at DESC);

CREATE OR REPLACE FUNCTION memory_evidence_immutable() RETURNS trigger AS $$
BEGIN
    IF OLD.revoked_by IS NULL AND NEW.revoked_by IS NOT NULL
       AND OLD.source_uri = NEW.source_uri
       AND OLD.content_sha256 = NEW.content_sha256
       AND OLD.raw_content = NEW.raw_content
       AND OLD.trust_level = NEW.trust_level THEN
        RETURN NEW;
    END IF;
    RAISE EXCEPTION 'memory_evidence is immutable after insertion';
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_memory_evidence_immutable ON memory_evidence;
CREATE TRIGGER trg_memory_evidence_immutable
    BEFORE UPDATE ON memory_evidence
    FOR EACH ROW EXECUTE FUNCTION memory_evidence_immutable();

CREATE TABLE IF NOT EXISTS memory_claims (
    tenant_id          TEXT NOT NULL,
    id                 TEXT NOT NULL,
    space_id           TEXT NOT NULL DEFAULT '',
    agent_id           TEXT NOT NULL DEFAULT '',
    evidence_id        TEXT NOT NULL,
    evidence_hash      BYTEA NOT NULL,
    span_start         INTEGER NOT NULL,
    span_end           INTEGER NOT NULL,
    verbatim_quote     TEXT NOT NULL,
    subject_canonical  TEXT NOT NULL,
    predicate          TEXT NOT NULL,
    object_canonical   TEXT NOT NULL,
    natural_text       TEXT NOT NULL,
    trust_level        SMALLINT NOT NULL,
    source_precedence  SMALLINT NOT NULL DEFAULT 0,
    status             TEXT NOT NULL,
    valid_from         TIMESTAMPTZ NOT NULL,
    valid_until        TIMESTAMPTZ,
    ingested_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    superseded_by_id   TEXT NOT NULL DEFAULT '',
    conflict_group_id  TEXT NOT NULL DEFAULT '',
    cited_count        BIGINT NOT NULL DEFAULT 0,
    embedding          DOUBLE PRECISION[],
    search_vector      tsvector,
    PRIMARY KEY (tenant_id, id),
    FOREIGN KEY (tenant_id, evidence_id) REFERENCES memory_evidence (tenant_id, id) ON DELETE RESTRICT
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_memory_claims_active_triple
    ON memory_claims (tenant_id, space_id, subject_canonical, predicate, object_canonical)
    WHERE status = 'active' AND valid_until IS NULL;

CREATE INDEX IF NOT EXISTS idx_memory_claims_active_scope
    ON memory_claims (tenant_id, space_id, agent_id, trust_level DESC, cited_count DESC, valid_from DESC)
    WHERE status = 'active' AND valid_until IS NULL;

CREATE INDEX IF NOT EXISTS idx_memory_claims_lookup
    ON memory_claims (tenant_id, space_id, subject_canonical, predicate, status);

CREATE INDEX IF NOT EXISTS idx_memory_claims_bitemporal
    ON memory_claims (tenant_id, space_id, valid_from, valid_until, ingested_at);

CREATE INDEX IF NOT EXISTS idx_memory_claims_search
    ON memory_claims USING GIN (search_vector);

CREATE OR REPLACE FUNCTION memory_claims_update_search_vector() RETURNS trigger AS $$
BEGIN
    NEW.search_vector :=
        to_tsvector('simple', coalesce(NEW.subject_canonical, '')) ||
        to_tsvector('simple', coalesce(NEW.predicate, '')) ||
        to_tsvector('simple', coalesce(NEW.object_canonical, '')) ||
        to_tsvector('simple', coalesce(NEW.natural_text, '')) ||
        to_tsvector('simple', coalesce(NEW.verbatim_quote, ''));
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_memory_claims_search_vector ON memory_claims;
CREATE TRIGGER trg_memory_claims_search_vector
    BEFORE INSERT OR UPDATE ON memory_claims
    FOR EACH ROW EXECUTE FUNCTION memory_claims_update_search_vector();

CREATE TABLE IF NOT EXISTS memory_human_digest (
    tenant_id     TEXT NOT NULL,
    id            TEXT NOT NULL,
    space_id      TEXT NOT NULL DEFAULT '',
    kind          TEXT NOT NULL,
    target_id     TEXT NOT NULL,
    summary       TEXT NOT NULL,
    candidate_ids JSONB NOT NULL DEFAULT '[]',
    resolved      BOOLEAN NOT NULL DEFAULT FALSE,
    resolution    TEXT NOT NULL DEFAULT '',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tenant_id, id)
);

CREATE INDEX IF NOT EXISTS idx_memory_human_digest_pending
    ON memory_human_digest (tenant_id, space_id, resolved, created_at DESC);

-- Fail-closed tenant Row-Level Security policies on every epistemic table.
DO $$
DECLARE
    tbl TEXT;
BEGIN
    FOREACH tbl IN ARRAY ARRAY[
        'memory_evidence',
        'memory_claims',
        'memory_human_digest'
    ]
    LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', tbl);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', tbl);
        EXECUTE format('DROP POLICY IF EXISTS %I_tenant_isolation ON %I', tbl, tbl);
        EXECUTE format(
            'CREATE POLICY %I_tenant_isolation ON %I USING (tenant_id = NULLIF(current_setting(''app.current_organization'', true), '''')) WITH CHECK (tenant_id = NULLIF(current_setting(''app.current_organization'', true), ''''))',
            tbl, tbl
        );
    END LOOP;
END $$;
