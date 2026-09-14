package skill

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Info describes a discovered skill.
type Info struct {
	Name          string `json:"name"`
	Description   string `json:"description,omitempty"`
	Location      string `json:"location"`
	Content       string `json:"content,omitempty"`
	UserInvocable bool   `json:"user_invocable"`
	Source        string `json:"source"` // "global", "project"
}

// Service discovers and manages agent skills.
type Service interface {
	List() []Info
	Get(name string) (*Info, error)
	Load(name string) (string, error)
}

// FileService discovers skills from filesystem directories.
type FileService struct {
	mu     sync.RWMutex
	skills map[string]*Info
	dirs   []string
	loaded bool
}

// NewFileService creates a skill service that discovers from directories.
func NewFileService(dirs ...string) *FileService {
	return &FileService{
		skills: make(map[string]*Info),
		dirs:   dirs,
	}
}

func (s *FileService) List() []Info {
	s.ensureLoaded()
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]Info, 0, len(s.skills))
	for _, info := range s.skills {
		result = append(result, *info)
	}
	return result
}

func (s *FileService) Get(name string) (*Info, error) {
	s.ensureLoaded()
	s.mu.RLock()
	defer s.mu.RUnlock()

	info, ok := s.skills[name]
	if !ok {
		return nil, fmt.Errorf("skill not found: %s", name)
	}
	return info, nil
}

func (s *FileService) Load(name string) (string, error) {
	info, err := s.Get(name)
	if err != nil {
		return "", err
	}
	if info.Content != "" {
		return info.Content, nil
	}

	data, err := os.ReadFile(info.Location)
	if err != nil {
		return "", fmt.Errorf("read skill %s: %w", name, err)
	}
	return string(data), nil
}

func (s *FileService) ensureLoaded() {
	s.mu.Lock()
	if s.loaded {
		s.mu.Unlock()
		return
	}
	s.mu.Unlock()

	// Discover skills without holding the lock
	discovered := make(map[string]*Info)
	for _, dir := range s.dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			name := entry.Name()
			if !strings.HasSuffix(name, ".md") {
				continue
			}
			skillName := strings.TrimSuffix(name, ".md")
			path := filepath.Join(dir, name)

			info := &Info{
				Name:     skillName,
				Location: path,
			}

			data, err := os.ReadFile(path)
			if err == nil {
				content := string(data)
				lines := strings.SplitN(content, "\n", 10)
				for _, line := range lines {
					line = strings.TrimSpace(line)
					if strings.HasPrefix(line, "# ") && info.Description == "" {
						info.Description = strings.TrimPrefix(line, "# ")
					}
					if strings.Contains(line, "user-invocable: true") {
						info.UserInvocable = true
					}
				}
			}

			discovered[skillName] = info
		}
	}

	// Now acquire lock and swap in discovered skills
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.loaded {
		s.skills = discovered
		s.loaded = true
	}
}
