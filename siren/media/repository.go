package media

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/aleconstancio/thoth/util/idgen"
)

type Media struct {
	ID             string    `json:"id"`
	OrganizationID string    `json:"organizationId"`
	ProjectID      *string   `json:"projectId"`
	UserID         *string   `json:"userId"`
	URL            string    `json:"url"`
	FileName       string    `json:"fileName"`
	MimeType       string    `json:"mimeType"`
	Size           int       `json:"size"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) List(ctx context.Context, orgID string) ([]Media, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, organization_id, project_id, user_id, url, file_name, mime_type, size, created_at, updated_at
		 FROM media WHERE organization_id = $1 AND deleted_at IS NULL ORDER BY created_at DESC`, orgID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to list media: %w", err)
	}
	defer rows.Close()

	var items []Media
	for rows.Next() {
		var m Media
		if err := rows.Scan(&m.ID, &m.OrganizationID, &m.ProjectID, &m.UserID,
			&m.URL, &m.FileName, &m.MimeType, &m.Size, &m.CreatedAt, &m.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan media: %w", err)
		}
		items = append(items, m)
	}
	return items, rows.Err()
}

func (r *Repository) Create(ctx context.Context, orgID, url, fileName, mimeType string, size int) (*Media, error) {
	id := idgen.NewID()
	now := time.Now()

	_, err := r.db.ExecContext(ctx,
		`INSERT INTO media (id, organization_id, url, file_name, mime_type, size, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		id, orgID, url, fileName, mimeType, size, now, now,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create media: %w", err)
	}

	return r.Get(ctx, id)
}

func (r *Repository) Get(ctx context.Context, id string) (*Media, error) {
	var m Media
	err := r.db.QueryRowContext(ctx,
		`SELECT id, organization_id, project_id, user_id, url, file_name, mime_type, size, created_at, updated_at
		 FROM media WHERE id = $1 AND deleted_at IS NULL`, id,
	).Scan(&m.ID, &m.OrganizationID, &m.ProjectID, &m.UserID,
		&m.URL, &m.FileName, &m.MimeType, &m.Size, &m.CreatedAt, &m.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("media not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get media: %w", err)
	}
	return &m, nil
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE media SET deleted_at = NOW(), updated_at = NOW() WHERE id = $1 AND deleted_at IS NULL`, id)
	if err != nil {
		return fmt.Errorf("failed to delete media: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("media not found")
	}
	return nil
}
