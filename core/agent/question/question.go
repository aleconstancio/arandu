package question

import (
	"fmt"
	"sync"
	"time"
)

// Option is a multiple-choice option for a question.
type Option struct {
	Label       string `json:"label"`
	Description string `json:"description"`
}

// Info describes a question to ask the user.
type Info struct {
	ID       string   `json:"id"`
	Question string   `json:"question"`
	Header   string   `json:"header"`
	Options  []Option `json:"options"`
	Multiple bool     `json:"multiple"`
	Custom   bool     `json:"custom"`
}

// Service manages interactive questions.
type Service interface {
	Ask(info Info) ([]string, error)
	Reply(requestID string, values []string) error
	List() []Info
}

// ChanService is a channel-based question service.
type ChanService struct {
	mu      sync.Mutex
	pending map[string]chan []string
	infos   map[string]Info
}

// NewService creates a new question service.
func NewService() *ChanService {
	return &ChanService{
		pending: make(map[string]chan []string),
		infos:   make(map[string]Info),
	}
}

func (s *ChanService) Ask(info Info) ([]string, error) {
	ch := make(chan []string, 1)

	s.mu.Lock()
	s.pending[info.ID] = ch
	s.infos[info.ID] = info
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		delete(s.pending, info.ID)
		delete(s.infos, info.ID)
		s.mu.Unlock()
	}()

	select {
	case values := <-ch:
		return values, nil
	case <-time.After(5 * time.Minute):
		return nil, fmt.Errorf("question timed out")
	}
}

func (s *ChanService) Reply(requestID string, values []string) error {
	s.mu.Lock()
	ch, ok := s.pending[requestID]
	s.mu.Unlock()

	if !ok {
		return fmt.Errorf("no pending question: %s", requestID)
	}

	ch <- values
	return nil
}

func (s *ChanService) List() []Info {
	s.mu.Lock()
	defer s.mu.Unlock()

	result := make([]Info, 0, len(s.infos))
	for _, info := range s.infos {
		result = append(result, info)
	}
	return result
}
