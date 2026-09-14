package db

import (
	"context"
	"database/sql"
	"time"
)

// AuthRepository provides typed methods for the Thoth auth schema (organizations,
// users, user_organizations, sessions).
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

// Organization represents a row in the organizations table.
type Organization struct {
	ID        string
	Name      string
	Slug      string
	CreatedAt time.Time
}

// Session represents a row in the sessions table.
type Session struct {
	ID             string
	UserID         string
	OrganizationID string
	Token          string
	ExpiresAt      time.Time
	CreatedAt      time.Time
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

// CreateOrganization inserts a new organization.
func (r *AuthRepository) CreateOrganization(ctx context.Context, id, name, slug string) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO organizations (id, name, slug) VALUES ($1, $2, $3)`,
		id, name, slug,
	)
	return err
}

// GetOrganizationBySlug looks up a organization by its slug.
func (r *AuthRepository) GetOrganizationBySlug(ctx context.Context, slug string) (*Organization, error) {
	t := &Organization{}
	err := r.db.QueryRowContext(ctx,
		`SELECT id, name, slug, created_at FROM organizations WHERE slug = $1`,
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

// AddUserToOrganization adds a user to a organization with a role.
func (r *AuthRepository) AddUserToOrganization(ctx context.Context, userID, organizationID, role string) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO user_organizations (user_id, organization_id, role) VALUES ($1, $2, $3)`,
		userID, organizationID, role,
	)
	return err
}

// UserInOrganization returns the user's role in a organization, or empty string if not a member.
func (r *AuthRepository) UserInOrganization(ctx context.Context, userID, organizationID string) (string, error) {
	var role string
	err := r.db.QueryRowContext(ctx,
		`SELECT role FROM user_organizations WHERE user_id = $1 AND organization_id = $2`,
		userID, organizationID,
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
func (r *AuthRepository) CreateSession(ctx context.Context, id, userID, organizationID, token string, expiresAt time.Time) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO sessions (id, user_id, organization_id, token, expires_at) VALUES ($1, $2, $3, $4, $5)`,
		id, userID, organizationID, token, expiresAt,
	)
	return err
}

// GetSessionByToken looks up a session by token. Returns nil if not found
// or expired.
func (r *AuthRepository) GetSessionByToken(ctx context.Context, token string) (*Session, error) {
	s := &Session{}
	err := r.db.QueryRowContext(ctx,
		`SELECT id, user_id, organization_id, token, expires_at, created_at FROM sessions WHERE token = $1 AND expires_at > NOW()`,
		token,
	).Scan(&s.ID, &s.UserID, &s.OrganizationID, &s.Token, &s.ExpiresAt, &s.CreatedAt)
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

// ListOrganizationsForUser returns all organizations a user belongs to.
func (r *AuthRepository) ListOrganizationsForUser(ctx context.Context, userID string) ([]Organization, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT t.id, t.name, t.slug, t.created_at FROM organizations t
		 JOIN user_organizations ut ON ut.organization_id = t.id
		 WHERE ut.user_id = $1 ORDER BY t.name`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var organizations []Organization
	for rows.Next() {
		var t Organization
		if err := rows.Scan(&t.ID, &t.Name, &t.Slug, &t.CreatedAt); err != nil {
			return nil, err
		}
		organizations = append(organizations, t)
	}
	return organizations, rows.Err()
}

func (r *AuthRepository) CleanupExpiredSessions(ctx context.Context) (int64, error) {
	result, err := r.db.ExecContext(ctx, "DELETE FROM sessions WHERE expires_at < NOW()")
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
