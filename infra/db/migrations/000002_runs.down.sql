DROP INDEX IF EXISTS idx_run_leases_expiry;
DROP TABLE IF EXISTS run_leases;

DROP INDEX IF EXISTS idx_run_idempotency_run;
DROP TABLE IF EXISTS run_idempotency;

DROP INDEX IF EXISTS idx_run_checkpoints_latest;
DROP TABLE IF EXISTS run_checkpoints;

DROP TABLE IF EXISTS run_events;

DROP INDEX IF EXISTS idx_runs_tenant_created;
DROP INDEX IF EXISTS idx_runs_tenant_work;
DROP INDEX IF EXISTS idx_runs_tenant_status;
DROP TABLE IF EXISTS runs;
