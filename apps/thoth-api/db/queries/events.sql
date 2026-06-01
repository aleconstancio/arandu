-- name: ListEvents :many
SELECT id, assunto, remetente, recebido_em, teor, confianca,
       COALESCE(processo_sugerido, '') AS processo_sugerido
FROM events
WHERE tenant_id = $1 AND status = 'pending'
ORDER BY recebido_em DESC
LIMIT $2 OFFSET $3;

-- name: PromoteEvent :exec
UPDATE events SET status = 'promoted', cnj = $1, promoted_at = NOW()
WHERE id = $2 AND tenant_id = $3;
