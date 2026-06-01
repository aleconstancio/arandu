-- name: GetUserByEmail :one
SELECT id, email, password_hash, name FROM users WHERE email = $1;

-- name: GetUser :one
SELECT id, email, password_hash, name FROM users WHERE id = $1;

-- name: GetSessionByToken :one
SELECT user_id, tenant_id, expires_at FROM sessions WHERE token = $1 AND expires_at > NOW();

-- name: CreateSession :exec
INSERT INTO sessions (id, user_id, tenant_id, token, expires_at) VALUES ($1, $2, $3, $4, $5);

-- name: DeleteSession :exec
DELETE FROM sessions WHERE token = $1;

-- name: ListTenantsForUser :many
SELECT t.id, t.name, t.slug FROM tenants t JOIN user_tenants ut ON ut.tenant_id = t.id WHERE ut.user_id = $1 ORDER BY t.name;

-- name: UserInTenant :one
SELECT role FROM user_tenants WHERE user_id = $1 AND tenant_id = $2;
