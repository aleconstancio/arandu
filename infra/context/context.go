package context

import (
	"os"
	"path/filepath"
	"strings"
)

// Service loads global and project context files.
type Service interface {
	// LoadGlobal loads global context from ~/.config/arandu/ARANDU.md and ~/.config/AGENTS.md.
	LoadGlobal() string
	// LoadProject loads project context from AGENTS.md in the working directory.
	LoadProject(workDir string) string
	// LoadAll loads all available context files.
	LoadAll(workDir string) string
}

// FileService loads context from the filesystem.
type FileService struct {
	globalPaths  []string
	projectPaths []string
}

// NewService creates a context service with default paths.
func NewService() *FileService {
	home, _ := os.UserHomeDir()

	globalPaths := []string{}
	if home != "" {
		globalPaths = append(globalPaths,
			filepath.Join(home, ".config", "arandu", "ARANDU.md"),
			filepath.Join(home, ".config", "AGENTS.md"),
		)
	}

	return &FileService{
		globalPaths: globalPaths,
		projectPaths: []string{
			"AGENTS.md",
			"THOTH.md",
			"CRUSH.md",
		},
	}
}

func (s *FileService) LoadGlobal() string {
	var parts []string
	for _, path := range s.globalPaths {
		data, err := os.ReadFile(path)
		if err == nil {
			parts = append(parts, string(data))
		}
	}
	return strings.Join(parts, "\n\n")
}

func (s *FileService) LoadProject(workDir string) string {
	var parts []string
	for _, name := range s.projectPaths {
		path := filepath.Join(workDir, name)
		data, err := os.ReadFile(path)
		if err == nil {
			parts = append(parts, string(data))
		}
	}
	return strings.Join(parts, "\n\n")
}

func (s *FileService) LoadAll(workDir string) string {
	global := s.LoadGlobal()
	project := s.LoadProject(workDir)

	var parts []string
	if global != "" {
		parts = append(parts, "# Global Instructions\n\n"+global)
	}
	if project != "" {
		parts = append(parts, "# Project Instructions\n\n"+project)
	}
	return strings.Join(parts, "\n\n")
}
