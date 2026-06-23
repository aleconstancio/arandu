package mode

import (
	"fmt"
	"sync"
)

// Mode represents the current agent operation mode.
type Mode string

const (
	ModePlan  Mode = "plan"
	ModeBuild Mode = "build"
)

// ModeConfig defines what's allowed in each mode.
type ModeConfig struct {
	Mode         Mode
	AllowedTools []string
	DenyWrite    bool
	DenyExec     bool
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
	}
)

// Service manages the current agent mode.
type Service interface {
	Current() Mode
	Switch(mode Mode) error
	IsAllowed(toolName string) bool
	Config() ModeConfig
}

// InMemoryService is a thread-safe in-memory mode service.
type InMemoryService struct {
	mu      sync.RWMutex
	current Mode
	configs map[Mode]ModeConfig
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

// writeTools are tools that modify files.
var writeTools = map[string]bool{
	"write_file": true, "edit_file": true, "bash": true, "patch": true,
}

// execTools are tools that execute shell commands.
var execTools = map[string]bool{
	"bash": true,
}

func (s *InMemoryService) IsAllowed(toolName string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	cfg, ok := s.configs[s.current]
	if !ok {
		return true
	}

	if cfg.DenyWrite && writeTools[toolName] {
		return false
	}
	if cfg.DenyExec && execTools[toolName] {
		return false
	}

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
