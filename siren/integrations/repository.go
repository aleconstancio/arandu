package integrations

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/aleconstancio/talos/util/idgen"
)

type Integration struct {
	ID                 string     `json:"id"`
	OrganizationID     string     `json:"organizationId"`
	ProjectID          *string    `json:"projectId"`
	ProviderIdentifier string     `json:"providerIdentifier"`
	AccessToken        string     `json:"accessToken,omitempty"`
	RefreshToken       string     `json:"refreshToken,omitempty"`
	TokenExpires       *time.Time `json:"tokenExpires,omitempty"`
	Settings           string     `json:"settings"`
	PostingTimes       string     `json:"postingTimes"`
	Nickname           string     `json:"nickname"`
	IsDisabled         bool       `json:"isDisabled"`
	CreatedAt          time.Time  `json:"createdAt"`
	UpdatedAt          time.Time  `json:"updatedAt"`
}

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) List(ctx context.Context, orgID string) ([]Integration, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, organization_id, project_id, provider_identifier, nickname, is_disabled,
		        settings, posting_times, created_at, updated_at
		 FROM integrations WHERE organization_id = $1 AND deleted_at IS NULL ORDER BY created_at DESC`, orgID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to list integrations: %w", err)
	}
	defer rows.Close()

	var integrations []Integration
	for rows.Next() {
		var i Integration
		if err := rows.Scan(&i.ID, &i.OrganizationID, &i.ProjectID, &i.ProviderIdentifier,
			&i.Nickname, &i.IsDisabled, &i.Settings, &i.PostingTimes,
			&i.CreatedAt, &i.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan integration: %w", err)
		}
		integrations = append(integrations, i)
	}
	return integrations, rows.Err()
}

func (r *Repository) Get(ctx context.Context, id string) (*Integration, error) {
	var i Integration
	err := r.db.QueryRowContext(ctx,
		`SELECT id, organization_id, project_id, provider_identifier, nickname, is_disabled,
		        settings, posting_times, created_at, updated_at
		 FROM integrations WHERE id = $1 AND deleted_at IS NULL`, id,
	).Scan(&i.ID, &i.OrganizationID, &i.ProjectID, &i.ProviderIdentifier,
		&i.Nickname, &i.IsDisabled, &i.Settings, &i.PostingTimes,
		&i.CreatedAt, &i.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("integration not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get integration: %w", err)
	}
	return &i, nil
}

func (r *Repository) GetWithTokens(ctx context.Context, id string) (*Integration, error) {
	var i Integration
	err := r.db.QueryRowContext(ctx,
		`SELECT id, organization_id, project_id, provider_identifier, access_token, refresh_token,
		        token_expires, nickname, is_disabled, settings, posting_times, created_at, updated_at
		 FROM integrations WHERE id = $1 AND deleted_at IS NULL`, id,
	).Scan(&i.ID, &i.OrganizationID, &i.ProjectID, &i.ProviderIdentifier,
		&i.AccessToken, &i.RefreshToken, &i.TokenExpires,
		&i.Nickname, &i.IsDisabled, &i.Settings, &i.PostingTimes,
		&i.CreatedAt, &i.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("integration not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get integration: %w", err)
	}
	return &i, nil
}

func (r *Repository) Create(ctx context.Context, orgID, provider, accessToken, refreshToken string, expiresAt *time.Time) (*Integration, error) {
	id := idgen.NewID()
	now := time.Now()

	_, err := r.db.ExecContext(ctx,
		`INSERT INTO integrations (id, organization_id, provider_identifier, access_token, refresh_token, token_expires, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		id, orgID, provider, accessToken, refreshToken, expiresAt, now, now,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create integration: %w", err)
	}

	return r.Get(ctx, id)
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE integrations SET deleted_at = NOW(), updated_at = NOW() WHERE id = $1 AND deleted_at IS NULL`, id)
	if err != nil {
		return fmt.Errorf("failed to delete integration: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("integration not found")
	}
	return nil
}

func (r *Repository) Enable(ctx context.Context, id string) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE integrations SET is_disabled = false, updated_at = NOW() WHERE id = $1 AND deleted_at IS NULL`, id)
	if err != nil {
		return fmt.Errorf("failed to enable integration: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("integration not found")
	}
	return nil
}

func (r *Repository) Disable(ctx context.Context, id string) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE integrations SET is_disabled = true, updated_at = NOW() WHERE id = $1 AND deleted_at IS NULL`, id)
	if err != nil {
		return fmt.Errorf("failed to disable integration: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("integration not found")
	}
	return nil
}

func (r *Repository) UpdateSettings(ctx context.Context, id, settings string) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE integrations SET settings = $1, updated_at = NOW() WHERE id = $2 AND deleted_at IS NULL`, settings, id)
	if err != nil {
		return fmt.Errorf("failed to update integration settings: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("integration not found")
	}
	return nil
}

func (r *Repository) UpdatePostingTimes(ctx context.Context, id, postingTimes string) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE integrations SET posting_times = $1, updated_at = NOW() WHERE id = $2 AND deleted_at IS NULL`, postingTimes, id)
	if err != nil {
		return fmt.Errorf("failed to update posting times: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("integration not found")
	}
	return nil
}

func (r *Repository) UpdateNickname(ctx context.Context, id, nickname string) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE integrations SET nickname = $1, updated_at = NOW() WHERE id = $2 AND deleted_at IS NULL`, nickname, id)
	if err != nil {
		return fmt.Errorf("failed to update integration nickname: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("integration not found")
	}
	return nil
}

func (r *Repository) UpdateProject(ctx context.Context, id string, projectID *string) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE integrations SET project_id = $1, updated_at = NOW() WHERE id = $2 AND deleted_at IS NULL`, projectID, id)
	if err != nil {
		return fmt.Errorf("failed to update integration project: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("integration not found")
	}
	return nil
}
