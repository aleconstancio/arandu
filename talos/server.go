package talos

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/aleconstancio/talos/extensions/compliance"
	"github.com/aleconstancio/talos/domain"
	"github.com/aleconstancio/talos/engine/core/agent"
	"github.com/aleconstancio/talos/engine/core/agent/orchestrate"
	"github.com/aleconstancio/talos/engine/core/billing"
	"github.com/aleconstancio/talos/engine/core/gateway"
	"github.com/aleconstancio/talos/engine/core/gateway/mcp"
	"github.com/aleconstancio/talos/engine/core/prompt"
	"github.com/aleconstancio/minos/auth/permission"
	"github.com/aleconstancio/talos/behavior/session"
	"github.com/aleconstancio/minos/sse"
)

// memoryProvider is a type alias to keep the import clean.
type memoryProvider = domain.MemoryProvider

// Server is the main Talos framework entry point.
// Server methods are safe for concurrent use after wire() completes.
// wire() is called automatically on first use.
type Server struct {
	config               *Config
	logger               *slog.Logger
	server               *http.Server
	broker               *sse.SSEBroker
	agent                *agent.Agent
	sessionStore         session.Store
	memoryProvider       memoryProvider
	providers            map[string]domain.LLMClient
	complianceAnonymizer *compliance.PipelineAnonymizer
	learningDispatcher   *domain.LearningDispatcher
	learningExecutor     domain.LearningExecutor
	gw                   *gateway.Gateway
	toolRegistry         *gateway.DefaultToolRegistry
	orchestrator         orchestrate.Orchestrator
	costTracker          billing.Tracker
	approvalGate         ApprovalGate
	permService          permission.Service
	wired                atomic.Bool
	db                   *sql.DB
}

// NewServer creates a new Talos server with the given options.
func NewServer(opts ...Option) *Server {
	cfg := defaultConfig()
	for _, opt := range opts {
		opt(cfg)
	}

	logger := slog.Default()
	if cfg.Debug {
		logger = slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelDebug}))
	}

	return &Server{
		config: cfg,
		logger: logger,
	}
}

// Run starts the server and blocks until shutdown.
func (s *Server) Run(ctx context.Context) error {
	if err := s.wire(); err != nil {
		return fmt.Errorf("talos: wire: %w", err)
	}

	errCh := make(chan error, 1)
	go func() {
		s.logger.Info("talos server starting", "port", s.config.Port)
		errCh <- s.server.ListenAndServe()
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case <-ctx.Done():
		s.logger.Info("talos server context cancelled")
	case sig := <-sigCh:
		s.logger.Info("talos server received signal", "signal", sig)
	case err := <-errCh:
		if err != http.ErrServerClosed {
			return fmt.Errorf("talos: server: %w", err)
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := s.server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("talos: shutdown: %w", err)
	}

	s.logger.Info("talos server stopped")
	return nil
}

// HTTPServer returns the underlying HTTP server.
func (s *Server) HTTPServer() *http.Server {
	return s.server
}

// Broker returns the SSE broker.
func (s *Server) Broker() *sse.SSEBroker {
	return s.broker
}

// SessionStore returns the session store.
func (s *Server) SessionStore() session.Store {
	return s.sessionStore
}

// MemoryProvider returns the memory provider.
func (s *Server) MemoryProvider() domain.MemoryProvider {
	return s.memoryProvider
}

// DB returns the database connection, or nil if not configured.
func (s *Server) DB() *sql.DB {
	return s.db
}

// ToolRegistry returns the tool registry.
func (s *Server) ToolRegistry() *gateway.DefaultToolRegistry {
	return s.toolRegistry
}

// MCPRegistry returns the MCP registry, or nil if not configured.
func (s *Server) MCPRegistry() *mcp.MCPRegistry {
	return s.config.mcpRegistry
}

// PromptEngine returns the prompt engine, or nil if not configured.
func (s *Server) PromptEngine() *prompt.Engine {
	return s.config.promptEngine
}

// PersonaResolver returns the persona resolver, or nil if not configured.
func (s *Server) PersonaResolver() domain.Resolver {
	return s.config.personaResolver
}

// Providers returns the map of configured LLM clients.
func (s *Server) Providers() map[string]domain.LLMClient {
	return s.providers
}

// Chat sends a message and returns a response. Use this as a Go library.
func (s *Server) Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	if err := s.wire(); err != nil {
		return nil, fmt.Errorf("talos: wire: %w", err)
	}

	organizationID := DefaultOrganizationID

	if req.SessionID == "" {
		sesh, err := s.sessionStore.Create(ctx, organizationID)
		if err != nil {
			return nil, fmt.Errorf("talos: create session: %w", err)
		}
		req.SessionID = sesh.ID
	}

	s.maybeCompact(ctx, req.SessionID)

	result, err := s.agent.Run(ctx, req.Message)
	if err != nil {
		return nil, fmt.Errorf("talos: agent run: %w", err)
	}

	s.persistConversationTurns(ctx, organizationID, req.SessionID, req.Message, result.Generated.ReplyText)

	return &ChatResponse{
		SessionID: req.SessionID,
		Reply:     result.Generated.ReplyText,
	}, nil
}

// Stream sends a message and returns a channel of streaming events.
func (s *Server) Stream(ctx context.Context, sessionID string, message string) (<-chan StreamEvent, error) {
	if err := s.wire(); err != nil {
		return nil, fmt.Errorf("talos: wire: %w", err)
	}

	organizationID := DefaultOrganizationID

	if sessionID == "" {
		sesh, err := s.sessionStore.Create(ctx, organizationID)
		if err != nil {
			return nil, fmt.Errorf("talos: create session: %w", err)
		}
		sessionID = sesh.ID
	}

	if s.config.Compactor != nil {
		shouldCompact, err := s.config.Compactor.ShouldCompact(ctx, sessionID)
		if err == nil && shouldCompact {
			_ = s.config.Compactor.Compact(ctx, sessionID)
		}
	}

	ch := make(chan StreamEvent, 64)

	go func() {
		defer close(ch)

		streamCfg := gateway.StreamConfig{
			SystemPrompt: "",
			UserPrompt:   message,
			MaxRounds:    10,
		}

		gatewayEvents := s.gw.ExecuteWithToolsStream(ctx, nil, streamCfg)

		for event := range gatewayEvents {
			switch event.Type {
			case gateway.StreamEventTextDelta:
				payload, _ := event.Payload.(gateway.TextDeltaPayload)
				ch <- StreamEvent{Type: "chunk", Content: payload.Text}

			case gateway.StreamEventDone:
				payload, _ := event.Payload.(gateway.DonePayload)
				s.persistConversationTurns(ctx, organizationID, sessionID, message, payload.Text)
				ch <- StreamEvent{Type: "done", Content: sessionID}

			case gateway.StreamEventError:
				payload, _ := event.Payload.(gateway.ErrorPayload)
				ch <- StreamEvent{Type: "error", Content: payload.Message}

			case gateway.StreamEventToolCallStart:
				ch <- StreamEvent{Type: "tool_call_start", Content: fmt.Sprintf("%v", event.Payload)}
			case gateway.StreamEventToolCallEnd:
				ch <- StreamEvent{Type: "tool_call_end", Content: fmt.Sprintf("%v", event.Payload)}
			case gateway.StreamEventToolResult:
				ch <- StreamEvent{Type: "tool_result", Content: fmt.Sprintf("%v", event.Payload)}
			}
		}
	}()

	return ch, nil
}

func (s *Server) handleChat(w http.ResponseWriter, r *http.Request) {
	var req ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, NewBadRequestError("invalid request"))
		return
	}

	organizationID := DefaultOrganizationID

	if req.SessionID == "" {
		sesh, err := s.sessionStore.Create(r.Context(), organizationID)
		if err != nil {
			writeError(w, NewInternalError("failed to create session"))
			return
		}
		req.SessionID = sesh.ID
	}

	if s.config.Compactor != nil {
		shouldCompact, err := s.config.Compactor.ShouldCompact(r.Context(), req.SessionID)
		if err != nil {
			s.logger.Warn("compact check failed", "error", err)
		} else if shouldCompact {
			if err := s.config.Compactor.Compact(r.Context(), req.SessionID); err != nil {
				s.logger.Warn("compaction failed", "error", err)
			}
		}
	}

	result, err := s.agent.Run(r.Context(), req.Message)
	if err != nil {
		writeError(w, NewInternalError("agent run failed"))
		return
	}

	s.persistConversationTurns(r.Context(), organizationID, req.SessionID, req.Message, result.Generated.ReplyText)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ChatResponse{
		SessionID: req.SessionID,
		Reply:     result.Generated.ReplyText,
	})
}

func (s *Server) handleListSessions(w http.ResponseWriter, r *http.Request) {
	organizationID := DefaultOrganizationID
	sessions, err := s.sessionStore.List(r.Context(), organizationID)
	if err != nil {
		writeError(w, NewInternalError("failed to list sessions"))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sessions)
}

func (s *Server) handleGetSession(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("id")
	if sessionID == "" {
		writeError(w, NewBadRequestError("missing session id"))
		return
	}

	organizationID := DefaultOrganizationID
	sesh, err := s.sessionStore.Get(r.Context(), organizationID, sessionID)
	if err != nil {
		if errors.Is(err, session.ErrSessionNotFound) {
			writeError(w, NewNotFoundError("session not found"))
		} else {
			writeError(w, NewInternalError("failed to get session"))
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sesh)
}
