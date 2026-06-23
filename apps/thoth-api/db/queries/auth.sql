-- name: GetUserByEmail :one
SELECT id, email, password_hash, name FROM users WHERE email = $1;

-- name: GetUser :one
SELECT id, email, password_hash, name FROM users WHERE id = $1;

-- name: GetSessionByToken :one
SELECT user_id, organization_id, expires_at FROM sessions WHERE token = $1 AND expires_at > NOW();

-- name: CreateSession :exec
INSERT INTO sessions (id, user_id, organization_id, token, expires_at) VALUES ($1, $2, $3, $4, $5);

-- name: DeleteSession :exec
DELETE FROM sessions WHERE token = $1;

-- name: ListOrganizationsForUser :many
SELECT t.id, t.name, t.slug FROM organizations t JOIN user_organizations ut ON ut.organization_id = t.id WHERE ut.user_id = $1 ORDER BY t.name;

-- name: UserInOrganization :one
SELECT role FROM user_organizations WHERE user_id = $1 AND organization_id = $2;
