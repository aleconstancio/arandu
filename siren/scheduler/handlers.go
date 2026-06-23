package scheduler

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/aleconstancio/talos/infra/worker"
	"github.com/aleconstancio/talos/providers/socialiface"
)

type PostPublishHandler struct {
	scheduler *PostScheduler
	logger    *slog.Logger
}

func NewPostPublishHandler(scheduler *PostScheduler, logger *slog.Logger) *PostPublishHandler {
	return &PostPublishHandler{scheduler: scheduler, logger: logger}
}

func (h *PostPublishHandler) Handle(ctx context.Context, event worker.Event) (*worker.EventResult, error) {
	var payload struct {
		PostID string `json:"post_id"`
	}
	if err := json.Unmarshal(event.Payload.([]byte), &payload); err != nil {
		h.logger.Error("failed to unmarshal post publish event", "error", err)
		return &worker.EventResult{Error: err}, err
	}

	h.logger.Info("publishing post", "post_id", payload.PostID)

	// Get post content and integration
	var content, integrationID string
	err := h.scheduler.db.QueryRowContext(ctx,
		`SELECT content, integration_id FROM posts WHERE id = $1`, payload.PostID,
	).Scan(&content, &integrationID)
	if err != nil {
		h.logger.Error("failed to get post", "error", err)
		return &worker.EventResult{Error: err}, err
	}

	// Get integration provider
	var provider string
	err = h.scheduler.db.QueryRowContext(ctx,
		`SELECT provider_identifier FROM integrations WHERE id = $1 AND deleted_at IS NULL`, integrationID,
	).Scan(&provider)
	if err != nil {
		h.logger.Error("failed to get integration", "error", err)
		h.scheduler.db.ExecContext(ctx, `UPDATE posts SET state = 'ERROR' WHERE id = $1`, payload.PostID)
		return &worker.EventResult{Error: err}, err
	}

	// Publish via social provider
	if p, ok := socialiface.Get(provider); ok {
		resp, err := p.Post(ctx, socialiface.PostRequest{Content: content})
		if err != nil {
			h.logger.Error("failed to publish via provider", "provider", provider, "error", err)
			h.scheduler.db.ExecContext(ctx, `UPDATE posts SET state = 'ERROR', updated_at = NOW() WHERE id = $1`, payload.PostID)
			return &worker.EventResult{Error: err}, err
		}
		h.logger.Info("post published successfully", "provider", provider, "external_id", resp.PostID)
	} else {
		h.logger.Warn("no provider found for integration, marking as published", "provider", provider)
	}

	// Mark as published
	_, err = h.scheduler.db.ExecContext(ctx,
		`UPDATE posts SET state = 'PUBLISHED', updated_at = NOW() WHERE id = $1`, payload.PostID,
	)
	if err != nil {
		h.logger.Error("failed to mark post as published", "post_id", payload.PostID, "error", err)
		return &worker.EventResult{Error: err}, err
	}

	return &worker.EventResult{Responded: true}, nil
}

type TokenRefreshHandler struct {
	scheduler *PostScheduler
	logger    *slog.Logger
}

func NewTokenRefreshHandler(scheduler *PostScheduler, logger *slog.Logger) *TokenRefreshHandler {
	return &TokenRefreshHandler{scheduler: scheduler, logger: logger}
}

func (h *TokenRefreshHandler) Handle(ctx context.Context, event worker.Event) (*worker.EventResult, error) {
	var payload struct {
		IntegrationID string `json:"integration_id"`
	}
	if err := json.Unmarshal(event.Payload.([]byte), &payload); err != nil {
		h.logger.Error("failed to unmarshal token refresh event", "error", err)
		return &worker.EventResult{Error: err}, err
	}

	h.logger.Info("refreshing token", "integration_id", payload.IntegrationID)
	// TODO: Call social provider to refresh token via the ts-bridge
	return &worker.EventResult{Responded: true}, nil
}

type EmailSendHandler struct {
	scheduler *PostScheduler
	logger    *slog.Logger
}

func NewEmailSendHandler(scheduler *PostScheduler, logger *slog.Logger) *EmailSendHandler {
	return &EmailSendHandler{scheduler: scheduler, logger: logger}
}

func (h *EmailSendHandler) Handle(ctx context.Context, event worker.Event) (*worker.EventResult, error) {
	var payload struct {
		To      string `json:"to"`
		Subject string `json:"subject"`
		HTML    string `json:"html"`
	}
	if err := json.Unmarshal(event.Payload.([]byte), &payload); err != nil {
		h.logger.Error("failed to unmarshal email event", "error", err)
		return &worker.EventResult{Error: err}, err
	}

	h.logger.Info("sending email", "to", payload.To)
	// TODO: Call email bridge
	return &worker.EventResult{Responded: true}, nil
}
