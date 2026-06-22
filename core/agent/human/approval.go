package human

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type ApprovalGate struct {
	mu       sync.RWMutex
	requests map[string]*ApprovalRequest
	timeout  time.Duration
}

func NewApprovalGate(timeout time.Duration) *ApprovalGate {
	return &ApprovalGate{
		requests: make(map[string]*ApprovalRequest),
		timeout:  timeout,
	}
}

func (g *ApprovalGate) RequestApproval(ctx context.Context, req *ApprovalRequest) (*ApprovalResponse, error) {
	req.Status = HITLPending
	req.CreatedAt = time.Now()
	req.done = make(chan ApprovalResponse, 1)
	g.mu.Lock()
	g.requests[req.ID] = req
	g.mu.Unlock()

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case resp := <-req.done:
		return &resp, nil
	case <-time.After(g.timeout):
		g.mu.Lock()
		req.Status = HITLTimeout
		g.mu.Unlock()
		return &ApprovalResponse{Status: HITLTimeout}, fmt.Errorf("approval timeout for %s", req.ID)
	}
}

func (g *ApprovalGate) Approve(requestID string, response ApprovalResponse) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	req, ok := g.requests[requestID]
	if !ok {
		return fmt.Errorf("request %s not found", requestID)
	}
	if req.Status != HITLPending {
		return fmt.Errorf("request %s is not pending", requestID)
	}
	now := time.Now()
	req.Status = response.Status
	req.CreatedAt = now
	req.done <- response
	return nil
}

func (g *ApprovalGate) GetPending() []*ApprovalRequest {
	g.mu.RLock()
	defer g.mu.RUnlock()
	var pending []*ApprovalRequest
	for _, req := range g.requests {
		if req.Status == HITLPending {
			pending = append(pending, req)
		}
	}
	return pending
}