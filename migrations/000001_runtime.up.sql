-- Arandu Runtime Schema (durable runs, events, checkpoints, idempotency, leases, approvals, outbox)

CREATE OR REPLACE FUNCTION current_org_id() RETURNS TEXT AS $$
    SELECT NULLIF(current_setting('app.current_organization', true), '');
$$ LANGUAGE SQL STABLE;

CREATE TABLE IF NOT EXISTS runs (
    tenant_id                 TEXT NOT NULL CHECK (tenant_id <> ''),
    id                        TEXT NOT NULL,
    work_id                   TEXT NOT NULL DEFAULT '',
    kind                      TEXT NOT NULL DEFAULT '',
    status                    TEXT NOT NULL,
    input                     JSONB,
    state                     JSONB,
    state_version             BIGINT NOT NULL DEFAULT 0,
    checkpoint_id             TEXT NOT NULL DEFAULT '',
    parent_run_id             TEXT NOT NULL DEFAULT '',
    forked_from_checkpoint_id TEXT NOT NULL DEFAULT '',
    attempts                  INTEGER NOT NULL DEFAULT 0,
    max_attempts              INTEGER NOT NULL DEFAULT 0,
    cost_cents                BIGINT NOT NULL DEFAULT 0,
    cost_micro_cents          BIGINT NOT NULL DEFAULT 0,
    created_at                TIMESTAMPTZ NOT NULL,
    updated_at                TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (tenant_id, id)
);

CREATE INDEX IF NOT EXISTS idx_runs_tenant_status ON runs (tenant_id, status);
CREATE INDEX IF NOT EXISTS idx_runs_tenant_work ON runs (tenant_id, work_id);
CREATE INDEX IF NOT EXISTS idx_runs_tenant_created ON runs (tenant_id, created_at, id);

CREATE TABLE IF NOT EXISTS run_events (
    tenant_id  TEXT NOT NULL,
    run_id     TEXT NOT NULL,
    sequence   BIGINT NOT NULL,
    id         TEXT NOT NULL,
    type       TEXT NOT NULL,
    payload    JSONB,
    created_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (tenant_id, run_id, sequence),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, run_id) REFERENCES runs (tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS run_checkpoints (
    tenant_id          TEXT NOT NULL,
    id                 TEXT NOT NULL,
    run_id             TEXT NOT NULL,
    snapshot_id        TEXT NOT NULL DEFAULT '',
    sequence           BIGINT NOT NULL,
    state              JSONB,
    artifact_revisions JSONB,
    saved_seq          BIGSERIAL,
    created_at         TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (tenant_id, id),
    FOREIGN KEY (tenant_id, run_id) REFERENCES runs (tenant_id, id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_run_checkpoints_latest ON run_checkpoints (tenant_id, run_id, saved_seq DESC);

CREATE TABLE IF NOT EXISTS run_idempotency (
    tenant_id       TEXT NOT NULL,
    idempotency_key TEXT NOT NULL,
    run_id          TEXT NOT NULL,
    fingerprint     TEXT NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (tenant_id, idempotency_key),
    FOREIGN KEY (tenant_id, run_id) REFERENCES runs (tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS run_leases (
    tenant_id  TEXT NOT NULL,
    run_id     TEXT NOT NULL,
    owner      TEXT NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (tenant_id, run_id),
    FOREIGN KEY (tenant_id, run_id) REFERENCES runs (tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS run_approvals (
    tenant_id  TEXT NOT NULL,
    id         TEXT NOT NULL,
    run_id     TEXT NOT NULL,
    call_id    TEXT NOT NULL,
    tool_name  TEXT NOT NULL,
    arguments  JSONB,
    reason     TEXT NOT NULL DEFAULT '',
    status     TEXT NOT NULL,
    decided_by TEXT NOT NULL DEFAULT '',
    note       TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL,
    decided_at TIMESTAMPTZ,
    PRIMARY KEY (tenant_id, id),
    FOREIGN KEY (tenant_id, run_id) REFERENCES runs (tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS outbox_events (
    id           TEXT PRIMARY KEY,
    tenant_id    TEXT NOT NULL,
    event_type   TEXT NOT NULL,
    payload      JSONB NOT NULL,
    metadata     JSONB,
    locked_until TIMESTAMPTZ,
    processed_at TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_outbox_pending ON outbox_events (processed_at, locked_until, created_at);

CREATE TABLE IF NOT EXISTS run_artifacts (
    tenant_id      TEXT NOT NULL,
    id             TEXT NOT NULL,
    run_id         TEXT NOT NULL,
    name           TEXT NOT NULL,
    media_type     TEXT NOT NULL DEFAULT 'text/plain',
    version        INTEGER NOT NULL DEFAULT 1,
    content_sha256 TEXT NOT NULL,
    size_bytes     BIGINT NOT NULL DEFAULT 0,
    body           BYTEA,
    uri            TEXT NOT NULL DEFAULT '',
    trust_level    SMALLINT NOT NULL,
    status         TEXT NOT NULL DEFAULT 'draft',
    source_ids     JSONB NOT NULL DEFAULT '[]',
    created_by     TEXT NOT NULL DEFAULT '',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tenant_id, id),
    UNIQUE (tenant_id, run_id, name, version),
    FOREIGN KEY (tenant_id, run_id) REFERENCES runs (tenant_id, id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_run_artifacts_run ON run_artifacts (tenant_id, run_id, name, version DESC);

-- Fail-closed tenant Row-Level Security on every runtime table.
DO $$
DECLARE
    tbl TEXT;
BEGIN
    FOREACH tbl IN ARRAY ARRAY[
        'runs',
        'run_events',
        'run_checkpoints',
        'run_idempotency',
        'run_leases',
        'run_approvals',
        'outbox_events',
        'run_artifacts'
    ]
    LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', tbl);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', tbl);
        EXECUTE format('DROP POLICY IF EXISTS %I_tenant_isolation ON %I', tbl, tbl);
        EXECUTE format(
            'CREATE POLICY %I_tenant_isolation ON %I USING (tenant_id = current_org_id()) WITH CHECK (tenant_id = current_org_id())',
            tbl, tbl
        );
    END LOOP;
END $$;
