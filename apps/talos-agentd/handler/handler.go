// Package handler implements HTTP handlers for the talos-agentd REST API.
package handler

import (
	"log/slog"

	"github.com/aleconstancio/talos/apps/talos-agentd/service"
	"github.com/aleconstancio/talos/infra/health"
	"github.com/aleconstancio/talos/util/sse"
)

type Config struct {
	AgentService *service.AgentService
	SSEBroker    *sse.SSEBroker
	Logger       *slog.Logger
	Health       health.Checker
}

type Handler struct {
	agent  *service.AgentService
	broker *sse.SSEBroker
	logger *slog.Logger
	health health.Checker
}

func New(cfg Config) *Handler {
	logger := cfg.Logger
	if logger == nil {
		logger = slog.Default()
	}
	return &Handler{
		agent:  cfg.AgentService,
		broker: cfg.SSEBroker,
		logger: logger,
		health: cfg.Health,
	}
}
