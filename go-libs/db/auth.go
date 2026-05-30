package db

import (
	"context"
	"database/sql"
	"time"
)

// AuthRepository provides typed methods for the Thoth auth schema (tenants,
// users, user_tenants, sessions).
type AuthRepository struct {
	db *sql.DB
}

// NewAuthRepository creates a repository backed by the given database connection.
func NewAuthRepository(db *sql.DB) *AuthRepository {
	return &AuthRepository{db: db}
}

// User represents a row in the users table.
type User struct {
	ID           string
	Email        string
	PasswordHash string
	Name         string
	IsActive     bool
	CreatedAt    time.Time
}

// Tenant represents a row in the tenants table.
type Tenant struct {
	ID        string
	Name      string
	Slug      string
	CreatedAt time.Time
}

// Session represents a row in the sessions table.
type Session struct {
	ID        string
	UserID    string
	TenantID  string
	Token     string
	ExpiresAt time.Time
	CreatedAt time.Time
}

// CreateUser inserts a new user.
func (r *AuthRepository) CreateUser(ctx context.Context, id, email, passwordHash, name string) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO users (id, email, password_hash, name) VALUES ($1, $2, $3, $4)`,
		id, email, passwordHash, name,
	)
	return err
}

// GetUserByEmail looks up a user by email. Returns nil if not found.
func (r *AuthRepository) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	u := &User{}
	err := r.db.QueryRowContext(ctx,
		`SELECT id, email, password_hash, name, is_active, created_at FROM users WHERE email = $1`,
		email,
	).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Name, &u.IsActive, &u.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return u, nil
}

// GetUser looks up a user by ID.
func (r *AuthRepository) GetUser(ctx context.Context, id string) (*User, error) {
	u := &User{}
	err := r.db.QueryRowContext(ctx,
		`SELECT id, email, password_hash, name, is_active, created_at FROM users WHERE id = $1`,
		id,
	).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Name, &u.IsActive, &u.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return u, nil
}

// CreateTenant inserts a new tenant.
func (r *AuthRepository) CreateTenant(ctx context.Context, id, name, slug string) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO tenants (id, name, slug) VALUES ($1, $2, $3)`,
		id, name, slug,
	)
	return err
}

// GetTenantBySlug looks up a tenant by its slug.
func (r *AuthRepository) GetTenantBySlug(ctx context.Context, slug string) (*Tenant, error) {
	t := &Tenant{}
	err := r.db.QueryRowContext(ctx,
		`SELECT id, name, slug, created_at FROM tenants WHERE slug = $1`,
		slug,
	).Scan(&t.ID, &t.Name, &t.Slug, &t.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return t, nil
}

// AddUserToTenant adds a user to a tenant with a role.
func (r *AuthRepository) AddUserToTenant(ctx context.Context, userID, tenantID, role string) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO user_tenants (user_id, tenant_id, role) VALUES ($1, $2, $3)`,
		userID, tenantID, role,
	)
	return err
}

// UserInTenant returns the user's role in a tenant, or empty string if not a member.
func (r *AuthRepository) UserInTenant(ctx context.Context, userID, tenantID string) (string, error) {
	var role string
	err := r.db.QueryRowContext(ctx,
		`SELECT role FROM user_tenants WHERE user_id = $1 AND tenant_id = $2`,
		userID, tenantID,
	).Scan(&role)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return role, nil
}

// CreateSession inserts a new session.
func (r *AuthRepository) CreateSession(ctx context.Context, id, userID, tenantID, token string, expiresAt time.Time) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO sessions (id, user_id, tenant_id, token, expires_at) VALUES ($1, $2, $3, $4, $5)`,
		id, userID, tenantID, token, expiresAt,
	)
	return err
}

// GetSessionByToken looks up a session by token. Returns nil if not found
// or expired.
func (r *AuthRepository) GetSessionByToken(ctx context.Context, token string) (*Session, error) {
	s := &Session{}
	err := r.db.QueryRowContext(ctx,
		`SELECT id, user_id, tenant_id, token, expires_at, created_at FROM sessions WHERE token = $1 AND expires_at > NOW()`,
		token,
	).Scan(&s.ID, &s.UserID, &s.TenantID, &s.Token, &s.ExpiresAt, &s.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return s, nil
}

// DeleteSession removes a session (logout).
func (r *AuthRepository) DeleteSession(ctx context.Context, token string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM sessions WHERE token = $1`, token)
	return err
}

// ListTenantsForUser returns all tenants a user belongs to.
func (r *AuthRepository) ListTenantsForUser(ctx context.Context, userID string) ([]Tenant, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT t.id, t.name, t.slug, t.created_at FROM tenants t
		 JOIN user_tenants ut ON ut.tenant_id = t.id
		 WHERE ut.user_id = $1 ORDER BY t.name`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tenants []Tenant
	for rows.Next() {
		var t Tenant
		if err := rows.Scan(&t.ID, &t.Name, &t.Slug, &t.CreatedAt); err != nil {
			return nil, err
		}
		tenants = append(tenants, t)
	}
	return tenants, rows.Err()
}

func (r *AuthRepository) CleanupExpiredSessions(ctx context.Context) (int64, error) {
	result, err := r.db.ExecContext(ctx, "DELETE FROM sessions WHERE expires_at < NOW()")
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
