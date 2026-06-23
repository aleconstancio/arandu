package posts

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/aleconstancio/thoth/infra/db"
	"github.com/aleconstancio/thoth/util/idgen"
)

type Post struct {
	ID             string         `json:"id"`
	OrganizationID string         `json:"organizationId"`
	IntegrationID  *string        `json:"integrationId"`
	ProjectID      *string        `json:"projectId"`
	Content        string         `json:"content"`
	Title          string         `json:"title"`
	Description    string         `json:"description"`
	Settings       string         `json:"settings"`
	Image          string         `json:"image"`
	State          string         `json:"state"`
	Group          string         `json:"group"`
	PublishDate    time.Time      `json:"publishDate"`
	Delay          int            `json:"delay"`
	CreatedAt      time.Time      `json:"createdAt"`
	UpdatedAt      time.Time      `json:"updatedAt"`
}

type CreatePostRequest struct {
	Content       string     `json:"content"`
	Title         *string    `json:"title"`
	Description   *string    `json:"description"`
	IntegrationID *string    `json:"integrationId"`
	ProjectID     *string    `json:"projectId"`
	PublishDate   *time.Time `json:"publishDate"`
	Image         *string    `json:"image"`
	Settings      *string    `json:"settings"`
	Group         *string    `json:"group"`
	Delay         *int       `json:"delay"`
}

type UpdatePostRequest struct {
	Content       *string    `json:"content"`
	Title         *string    `json:"title"`
	Description   *string    `json:"description"`
	IntegrationID *string    `json:"integrationId"`
	ProjectID     *string    `json:"projectId"`
	PublishDate   *time.Time `json:"publishDate"`
	Image         *string    `json:"image"`
	Settings      *string    `json:"settings"`
	State         *string    `json:"state"`
	Delay         *int       `json:"delay"`
}

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, orgID string, req CreatePostRequest) (*Post, error) {
	if len(req.Content) > 10000 {
		return nil, fmt.Errorf("content exceeds maximum length of 10000 characters")
	}

	group := ""
	if req.Group != nil {
		group = *req.Group
	}
	if group == "" {
		group = idgen.NewID()
	}

	title := ""
	if req.Title != nil {
		title = *req.Title
	}
	description := ""
	if req.Description != nil {
		description = *req.Description
	}
	settings := "{}"
	if req.Settings != nil {
		settings = *req.Settings
	}
	image := ""
	if req.Image != nil {
		image = *req.Image
	}
	delay := 0
	if req.Delay != nil {
		delay = *req.Delay
	}

	publishDate := time.Now()
	if req.PublishDate != nil {
		publishDate = *req.PublishDate
	}

	id := idgen.NewID()
	now := time.Now()

	_, err := r.db.ExecContext(ctx,
		`INSERT INTO posts (id, organization_id, integration_id, project_id, content, title, description, settings, image, state, "group", publish_date, delay, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)`,
		id, orgID, req.IntegrationID, req.ProjectID, req.Content,
		title, description, settings, image, "QUEUE", group,
		publishDate, delay, now, now,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create post: %w", err)
	}

	if publishDate.After(time.Now()) {
		eventType := "post.publish"
		if err := db.ScheduleEvent(ctx, r.db, eventType, map[string]any{
			"postId": id,
			"orgId":  orgID,
		}, nil, publishDate); err != nil {
			return nil, fmt.Errorf("failed to schedule post: %w", err)
		}
	}

	return r.Get(ctx, id)
}

func (r *Repository) List(ctx context.Context, orgID string, startDate, endDate *time.Time) ([]Post, error) {
	query := `SELECT id, organization_id, integration_id, project_id, content, title, description, settings, image, state, "group", publish_date, delay, created_at, updated_at
		 FROM posts WHERE organization_id = $1 AND deleted_at IS NULL`
	args := []any{orgID}
	argIdx := 2

	if startDate != nil {
		query += fmt.Sprintf(` AND publish_date >= $%d`, argIdx)
		args = append(args, *startDate)
		argIdx++
	}
	if endDate != nil {
		query += fmt.Sprintf(` AND publish_date <= $%d`, argIdx)
		args = append(args, *endDate)
		argIdx++
	}

	query += ` ORDER BY publish_date DESC`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list posts: %w", err)
	}
	defer rows.Close()

	var posts []Post
	for rows.Next() {
		var p Post
		if err := rows.Scan(&p.ID, &p.OrganizationID, &p.IntegrationID, &p.ProjectID,
			&p.Content, &p.Title, &p.Description, &p.Settings, &p.Image,
			&p.State, &p.Group, &p.PublishDate, &p.Delay,
			&p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan post: %w", err)
		}
		posts = append(posts, p)
	}
	return posts, rows.Err()
}

func (r *Repository) Get(ctx context.Context, id string) (*Post, error) {
	var p Post
	err := r.db.QueryRowContext(ctx,
		`SELECT id, organization_id, integration_id, project_id, content, title, description, settings, image, state, "group", publish_date, delay, created_at, updated_at
		 FROM posts WHERE id = $1 AND deleted_at IS NULL`, id,
	).Scan(&p.ID, &p.OrganizationID, &p.IntegrationID, &p.ProjectID,
		&p.Content, &p.Title, &p.Description, &p.Settings, &p.Image,
		&p.State, &p.Group, &p.PublishDate, &p.Delay,
		&p.CreatedAt, &p.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("post not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get post: %w", err)
	}
	return &p, nil
}

func (r *Repository) Update(ctx context.Context, id string, req UpdatePostRequest) error {
	sets := []string{}
	args := []any{}
	argIdx := 1

	if req.Content != nil {
		sets = append(sets, fmt.Sprintf(`content = $%d`, argIdx))
		args = append(args, *req.Content)
		argIdx++
	}
	if req.Title != nil {
		sets = append(sets, fmt.Sprintf(`title = $%d`, argIdx))
		args = append(args, *req.Title)
		argIdx++
	}
	if req.Description != nil {
		sets = append(sets, fmt.Sprintf(`description = $%d`, argIdx))
		args = append(args, *req.Description)
		argIdx++
	}
	if req.IntegrationID != nil {
		sets = append(sets, fmt.Sprintf(`integration_id = $%d`, argIdx))
		args = append(args, *req.IntegrationID)
		argIdx++
	}
	if req.ProjectID != nil {
		sets = append(sets, fmt.Sprintf(`project_id = $%d`, argIdx))
		args = append(args, *req.ProjectID)
		argIdx++
	}
	if req.PublishDate != nil {
		sets = append(sets, fmt.Sprintf(`publish_date = $%d`, argIdx))
		args = append(args, *req.PublishDate)
		argIdx++
	}
	if req.Image != nil {
		sets = append(sets, fmt.Sprintf(`image = $%d`, argIdx))
		args = append(args, *req.Image)
		argIdx++
	}
	if req.Settings != nil {
		sets = append(sets, fmt.Sprintf(`settings = $%d`, argIdx))
		args = append(args, *req.Settings)
		argIdx++
	}
	if req.State != nil {
		sets = append(sets, fmt.Sprintf(`state = $%d`, argIdx))
		args = append(args, *req.State)
		argIdx++
	}
	if req.Delay != nil {
		sets = append(sets, fmt.Sprintf(`delay = $%d`, argIdx))
		args = append(args, *req.Delay)
		argIdx++
	}

	if len(sets) == 0 {
		return nil
	}

	sets = append(sets, fmt.Sprintf(`updated_at = $%d`, argIdx))
	args = append(args, time.Now())
	argIdx++

	args = append(args, id)
	query := fmt.Sprintf(`UPDATE posts SET %s WHERE id = $%d AND deleted_at IS NULL`, joinSets(sets), argIdx)

	result, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to update post: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("post not found")
	}
	return nil
}

func (r *Repository) Delete(ctx context.Context, group string) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE posts SET deleted_at = NOW(), updated_at = NOW() WHERE "group" = $1 AND deleted_at IS NULL`, group)
	if err != nil {
		return fmt.Errorf("failed to delete posts: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("no posts found in group")
	}
	return nil
}

func (r *Repository) Reschedule(ctx context.Context, id string, newDate time.Time) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE posts SET publish_date = $1, updated_at = NOW() WHERE id = $2 AND deleted_at IS NULL`, newDate, id)
	if err != nil {
		return fmt.Errorf("failed to reschedule post: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("post not found")
	}

	if newDate.After(time.Now()) {
		p, err := r.Get(ctx, id)
		if err != nil {
			return fmt.Errorf("failed to get post for rescheduling: %w", err)
		}
		if err := db.ScheduleEvent(ctx, r.db, "post.publish", map[string]any{
			"postId": id,
			"orgId":  p.OrganizationID,
		}, nil, newDate); err != nil {
			return fmt.Errorf("failed to schedule post: %w", err)
		}
	}
	return nil
}

func joinSets(sets []string) string {
	result := ""
	for i, s := range sets {
		if i > 0 {
			result += ", "
		}
		result += s
	}
	return result
}
