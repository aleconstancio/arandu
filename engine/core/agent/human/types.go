package human

import "time"

type HITLStatus string

const (
    HITLPending  HITLStatus = "pending"
    HITLApproved HITLStatus = "approved"
    HITLRejected HITLStatus = "rejected"
    HITLTimeout  HITLStatus = "timeout"
)

type ApprovalRequest struct {
    ID        string         `json:"id"`
    AgentName string         `json:"agent_name"`
    Prompt    string         `json:"prompt"`
    Context   map[string]any `json:"context,omitempty"`
    Status    HITLStatus     `json:"status"`
    CreatedAt time.Time      `json:"created_at"`
    done      chan ApprovalResponse
}

type ApprovalResponse struct {
    Status   HITLStatus `json:"status"`
    Comment  string     `json:"comment,omitempty"`
    Reviewer string     `json:"reviewer"`
}