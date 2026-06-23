package video

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type Video struct {
	ID             string    `json:"id"`
	OrganizationID string    `json:"organizationId"`
	ProjectID      *string   `json:"projectId"`
	PostID         *string   `json:"postId"`
	Subject        string    `json:"subject"`
	Script         string    `json:"script"`
	Status         string    `json:"status"`
	Progress       int       `json:"progress"`
	OutputPath     string    `json:"outputPath"`
	Config         string    `json:"config"`
	Error          string    `json:"error"`
	AspectRatio    string    `json:"aspectRatio"`
	Voice          string    `json:"voice"`
	Language       string    `json:"language"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, orgID string, subject string, config string) (*Video, error) {
	var v Video
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO videos (organization_id, subject, config, status, created_at, updated_at)
		 VALUES ($1, $2, $3, 'PENDING', NOW(), NOW())
		 RETURNING id, created_at`,
		orgID, subject, config,
	).Scan(&v.ID, &v.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create video: %w", err)
	}
	v.OrganizationID = orgID
	v.Subject = subject
	v.Config = config
	v.Status = "PENDING"
	return &v, nil
}

func (r *Repository) Get(ctx context.Context, id string) (*Video, error) {
	var v Video
	err := r.db.QueryRowContext(ctx,
		`SELECT id, organization_id, project_id, post_id, subject, script, status, progress,
		        output_path, config, error, aspect_ratio, voice, language, created_at, updated_at
		 FROM videos WHERE id = $1 AND deleted_at IS NULL`, id,
	).Scan(&v.ID, &v.OrganizationID, &v.ProjectID, &v.PostID, &v.Subject, &v.Script,
		&v.Status, &v.Progress, &v.OutputPath, &v.Config, &v.Error,
		&v.AspectRatio, &v.Voice, &v.Language, &v.CreatedAt, &v.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("video not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get video: %w", err)
	}
	return &v, nil
}

func (r *Repository) List(ctx context.Context, orgID string) ([]Video, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, subject, status, progress, output_path, created_at
		 FROM videos WHERE organization_id = $1 AND deleted_at IS NULL ORDER BY created_at DESC`, orgID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to list videos: %w", err)
	}
	defer rows.Close()

	var videos []Video
	for rows.Next() {
		var v Video
		if err := rows.Scan(&v.ID, &v.Subject, &v.Status, &v.Progress, &v.OutputPath, &v.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan video: %w", err)
		}
		videos = append(videos, v)
	}
	return videos, rows.Err()
}

func (r *Repository) UpdateProgress(ctx context.Context, id string, status string, progress int, outputPath string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE videos SET status = $1, progress = $2, output_path = $3, updated_at = NOW() WHERE id = $4`,
		status, progress, outputPath, id,
	)
	return err
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE videos SET deleted_at = NOW(), updated_at = NOW() WHERE id = $1 AND deleted_at IS NULL`, id,
	)
	if err != nil {
		return fmt.Errorf("failed to delete video: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("video not found")
	}
	return nil
}
