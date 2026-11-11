package arandu

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/urupedev/arandu/v2/behavior/session"
	"github.com/urupedev/arandu/v2/domain"
	"github.com/urupedev/arandu/v2/engine/core/agent"
	"github.com/urupedev/arandu/v2/engine/core/agent/adapters"
	corecompliance "github.com/urupedev/arandu/v2/engine/core/compliance"
	"github.com/urupedev/arandu/v2/engine/core/gateway"
	"github.com/urupedev/arandu/v2/engine/core/prompt"
	"github.com/urupedev/arandu/v2/engine/providers/gemini"
	"github.com/urupedev/arandu/v2/engine/providers/openrouter"
	"github.com/urupedev/arandu/v2/extensions/compliance"
	"github.com/urupedev/arandu/v2/infra/auth/permission"
	"github.com/urupedev/arandu/v2/infra/db"
	authmw "github.com/urupedev/arandu/v2/infra/middleware/auth"
	"github.com/urupedev/arandu/v2/infra/middleware/cors"
	"github.com/urupedev/arandu/v2/infra/middleware/logging"
	"github.com/urupedev/arandu/v2/infra/middleware/security"
	"github.com/urupedev/arandu/v2/infra/sse"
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

	for _, opt := range s.config.unsupportedOptions() {
		s.logger.Warn("arandu: option accepted but ignored",
			"option", opt,
			"use_instead", unsupportedOptionUse[opt],
		)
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

	s.memoryProvider = s.config.memoryProvider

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
		return fmt.Errorf("arandu: no LLM providers configured")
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

	// Compliance must be resolved before the context assembler is built: in the
	// default path the assembler carries the anonymizer, and in the
	// host-supplied-engine path wiring fails unless that engine is guarded.
	if err := s.wireCompliance(); err != nil {
		return err
	}

	var ctxAssembler agent.ContextAssembler
	switch {
	case s.config.promptEngine != nil:
		ctxAssembler = &adapters.PromptAssembler{
			Engine:             s.config.promptEngine,
			Blueprint:          defaultBlueprint(s.config.memoryProvider),
			ModelContextWindow: 128000,
			ResponseReserve:    8000,
		}
	case s.config.memoryProvider != nil:
		// Memory recall needs a retrieval stage, and the simple assembler has
		// none. Build a façade-owned engine so the configured provider is
		// wired rather than silently ignored; carry the compliance anonymizer
		// onto it because wireCompliance only guards host-supplied engines.
		var engineOpts []prompt.EngineOption
		if s.complianceAnonymizer != nil {
			engineOpts = append(engineOpts, prompt.WithAnonymizer(s.complianceAnonymizer))
		}
		ctxAssembler = &adapters.PromptAssembler{
			Engine:             prompt.NewEngine(engineOpts...),
			Blueprint:          defaultBlueprint(s.config.memoryProvider),
			ModelContextWindow: 128000,
			ResponseReserve:    8000,
		}
	default:
		ctxAssembler = &adapters.SimplePromptAssembler{Anonymizer: s.complianceAnonymizer}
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
			return fmt.Errorf("arandu: database connect: %w", err)
		}
		s.db = conn
		s.logger.Info("database connected")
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

// wireCompliance configures PII anonymization for the context assembler the
// agent pipeline actually uses.
//
// Compliance is fail-closed. When a profile is configured, either the
// pipeline's assembler carries an anonymizer or wire returns an error. A
// prompt engine supplied with WithPromptEngine is immutable after construction,
// so arandu cannot install the profile on it without risking a data race or a
// silent no-op; the host must build it with prompt.WithAnonymizer. In that
// branch arandu validates the profile name and verifies that the engine has an
// anonymizer, but the host owns the anonymizer's rules.
func (s *Server) wireCompliance() error {
	if s.config.ComplianceProfile == "" {
		return nil
	}

	var rules []compliance.AnonymizeRule
	switch s.config.ComplianceProfile {
	case "lgpd":
		rules = compliance.LGPDProfileWithIdentityDocuments()
	default:
		// Product-specific profiles (for example a legal-domain rule set) belong
		// to the product pack, not to the engine. See ADR 0002.
		return fmt.Errorf(
			"arandu: unknown compliance profile: %s (product profiles belong to the product pack)",
			s.config.ComplianceProfile,
		)
	}

	if s.config.promptEngine != nil {
		if s.config.promptEngine.Anonymizer() == nil {
			return fmt.Errorf(
				"arandu: compliance profile %q requires an anonymizer on the prompt engine supplied with WithPromptEngine; build it with prompt.WithAnonymizer(...) or omit WithPromptEngine",
				s.config.ComplianceProfile,
			)
		}
		s.logger.Info("compliance enabled",
			"profile", s.config.ComplianceProfile,
			"anonymizer", "host prompt engine",
		)
		return nil
	}

	s.complianceAnonymizer = compliance.NewPipelineAnonymizer(compliance.NewAnonymizer(rules))
	s.logger.Info("compliance enabled", "profile", s.config.ComplianceProfile)
	return nil
}

// effectiveAnonymizer returns the anonymizer that must guard arandu-owned LLM
// calls, or nil when compliance is disabled. A host-supplied prompt engine owns
// its anonymizer, so it is consulted when arandu did not build one.
func (s *Server) effectiveAnonymizer() corecompliance.Anonymizer {
	if s.config.ComplianceProfile == "" {
		return nil
	}
	if s.complianceAnonymizer != nil {
		return s.complianceAnonymizer
	}
	if s.config.promptEngine != nil {
		return s.config.promptEngine.Anonymizer()
	}
	return nil
}

// wireLearning rejects WithLearning because this pipeline never produces
// learnable output.
//
// The learning executor consumes LearningResult.StanceUpdates, PersonaAdjust
// and LearningSummary. No stage in the facade populates them: GatewayGenerator
// fills only ReplyText and Completion, no Classifier stage is wired, and
// learning.convertToObservations ignores Classification and ChannelID. Every
// turn therefore reaches DefaultLearningExecutor.Execute with zero observations,
// which returns immediately. Wiring a dispatcher anyway would log "learning
// system enabled" and store nothing, so the option fails at wire time instead.
//
// The same empty LearningResult reaches the dispatcher in apps/agentd, which
// wires learning directly; this refusal covers the facade only.
func (s *Server) wireLearning() error {
	if !s.config.LearningEnabled {
		return nil
	}
	return fmt.Errorf(
		"arandu: WithLearning cannot be enabled: the pipeline produces an empty LearningResult " +
			"(GatewayGenerator sets no StanceUpdates or InternalMonologue, no Classifier is wired, " +
			"and learning.convertToObservations ignores Classification), so the learning executor " +
			"receives zero observations on every turn and stores nothing; remove WithLearning until " +
			"the generator emits learnable output",
	)
}
