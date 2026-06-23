package service

import (
	"context"
	"errors"

	"github.com/aleconstancio/talos/apps/talos-api/repository"
	"github.com/aleconstancio/talos/infra/auth"
	"github.com/aleconstancio/talos/util/idgen"
)

var ErrInvalidCredentials = errors.New("invalid credentials")

type AuthService struct {
	repo      repository.AuthRepository
	jwtSecret []byte
}

func NewAuthService(repo repository.AuthRepository, jwtSecret []byte) *AuthService {
	return &AuthService{
		repo:      repo,
		jwtSecret: jwtSecret,
	}
}

func (s *AuthService) Login(ctx context.Context, req LoginRequest) (*LoginResponse, error) {
	user, err := s.repo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrInvalidCredentials
	}

	if !auth.CheckPassword(req.Password, user.PasswordHash) {
		return nil, ErrInvalidCredentials
	}

	organizations, err := s.repo.ListOrganizationsForUser(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	if len(organizations) == 0 {
		return nil, errors.New("user has no organization")
	}
	organization := organizations[0]

	role, err := s.repo.UserInOrganization(ctx, user.ID, organization.ID)
	if err != nil {
		return nil, err
	}

	claims := auth.NewClaims(user.ID, organization.ID, role)
	tokenString, err := auth.GenerateToken(claims, s.jwtSecret)
	if err != nil {
		return nil, err
	}

	sessionID := idgen.NewID()
	err = s.repo.CreateSession(ctx, sessionID, user.ID, organization.ID, tokenString, claims.ExpiresAt.Time)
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
		Organization: OrganizationInfo{
			ID:   organization.ID,
			Name: organization.Name,
			Slug: organization.Slug,
		},
	}, nil
}

func (s *AuthService) RefreshToken(ctx context.Context, token string) (*LoginResponse, error) {
	session, err := s.repo.GetSessionByToken(ctx, token)
	if err != nil {
		return nil, err
	}
	if session == nil {
		return nil, errors.New("invalid or expired session")
	}

	role, err := s.repo.UserInOrganization(ctx, session.UserID, session.OrganizationID)
	if err != nil {
		return nil, err
	}

	claims := auth.NewClaims(session.UserID, session.OrganizationID, role)
	tokenString, err := auth.GenerateToken(claims, s.jwtSecret)
	if err != nil {
		return nil, err
	}

	newSessionID := idgen.NewID()
	err = s.repo.CreateSession(ctx, newSessionID, session.UserID, session.OrganizationID, tokenString, claims.ExpiresAt.Time)
	if err != nil {
		return nil, err
	}

	_ = s.repo.DeleteSession(ctx, token)

	user, err := s.repo.GetUser(ctx, session.UserID)
	if err != nil {
		return nil, err
	}

	organizations, err := s.repo.ListOrganizationsForUser(ctx, session.UserID)
	if err != nil {
		return nil, err
	}

	var organizationInfo OrganizationInfo
	for _, t := range organizations {
		if t.ID == session.OrganizationID {
			organizationInfo = OrganizationInfo{ID: t.ID, Name: t.Name, Slug: t.Slug}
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
		Organization: organizationInfo,
	}, nil
}

func (s *AuthService) Logout(ctx context.Context, token string) error {
	return s.repo.DeleteSession(ctx, token)
}
