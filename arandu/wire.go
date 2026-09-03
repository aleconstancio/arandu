package arandu

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/aleconstancio/arandu/v2/extensions/compliance"
	"github.com/aleconstancio/arandu/v2/engine/core/agent"
	"github.com/aleconstancio/arandu/v2/engine/core/agent/adapters"
	authmw "github.com/aleconstancio/jatai/middleware/auth"
	"github.com/aleconstancio/jatai/middleware/cors"
	"github.com/aleconstancio/jatai/middleware/logging"
	"github.com/aleconstancio/jatai/middleware/security"
	"github.com/aleconstancio/jatai/auth/permission"
	"github.com/aleconstancio/arandu/v2/engine/core/gateway"
	"github.com/aleconstancio/jatai/db"
	"github.com/aleconstancio/arandu/v2/behavior/learning"
	memoryproviders "github.com/aleconstancio/arandu/v2/engine/memory/providers"
	"github.com/aleconstancio/arandu/v2/engine/providers/gemini"
	"github.com/aleconstancio/arandu/v2/domain"
	"github.com/aleconstancio/arandu/v2/engine/providers/openrouter"
	"github.com/aleconstancio/arandu/v2/behavior/session"
	"github.com/aleconstancio/jatai/sse"
)

func applyMiddleware(h http.Handler, middlewares ...func(http.Handler) http.Handler) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		h = middlewares[i](h)
	}
	return h
}

func (s *Server) wire() error {
	if !s.wired.CompareAndSwap(false, true) {
		return nil
	}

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

	var defaultClient domain.LLMClient
	providers := make(map[string]domain.LLMClient)
	for name, pcfg := range s.config.Providers {
		client, err := s.createProvider(name, pcfg)
		if err != nil {
			return fmt.Errorf("provider %s: %w", name, err)
		}
		providers[name] = client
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
	s.providers = providers

	gwOpts := []gateway.GatewayOption{gateway.WithLogger(s.logger)}
	if s.config.CostTracker != nil {
		gwOpts = append(gwOpts, gateway.WithCostTracker(s.config.CostTracker, "default"))
	}
	gwOpts = append(gwOpts, s.config.gatewayOptions...)
	gw := gateway.NewGateway(defaultClient, gwOpts...)
	registry := gateway.NewToolRegistry(slog.Default())

	s.gw = gw
	s.toolRegistry = registry

	if s.config.CostTracker != nil && s.config.BudgetLimit != nil {
		if err := s.config.CostTracker.SetBudget(context.Background(), *s.config.BudgetLimit); err != nil {
			s.logger.Warn("failed to set budget limit", "error", err)
		}
	}

	s.wirePermissions()
	s.wireBuiltinTools()

	var ctxAssembler agent.ContextAssembler
	if s.config.promptEngine != nil {
		ctxAssembler = &adapters.PromptAssembler{
			Engine:             s.config.promptEngine,
			ModelContextWindow: 128000,
			ResponseReserve:    8000,
		}
	} else {
		ctxAssembler = &adapters.SimplePromptAssembler{}
	}

	s.agent = &agent.Agent{
		Ingester:         &adapters.StaticIngester{},
		ContextAssembler: ctxAssembler,
		PersonaSelector:  &adapters.StaticPersonaAdapter{},
		Gater:            &agent.PermissiveGater{},
		Generator:        &adapters.GatewayGenerator{Gateway: gw, ToolExec: registry, ToolDefs: registry.ListTools(), MaxRounds: 10},
		Validator:        &agent.NoOpValidator{},
		Logger:           s.logger,
	}

	s.orchestrator = s.config.Orchestrator
	s.costTracker = s.config.CostTracker
	s.approvalGate = s.config.ApprovalGate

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

	mux.HandleFunc("GET /health", s.handleHealth)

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

	for _, dr := range s.config.DomainRoutes {
		dr.RegisterRoutes(mux, s.db)
	}

	handler := applyMiddleware(mux,
		security.Headers,
		security.RequestID(nil),
		cors.Middleware(cors.DefaultOptions()),
		logging.Middleware(s.logger),
	)

	if s.config.JWTSecret != "" {
		handler = applyMiddleware(handler, authmw.Auth([]byte(s.config.JWTSecret)))
	}

	s.server = &http.Server{
		Addr:         fmt.Sprintf(":%d", s.config.Port),
		Handler:      handler,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 5 * time.Minute,
		IdleTimeout:  120 * time.Second,
	}

	return nil
}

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

func (s *Server) wireBuiltinTools() {
	if len(s.config.BuiltinTools) == 0 {
		return
	}

	for _, bt := range s.config.BuiltinTools {
		adapter := &adapters.BaseToolAdapter{Inner: bt}
		s.toolRegistry.Register(adapter)
		s.logger.Info("registered builtin tool", "name", bt.Info().Name)
	}
}

func (s *Server) createProvider(name string, cfg ProviderConfig) (domain.LLMClient, error) {
	providerCfg := domain.ProviderConfig{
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

	executor, dispatcher := learning.SetupExecutor(memStore, s.logger)

	s.learningDispatcher = dispatcher
	s.learningExecutor = executor
	s.logger.Info("learning system enabled")
	return nil
}
