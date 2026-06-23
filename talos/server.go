package talos

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/aleconstancio/talos/extensions/compliance"
	"github.com/aleconstancio/talos/engine/core/agent"
	"github.com/aleconstancio/minos/auth/permission"
	"github.com/aleconstancio/talos/engine/core/agent/tools"
	maat "github.com/aleconstancio/talos/engine/core/context"
	"github.com/aleconstancio/talos/engine/core/gateway"
	"github.com/aleconstancio/minos/db"
	"github.com/aleconstancio/talos/behavior/learning"
	"github.com/aleconstancio/talos/engine/memory"
	"github.com/aleconstancio/talos/engine/memory/compilers"
	memoryproviders "github.com/aleconstancio/talos/engine/memory/providers"
	minotaur "github.com/aleconstancio/talos/behavior/persona"
	"github.com/aleconstancio/talos/engine/providers/gemini"
	"github.com/aleconstancio/talos/engine/providers/llmiface"
	"github.com/aleconstancio/talos/engine/providers/openrouter"
	"github.com/aleconstancio/talos/behavior/session"
	"github.com/aleconstancio/siren/talos-domain/admin"
	"github.com/aleconstancio/siren/talos-domain/billing"
	"github.com/aleconstancio/siren/talos-domain/notifications"
	"github.com/aleconstancio/siren/talos-domain/webhooks"
	"github.com/aleconstancio/talos/util/sse"
)

// Server is the main Talos framework entry point.
type Server struct {
	config               *Config
	logger               *slog.Logger
	server               *http.Server
	broker               *sse.SSEBroker
	agent                *agent.Agent
	sessionStore         session.Store
	memoryProvider       memoryProvider
	complianceAnonymizer *compliance.PipelineAnonymizer
	learningDispatcher   *agent.LearningDispatcher
	gw                   *gateway.Gateway
	toolRegistry         *gateway.DefaultToolRegistry
	orchestrator         interface{}
	costTracker          interface{}
	approvalGate         interface{}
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

func (s *Server) wire() error {
	if s.wired.Load() {
		return nil
	}
	s.wired.Store(true)

	s.broker = sse.NewSSEBroker(
		sse.WithHistoryLimit(500),
		sse.WithHeartbeat(25*time.Second),
	)

	if s.sessionStore == nil {
		if s.config.sessionStore != nil {
			s.sessionStore = s.config.sessionStore
		} else {
			s.sessionStore = session.NewMemoryStore()
		}
	}

	var defaultClient llmiface.LLMClient
	for name, pcfg := range s.config.Providers {
		client, err := s.createProvider(name, pcfg)
		if err != nil {
			return fmt.Errorf("provider %s: %w", name, err)
		}
		if name == s.config.DefaultProvider {
			defaultClient = client
		}
		if defaultClient == nil {
			defaultClient = client
		}
	}
	if defaultClient == nil {
		return fmt.Errorf("talos: no LLM providers configured")
	}

	gw := gateway.NewGateway(defaultClient,
		gateway.WithLogger(s.logger),
	)
	if s.config.CostTracker != nil {
		gw = gateway.NewGateway(defaultClient,
			gateway.WithLogger(s.logger),
			gateway.WithCostTracker(s.config.CostTracker, "default"),
		)
	}
	registry := gateway.NewToolRegistry(slog.Default())
	contextEngine := maat.NewEngine(nil)
	personaResolver := minotaur.NewResolver(nil)

	s.gw = gw
	s.toolRegistry = registry

	if s.config.CostTracker != nil && s.config.BudgetLimit != nil {
		if err := s.config.CostTracker.SetBudget(context.Background(), *s.config.BudgetLimit); err != nil {
			s.logger.Warn("failed to set budget limit", "error", err)
		}
	}

	// Wire permission system
	s.wirePermissions()

	// Register builtin tools with the registry
	s.wireBuiltinTools()

	s.agent = &agent.Agent{
		Ingester:         &staticIngester{},
		ContextAssembler: &maatAssembler{engine: contextEngine},
		PersonaSelector:  &personaSelector{resolver: personaResolver},
		Gater:            &agent.PermissiveGater{},
		Generator:        &gatewayGenerator{gateway: gw, registry: registry},
		Validator:        &agent.NoOpValidator{},
		Logger:           s.logger,
	}

	s.orchestrator = s.config.Orchestrator
	s.costTracker = s.config.CostTracker
	s.approvalGate = s.config.ApprovalGate

	// Open database connection if configured
	if s.config.DatabaseURL != "" {
		conn, err := db.Connect(s.config.DatabaseURL)
		if err != nil {
			return fmt.Errorf("talos: database connect: %w", err)
		}
		s.db = conn
		s.logger.Info("database connected")
	}

	if err := s.wireCompliance(); err != nil {
		return err
	}
	if err := s.wireLearning(); err != nil {
		return err
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		deep := r.URL.Query().Get("deep") == "true"
		status := s.checkHealth(r.Context(), deep)

		w.Header().Set("Content-Type", "application/json")
		if status.Status != "ok" {
			w.WriteHeader(http.StatusServiceUnavailable)
		}
		json.NewEncoder(w).Encode(status)
	})

	mux.HandleFunc("POST /api/v1/agent/chat", s.handleChat)
	mux.HandleFunc("GET /api/v1/agent/chat/{id}/stream", s.handleStream)
	mux.HandleFunc("GET /api/v1/agent/sessions", s.handleListSessions)
	mux.HandleFunc("GET /api/v1/agent/sessions/{id}", s.handleGetSession)

	if s.config.CostTracker != nil {
		mux.HandleFunc("GET /api/v1/agent/costs", s.handleGetCosts)
		mux.HandleFunc("GET /api/v1/agent/costs/budget", s.handleCheckBudget)
	}

	if s.config.Orchestrator != nil {
		mux.HandleFunc("POST /api/v1/agent/orchestrate", s.handleOrchestrate)
		mux.HandleFunc("POST /api/v1/agent/orchestrate/stream", s.handleStreamOrchestrate)
	}

	// New feature endpoints
	if s.config.PolicyService != nil {
		mux.HandleFunc("POST /api/v1/agent/policy/evaluate", s.handlePolicyEvaluate)
	}
	if s.config.ModeService != nil {
		mux.HandleFunc("GET /api/v1/agent/mode", s.handleGetMode)
		mux.HandleFunc("POST /api/v1/agent/mode", s.handleSetMode)
	}
	if s.config.SkillService != nil {
		mux.HandleFunc("GET /api/v1/agent/skills", s.handleListSkills)
		mux.HandleFunc("GET /api/v1/agent/skills/{name}", s.handleGetSkill)
	}
	if s.config.RefService != nil {
		mux.HandleFunc("GET /api/v1/agent/references", s.handleListReferences)
		mux.HandleFunc("POST /api/v1/agent/references", s.handleAddReference)
	}
	if s.config.ShareService != nil {
		mux.HandleFunc("POST /api/v1/agent/share", s.handleShare)
		mux.HandleFunc("GET /api/v1/shared/{id}", s.handleGetShared)
	}
	if s.config.QuestionSvc != nil {
		mux.HandleFunc("GET /api/v1/agent/questions", s.handleListQuestions)
		mux.HandleFunc("POST /api/v1/agent/questions/{id}/reply", s.handleReplyQuestion)
	}
	if s.config.ACPSvc != nil {
		mux.HandleFunc("POST /api/v1/acp", s.handleACP)
	}

	// Wire siren domain routes if database is available
	if s.db != nil {
		billingRepo := billing.NewRepository(s.db)
		billingHandler := billing.NewHandler(billingRepo)
		mux.Handle("/api/billing/*", billingHandler.Routes())

		webhooksRepo := webhooks.NewRepository(s.db)
		webhooksHandler := webhooks.NewHandler(webhooksRepo)
		mux.Handle("/api/webhooks/*", webhooksHandler.Routes())

		notificationsRepo := notifications.NewRepository(s.db)
		notificationsHandler := notifications.NewHandler(notificationsRepo)
		mux.Handle("/api/notifications/*", notificationsHandler.Routes())

		adminRepo := admin.NewRepository(s.db)
		adminHandler := admin.NewHandler(adminRepo)
		mux.Handle("/api/admin/*", adminHandler.Routes())
	}

	handler := applyMiddleware(mux,
		requestIDMiddleware,
		loggingMiddleware(s.logger),
	)

	s.server = &http.Server{
		Addr:         fmt.Sprintf(":%d", s.config.Port),
		Handler:      handler,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 5 * time.Minute,
		IdleTimeout:  120 * time.Second,
	}

	return nil
}

// wirePermissions creates the permission service from config.
func (s *Server) wirePermissions() {
	mode := s.config.PermMode
	if mode == "" {
		mode = permission.ModeDisabled
	}
	approver := s.config.PermApprover
	if approver == nil {
		approver = func(req permission.Request) bool { return true }
	}
	s.permService = permission.NewInMemoryService(mode, approver)
	s.logger.Info("permission system wired", "mode", mode)
}

// wireBuiltinTools registers configured tools with the gateway registry.
func (s *Server) wireBuiltinTools() {
	if len(s.config.BuiltinTools) == 0 {
		return
	}

	for _, bt := range s.config.BuiltinTools {
		// Convert tools.BaseTool to gateway.Tool via adapter
		adapter := &baseToolAdapter{inner: bt}
		s.toolRegistry.Register(adapter)
		s.logger.Info("registered builtin tool", "name", bt.Info().Name)
	}
}

func (s *Server) createProvider(name string, cfg ProviderConfig) (llmiface.LLMClient, error) {
	providerCfg := llmiface.ProviderConfig{
		Name:    name,
		Type:    cfg.Type,
		BaseURL: cfg.BaseURL,
		APIKey:  cfg.APIKey,
	}

	switch cfg.Type {
	case "openai-compat", "openrouter":
		return openrouter.NewClient(providerCfg)
	case "gemini":
		return gemini.NewClient(providerCfg)
	default:
		return nil, fmt.Errorf("unknown provider type: %s", cfg.Type)
	}
}

func (s *Server) handleChat(w http.ResponseWriter, r *http.Request) {
	var req ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, NewBadRequestError("invalid request"))
		return
	}

	const organizationID = "default"

	if req.SessionID == "" {
		sesh, err := s.sessionStore.Create(r.Context(), organizationID)
		if err != nil {
			writeError(w, NewInternalError("failed to create session"))
			return
		}
		req.SessionID = sesh.ID
	}

	// Auto-compact check before running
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

	_ = s.sessionStore.AddTurn(r.Context(), organizationID, req.SessionID, session.Turn{
		Role:      "user",
		Content:   req.Message,
		Timestamp: time.Now(),
	}, s.config.SessionMaxTurns)

	_ = s.sessionStore.AddTurn(r.Context(), organizationID, req.SessionID, session.Turn{
		Role:      "assistant",
		Content:   result.Generated.ReplyText,
		Timestamp: time.Now(),
	}, s.config.SessionMaxTurns)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ChatResponse{
		SessionID: req.SessionID,
		Reply:     result.Generated.ReplyText,
	})
}

func (s *Server) handleListSessions(w http.ResponseWriter, r *http.Request) {
	const organizationID = "default"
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

	const organizationID = "default"
	sesh, err := s.sessionStore.Get(r.Context(), organizationID, sessionID)
	if err != nil {
		writeError(w, NewNotFoundError("session not found"))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sesh)
}

// Chat sends a message and returns a response. Use this as a Go library.
func (s *Server) Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	if err := s.wire(); err != nil {
		return nil, fmt.Errorf("talos: wire: %w", err)
	}

	const organizationID = "default"

	if req.SessionID == "" {
		sesh, err := s.sessionStore.Create(ctx, organizationID)
		if err != nil {
			return nil, fmt.Errorf("talos: create session: %w", err)
		}
		req.SessionID = sesh.ID
	}

	// Auto-compact check
	if s.config.Compactor != nil {
		shouldCompact, err := s.config.Compactor.ShouldCompact(ctx, req.SessionID)
		if err == nil && shouldCompact {
			_ = s.config.Compactor.Compact(ctx, req.SessionID)
		}
	}

	result, err := s.agent.Run(ctx, req.Message)
	if err != nil {
		return nil, fmt.Errorf("talos: agent run: %w", err)
	}

	_ = s.sessionStore.AddTurn(ctx, organizationID, req.SessionID, session.Turn{
		Role:      "user",
		Content:   req.Message,
		Timestamp: time.Now(),
	}, s.config.SessionMaxTurns)

	_ = s.sessionStore.AddTurn(ctx, organizationID, req.SessionID, session.Turn{
		Role:      "assistant",
		Content:   result.Generated.ReplyText,
		Timestamp: time.Now(),
	}, s.config.SessionMaxTurns)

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

	const organizationID = "default"

	if sessionID == "" {
		sesh, err := s.sessionStore.Create(ctx, organizationID)
		if err != nil {
			return nil, fmt.Errorf("talos: create session: %w", err)
		}
		sessionID = sesh.ID
	}

	// Auto-compact check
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
				_ = s.sessionStore.AddTurn(ctx, organizationID, sessionID, session.Turn{
					Role:      "user",
					Content:   message,
					Timestamp: time.Now(),
				}, s.config.SessionMaxTurns)
				_ = s.sessionStore.AddTurn(ctx, organizationID, sessionID, session.Turn{
					Role:      "assistant",
					Content:   payload.Text,
					Timestamp: time.Now(),
				}, s.config.SessionMaxTurns)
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

type gatewayGenerator struct {
	gateway  *gateway.Gateway
	registry *gateway.DefaultToolRegistry
}

func (gg *gatewayGenerator) Generate(ctx context.Context, input *agent.PipelineInput, assembledCtx *maat.AssembledContext, p *minotaur.ResolvedPersona, gateResult *agent.GaterResult) (*agent.GatewayTurnResult, error) {
	systemPrompt := ""
	if assembledCtx != nil {
		systemPrompt = assembledCtx.Prompt
	}

	var toolDefs []llmiface.ToolDefinition
	if gg.registry != nil {
		toolDefs = gg.registry.ListTools()
	}
	completion, err := gg.gateway.ExecuteWithTools(ctx, "", systemPrompt, input.Content, toolDefs, gg.registry, 10)
	if err != nil {
		return nil, err
	}

	return &agent.GatewayTurnResult{
		ReplyText:     completion.Text,
		LLMCompletion: completion,
	}, nil
}

type staticIngester struct{}

func (si *staticIngester) Ingest(ctx context.Context, raw any) (*agent.PipelineInput, error) {
	s, ok := raw.(string)
	if !ok {
		s = fmt.Sprintf("%v", raw)
	}
	return &agent.PipelineInput{Content: s}, nil
}

type maatAssembler struct {
	engine *maat.Engine
}

func (ma *maatAssembler) Assemble(ctx context.Context, input *agent.PipelineInput) (*maat.AssembledContext, error) {
	return ma.engine.Assemble(ctx, maat.Blueprint{}, nil, maat.AssembleOptions{})
}

type personaSelector struct {
	resolver *minotaur.Resolver
}

func (ps *personaSelector) Select(ctx context.Context, input *agent.PipelineInput) (*minotaur.ResolvedPersona, error) {
	result, err := ps.resolver.Resolve(ctx, "default", "", "")
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// memoryProvider is a type alias to keep the import clean.
type memoryProvider = memory.MemoryProvider

// baseToolAdapter adapts tools.BaseTool to gateway.Tool.
type baseToolAdapter struct {
	inner tools.BaseTool
}

func (a *baseToolAdapter) Name() string        { return a.inner.Info().Name }
func (a *baseToolAdapter) Description() string  { return a.inner.Info().Description }
func (a *baseToolAdapter) Schema() map[string]any { return a.inner.Info().Parameters }

func (a *baseToolAdapter) Execute(ctx context.Context, input json.RawMessage) (llmiface.ToolResult, error) {
	resp, err := a.inner.Run(ctx, input)
	if err != nil {
		return llmiface.ToolResult{
			Output:  marshalOrError(err.Error()),
			IsError: true,
		}, nil
	}
	return llmiface.ToolResult{
		Output:  marshalOrError(resp.Content),
		IsError: resp.IsError,
	}, nil
}

func marshalOrError(v any) json.RawMessage {
	raw, err := json.Marshal(v)
	if err != nil {
		return json.RawMessage(`"marshal error"`)
	}
	return raw
}

func (s *Server) wireCompliance() error {
	if s.config.ComplianceProfile == "" {
		return nil
	}

	var rules []compliance.AnonymizeRule
	switch s.config.ComplianceProfile {
	case "lgpd":
		rules = compliance.LGPDProfile()
	case "vico":
		rules = compliance.VicoProfile()
	default:
		return fmt.Errorf("talos: unknown compliance profile: %s", s.config.ComplianceProfile)
	}

	anonymizer := compliance.NewAnonymizer(rules)
	s.complianceAnonymizer = compliance.NewPipelineAnonymizer(anonymizer)
	s.logger.Info("compliance enabled", "profile", s.config.ComplianceProfile)
	return nil
}

func (s *Server) wireLearning() error {
	if !s.config.LearningEnabled {
		return nil
	}

	memStore := memoryproviders.NewInMemoryProvider()
	segmenter := &memory.TimeSegmenter{}
	compiler := compilers.NewRuleBasedCompiler()

	stanceStore := learning.NewInMemoryStanceStore()
	personaStore := learning.NewInMemoryPersonaStore()

	executor := learning.NewDefaultLearningExecutor(
		memStore, segmenter, compiler,
		stanceStore, personaStore,
		s.logger,
	).WithConsolidator(&memory.SalienceConsolidator{}).
		WithDecayStrategy(&memory.ExponentialDecay{})

	executor.StartConsolidation(6 * time.Hour)
	executor.StartEviction(24 * time.Hour)

	s.learningDispatcher = agent.NewLearningDispatcher(executor, s.logger)
	s.logger.Info("learning system enabled")
	return nil
}
