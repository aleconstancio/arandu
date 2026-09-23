package share

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sync"
	"time"

	"github.com/urupedev/arandu/v2/behavior/session"
)

// Link represents a shareable conversation link.
type Link struct {
	ID             string    `json:"id"`
	SessionID      string    `json:"session_id"`
	OrganizationID string    `json:"organization_id,omitempty"`
	URL            string    `json:"url"`
	Secret         string    `json:"secret,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

// Service manages conversation sharing.
type Service interface {
	Create(ctx context.Context, sessionID string) (*Link, error)
	Get(id string) (*Link, error)
	Delete(id string) error
	List() []Link
	Export(ctx context.Context, id string, store session.Store) (*ShareData, error)
}

// InMemoryService is an in-memory share service.
type InMemoryService struct {
	mu      sync.RWMutex
	links   map[string]*Link
	baseURL string
}

// NewService creates a share service.
func NewService(baseURL string) *InMemoryService {
	return &InMemoryService{
		links:   make(map[string]*Link),
		baseURL: baseURL,
	}
}

func (s *InMemoryService) Create(_ context.Context, sessionID string) (*Link, error) {
	return s.CreateTenant(context.Background(), "default", sessionID)
}

func (s *InMemoryService) CreateTenant(_ context.Context, orgID, sessionID string) (*Link, error) {
	id := generateID()
	secret := generateID()

	if orgID == "" {
		orgID = "default"
	}

	link := &Link{
		ID:             id,
		SessionID:      sessionID,
		OrganizationID: orgID,
		URL:            fmt.Sprintf("%s/shared/%s", s.baseURL, id),
		Secret:         secret,
		CreatedAt:      time.Now(),
	}

	s.mu.Lock()
	s.links[id] = link
	s.mu.Unlock()

	return link, nil
}

func (s *InMemoryService) Get(id string) (*Link, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	link, ok := s.links[id]
	if !ok {
		return nil, fmt.Errorf("share link not found: %s", id)
	}
	return link, nil
}

func (s *InMemoryService) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.links[id]; !ok {
		return fmt.Errorf("share link not found: %s", id)
	}
	delete(s.links, id)
	return nil
}

func (s *InMemoryService) List() []Link {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]Link, 0, len(s.links))
	for _, link := range s.links {
		result = append(result, *link)
	}
	return result
}

func (s *InMemoryService) Export(ctx context.Context, id string, store session.Store) (*ShareData, error) {
	link, err := s.Get(id)
	if err != nil {
		return nil, err
	}

	data := &ShareData{Link: link}

	orgID := link.OrganizationID
	if orgID == "" {
		orgID = "default"
	}
	sesh, err := store.Get(ctx, orgID, link.SessionID)
	if err == nil {
		data.Session = sesh
		for _, turn := range sesh.Turns {
			data.Messages = append(data.Messages, TurnData{
				Role:    turn.Role,
				Content: turn.Content,
			})
		}
	}

	return data, nil
}

func generateID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// ShareData is the data exported for a shared conversation.
type ShareData struct {
	Link     *Link            `json:"link"`
	Session  *session.Session `json:"session,omitempty"`
	Messages []TurnData       `json:"messages,omitempty"`
}

// TurnData is a simplified turn for sharing.
type TurnData struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}
