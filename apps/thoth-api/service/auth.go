package service

import (
	"context"
	"database/sql"
	"errors"

	"github.com/aleconstancio/thoth/go-libs/auth"
	"github.com/aleconstancio/thoth/go-libs/db"
	"github.com/aleconstancio/thoth/go-libs/util/idgen"
)

var ErrInvalidCredentials = errors.New("invalid credentials")

type AuthService struct {
	db        *sql.DB
	jwtSecret []byte
}

func NewAuthService(db *sql.DB, jwtSecret []byte) *AuthService {
	return &AuthService{
		db:        db,
		jwtSecret: jwtSecret,
	}
}

func (s *AuthService) Login(ctx context.Context, req LoginRequest) (*LoginResponse, error) {
	repo := db.NewAuthRepository(s.db)

	user, err := repo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrInvalidCredentials
	}

	if !auth.CheckPassword(req.Password, user.PasswordHash) {
		return nil, ErrInvalidCredentials
	}

	tenants, err := repo.ListTenantsForUser(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	if len(tenants) == 0 {
		return nil, errors.New("user has no tenant")
	}
	tenant := tenants[0]

	role, err := repo.UserInTenant(ctx, user.ID, tenant.ID)
	if err != nil {
		return nil, err
	}

	claims := auth.NewClaims(user.ID, tenant.ID, role)
	tokenString, err := auth.GenerateToken(claims, s.jwtSecret)
	if err != nil {
		return nil, err
	}

	sessionID := idgen.NewID()
	err = repo.CreateSession(ctx, sessionID, user.ID, tenant.ID, tokenString, claims.ExpiresAt.Time)
	if err != nil {
		return nil, err
	}

	return &LoginResponse{
		Token: tokenString,
		User: UserInfo{
			ID:    user.ID,
			Email: user.Email,
			Name:  user.Name,
			Role:  role,
		},
		Tenant: TenantInfo{
			ID:   tenant.ID,
			Name: tenant.Name,
			Slug: tenant.Slug,
		},
	}, nil
}

func (s *AuthService) RefreshToken(ctx context.Context, token string) (*LoginResponse, error) {
	repo := db.NewAuthRepository(s.db)

	session, err := repo.GetSessionByToken(ctx, token)
	if err != nil {
		return nil, err
	}
	if session == nil {
		return nil, errors.New("invalid or expired session")
	}

	role, err := repo.UserInTenant(ctx, session.UserID, session.TenantID)
	if err != nil {
		return nil, err
	}

	claims := auth.NewClaims(session.UserID, session.TenantID, role)
	tokenString, err := auth.GenerateToken(claims, s.jwtSecret)
	if err != nil {
		return nil, err
	}

	newSessionID := idgen.NewID()
	err = repo.CreateSession(ctx, newSessionID, session.UserID, session.TenantID, tokenString, claims.ExpiresAt.Time)
	if err != nil {
		return nil, err
	}

	_ = repo.DeleteSession(ctx, token)

	user, err := repo.GetUser(ctx, session.UserID)
	if err != nil {
		return nil, err
	}

	tenants, err := repo.ListTenantsForUser(ctx, session.UserID)
	if err != nil {
		return nil, err
	}

	var tenantInfo TenantInfo
	for _, t := range tenants {
		if t.ID == session.TenantID {
			tenantInfo = TenantInfo{ID: t.ID, Name: t.Name, Slug: t.Slug}
			break
		}
	}

	return &LoginResponse{
		Token: tokenString,
		User: UserInfo{
			ID:    user.ID,
			Email: user.Email,
			Name:  user.Name,
			Role:  role,
		},
		Tenant: tenantInfo,
	}, nil
}
