-- name: ListDossiers :many
SELECT id, processo_id, modo_sincronizacao, origem,
       status_contexto, status_sync, updated_at
FROM dossiers
WHERE organization_id = $1
ORDER BY updated_at DESC
LIMIT $2 OFFSET $3;
