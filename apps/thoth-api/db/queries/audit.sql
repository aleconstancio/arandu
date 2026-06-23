-- name: ListAuditLogs :many
SELECT id, processo, action, detail, operator, integrity, status, created_at
FROM audit_logs
WHERE organization_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;
