CREATE TABLE IF NOT EXISTS runs (
    tenant_id     TEXT NOT NULL,
    id            TEXT NOT NULL,
    work_id       TEXT NOT NULL DEFAULT '',
    kind          TEXT NOT NULL DEFAULT '',
    status        TEXT NOT NULL,
    input         JSON,
    state         JSON,
    checkpoint_id TEXT NOT NULL DEFAULT '',
    attempts      INTEGER NOT NULL DEFAULT 0,
    max_attempts  INTEGER NOT NULL DEFAULT 0,
    cost_cents    BIGINT NOT NULL DEFAULT 0,
    created_at    TIMESTAMPTZ NOT NULL,
    updated_at    TIMESTAMPTZ NOT NULL,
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
    payload    JSON,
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
    state              JSON,
    artifact_revisions JSON,
    saved_seq          BIGSERIAL,
    created_at         TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (tenant_id, id),
    FOREIGN KEY (tenant_id, run_id) REFERENCES runs (tenant_id, id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_run_checkpoints_latest
    ON run_checkpoints (tenant_id, run_id, saved_seq DESC);

CREATE TABLE IF NOT EXISTS run_idempotency (
    tenant_id       TEXT NOT NULL,
    idempotency_key TEXT NOT NULL,
    run_id          TEXT NOT NULL,
    fingerprint     TEXT NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (tenant_id, idempotency_key),
    FOREIGN KEY (tenant_id, run_id) REFERENCES runs (tenant_id, id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_run_idempotency_run ON run_idempotency (tenant_id, run_id);

CREATE TABLE IF NOT EXISTS run_leases (
    tenant_id  TEXT NOT NULL,
    run_id     TEXT NOT NULL,
    owner      TEXT NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (tenant_id, run_id),
    FOREIGN KEY (tenant_id, run_id) REFERENCES runs (tenant_id, id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_run_leases_expiry ON run_leases (expires_at);
