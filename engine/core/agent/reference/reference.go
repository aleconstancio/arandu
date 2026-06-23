package reference

import (
	"fmt"
	"sync"
)

// Source describes where a reference comes from.
type Source interface {
	Type() string
}

// LocalSource is a reference to a local directory.
type LocalSource struct {
	Path        string
	Description string
}

func (s LocalSource) Type() string { return "local" }

// GitSource is a reference to a git repository.
type GitSource struct {
	Repository  string
	Branch      string
	Description string
}

func (s GitSource) Type() string { return "git" }

// Info describes an available reference.
type Info struct {
	Name        string
	Path        string
	Description string
	Source      Source
}

// Service manages external code references.
type Service interface {
	// List returns all registered references.
	List() []Info
	// Add registers a new reference.
	Add(name string, source Source) error
	// Remove unregisters a reference.
	Remove(name string) error
	// GetPath returns the filesystem path for a reference.
	GetPath(name string) (string, error)
}

// InMemoryService is a thread-safe in-memory reference service.
type InMemoryService struct {
	mu         sync.RWMutex
	references map[string]*Info
}

// NewService creates a new reference service.
func NewService() *InMemoryService {
	return &InMemoryService{
		references: make(map[string]*Info),
	}
}

func (s *InMemoryService) List() []Info {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]Info, 0, len(s.references))
	for _, ref := range s.references {
		result = append(result, *ref)
	}
	return result
}

func (s *InMemoryService) Add(name string, source Source) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	var path, desc string
	switch src := source.(type) {
	case LocalSource:
		path = src.Path
		desc = src.Description
	case GitSource:
		path = fmt.Sprintf("[git] %s@%s", src.Repository, src.Branch)
		desc = src.Description
	default:
		return fmt.Errorf("unknown source type")
	}

	s.references[name] = &Info{
		Name:        name,
		Path:        path,
		Description: desc,
		Source:      source,
	}
	return nil
}

func (s *InMemoryService) Remove(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.references[name]; !ok {
		return fmt.Errorf("reference not found: %s", name)
	}
	delete(s.references, name)
	return nil
}

func (s *InMemoryService) GetPath(name string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	ref, ok := s.references[name]
	if !ok {
		return "", fmt.Errorf("reference not found: %s", name)
	}
	return ref.Path, nil
}
