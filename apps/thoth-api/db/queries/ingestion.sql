-- name: ListSources :many
SELECT id, address, provider, status,
       COALESCE(last_success, created_at) AS last_success,
       mode, ownership
FROM ingestion_sources
WHERE tenant_id = $1
ORDER BY created_at DESC;

-- name: ListAlerts :many
SELECT id, severity, title, description, source, created_at
FROM ingestion_alerts
WHERE tenant_id = $1
ORDER BY created_at DESC
LIMIT 20;

-- name: CountPendingTriage :one
SELECT COUNT(*) FROM events WHERE tenant_id = $1 AND status = 'pending';

-- name: CountEventsPerDay :one
SELECT COUNT(*) FROM events WHERE tenant_id = $1 AND recebido_em > NOW() - INTERVAL '24 hours';
