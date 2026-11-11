package arandu

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"sync/atomic"

	"github.com/urupedev/arandu/v2/behavior/session"
	"github.com/urupedev/arandu/v2/domain"
	"github.com/urupedev/arandu/v2/engine/core/agent"
	"github.com/urupedev/arandu/v2/engine/core/agent/orchestrate"
	"github.com/urupedev/arandu/v2/engine/core/billing"
	"github.com/urupedev/arandu/v2/engine/core/gateway"
	"github.com/urupedev/arandu/v2/engine/core/gateway/mcp"
	"github.com/urupedev/arandu/v2/engine/core/prompt"
	corecompliance "github.com/urupedev/arandu/v2/engine/core/compliance"
	"github.com/urupedev/arandu/v2/infra/auth/permission"
	"github.com/urupedev/arandu/v2/infra/server"
	"github.com/urupedev/arandu/v2/infra/sse"
)

// memoryProvider is a type alias to keep the import clean.
type memoryProvider = domain.MemoryProvider

// Server is the main Arandu framework entry point.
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
	// Interface, not a concrete pointer: a nil *PipelineAnonymizer stored in an
	// interface field is non-nil, and Anonymize would dereference it. Keeping
	// the field as the interface makes "compliance disabled" an actual nil.
	complianceAnonymizer corecompliance.Anonymizer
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

// NewServer creates a new Arandu server with the given options.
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
		return fmt.Errorf("arandu: wire: %w", err)
	}

	addr := fmt.Sprintf(":%d", s.config.Port)
	return server.Run(ctx, addr, s.server.Handler)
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
		return nil, fmt.Errorf("arandu: wire: %w", err)
	}

	organizationID := DefaultOrganizationID

	if req.SessionID == "" {
		sesh, err := s.sessionStore.Create(ctx, organizationID)
		if err != nil {
			return nil, fmt.Errorf("arandu: create session: %w", err)
		}
		req.SessionID = sesh.ID
	}

	s.maybeCompact(ctx, req.SessionID)

	result, err := s.agent.Run(ctx, req.Message)
	if err != nil {
		return nil, fmt.Errorf("arandu: agent run: %w", err)
	}

	reply := ""
	if result.Generated != nil {
		reply = result.Generated.ReplyText
		s.persistConversationTurns(ctx, organizationID, req.SessionID, req.Message, reply)
	}

	return &ChatResponse{
		SessionID: req.SessionID,
		Reply:     reply,
	}, nil
}

// Stream sends a message and returns a channel of streaming events.
func (s *Server) Stream(ctx context.Context, sessionID string, message string) (<-chan StreamEvent, error) {
	if err := s.wire(); err != nil {
		return nil, fmt.Errorf("arandu: wire: %w", err)
	}

	organizationID := DefaultOrganizationID

	if sessionID == "" {
		sesh, err := s.sessionStore.Create(ctx, organizationID)
		if err != nil {
			return nil, fmt.Errorf("arandu: create session: %w", err)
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

		// Build message history from session
		var history []domain.Message
		sesh, err := s.sessionStore.Get(ctx, organizationID, sessionID)
		if err == nil && len(sesh.Turns) > 0 {
			for _, turn := range sesh.Turns {
				history = append(history, domain.Message{
					Role:    turn.Role,
					Content: turn.Content,
				})
			}
		}

		message, history, err = s.anonymizeStream(ctx, message, history)
		if err != nil {
			s.logger.Error("compliance redaction failed", "error", err)
			ch <- StreamEvent{Type: "error", Content: "compliance redaction failed"}
			return
		}

		streamCfg := gateway.StreamConfig{
			SystemPrompt: s.config.SystemPrompt,
			UserPrompt:   message,
			MaxRounds:    10,
			History:      history,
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

			case gateway.StreamEventToolCallStart, gateway.StreamEventToolCallEnd, gateway.StreamEventToolResult:
				if data, err := json.Marshal(event.Payload); err == nil {
					ch <- StreamEvent{Type: string(event.Type), Payload: data}
				}
			}
		}
	}()

	return ch, nil
}

func (s *Server) handleChat(w http.ResponseWriter, r *http.Request) {
	var req ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, r, NewBadRequestError("invalid request"))
		return
	}

	organizationID := DefaultOrganizationID

	if req.SessionID == "" {
		sesh, err := s.sessionStore.Create(r.Context(), organizationID)
		if err != nil {
			writeError(w, r, NewInternalError("failed to create session"))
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
		writeError(w, r, NewInternalError("agent run failed"))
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
		writeError(w, r, NewInternalError("failed to list sessions"))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sessions)
}

func (s *Server) handleGetSession(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("id")
	if sessionID == "" {
		writeError(w, r, NewBadRequestError("missing session id"))
		return
	}

	organizationID := DefaultOrganizationID
	sesh, err := s.sessionStore.Get(r.Context(), organizationID, sessionID)
	if err != nil {
		if errors.Is(err, session.ErrSessionNotFound) {
			writeError(w, r, NewNotFoundError("session not found"))
		} else {
			writeError(w, r, NewInternalError("failed to get session"))
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sesh)
}

// GetSessionTurns returns stored session turns for a given sessionID.
func (s *Server) GetSessionTurns(ctx context.Context, sessionID string) ([]session.Turn, error) {
	if s.sessionStore == nil || sessionID == "" {
		return nil, nil
	}
	sesh, err := s.sessionStore.Get(ctx, DefaultOrganizationID, sessionID)
	if err != nil {
		if errors.Is(err, session.ErrSessionNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return sesh.Turns, nil
}
