package mode

import "sync"

// Mode represents the current agent operation mode.
type Mode string

const (
	ModePlan  Mode = "plan"
	ModeBuild Mode = "build"
)

// ModeConfig defines what's allowed in each mode.
type ModeConfig struct {
	Mode         Mode
	AllowedTools []string // tools allowed in this mode (empty = all allowed)
	DenyWrite    bool     // deny file write operations
	DenyExec     bool     // deny shell execution
}

var (
	planMode = ModeConfig{
		Mode:         ModePlan,
		AllowedTools: []string{"read_file", "glob", "grep", "diagnostics", "skill", "question", "todowrite", "websearch", "webfetch"},
		DenyWrite:    true,
		DenyExec:     true,
	}

	buildMode = ModeConfig{
		Mode: ModeBuild,
		// All tools allowed
	}
)

// Service manages the current agent mode.
type Service interface {
	// Current returns the current mode.
	Current() Mode
	// Switch changes the mode.
	Switch(mode Mode) error
	// IsAllowed checks if a tool is allowed in the current mode.
	IsAllowed(toolName string) bool
	// Config returns the config for the current mode.
	Config() ModeConfig
}

// InMemoryService is a thread-safe in-memory mode service.
type InMemoryService struct {
	mu       sync.RWMutex
	current  Mode
	configs  map[Mode]ModeConfig
}

// NewService creates a mode service with the given initial mode.
func NewService(initial Mode) *InMemoryService {
	configs := map[Mode]ModeConfig{
		ModePlan:  planMode,
		ModeBuild: buildMode,
	}
	if initial == "" {
		initial = ModeBuild
	}
	return &InMemoryService{
		current: initial,
		configs: configs,
	}
}

func (s *InMemoryService) Current() Mode {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.current
}

func (s *InMemoryService) Switch(mode Mode) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.configs[mode]; !ok {
		return fmt.Errorf("unknown mode: %s", mode)
	}
	s.current = mode
	return nil
}

func (s *InMemoryService) IsAllowed(toolName string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	cfg, ok := s.configs[s.current]
	if !ok {
		return true
	}

	// If tool list is empty, all tools are allowed
	if len(cfg.AllowedTools) == 0 {
		return true
	}

	for _, allowed := range cfg.AllowedTools {
		if allowed == toolName {
			return true
		}
	}
	return false
}

func (s *InMemoryService) Config() ModeConfig {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.configs[s.current]
}
