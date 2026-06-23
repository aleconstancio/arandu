package talos

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/aleconstancio/talos/engine/core/agent/orchestrate"
)

// OrchestrateRequest is the request body for the orchestrate endpoint.
type OrchestrateRequest struct {
	Message string `json:"message"`
}

// OrchestrateResponse is the response body for the orchestrate endpoint.
type OrchestrateResponse struct {
	Primary     string                         `json:"primary"`
	AgentStates map[string]string              `json:"agent_states,omitempty"`
	Trace       []orchestrate.TraceEntry       `json:"trace,omitempty"`
	Metadata    map[string]any                 `json:"metadata,omitempty"`
}

// handleOrchestrate runs a message through the configured orchestrator.
func (s *Server) handleOrchestrate(w http.ResponseWriter, r *http.Request) {
	if s.config.Orchestrator == nil {
		writeError(w, NewBadRequestError("no orchestrator configured"))
		return
	}

	var req OrchestrateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, NewBadRequestError("invalid request"))
		return
	}

	if req.Message == "" {
		writeError(w, NewBadRequestError("message is required"))
		return
	}

	state := orchestrate.NewSharedState(req.Message)
	result, err := s.config.Orchestrator.Run(r.Context(), state)
	if err != nil {
		writeError(w, NewInternalError("orchestration failed"))
		return
	}

	resp := OrchestrateResponse{
		Trace:    result.Trace,
		Metadata: result.Metadata,
	}

	if result.Primary != nil {
		resp.Primary = result.Primary.Generated.ReplyText
	}

	if result.AgentResults != nil {
		resp.AgentStates = make(map[string]string, len(result.AgentResults))
		for name, tr := range result.AgentResults {
			if tr.Generated != nil {
				resp.AgentStates[name] = tr.Generated.ReplyText
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// StreamOrchestrateRequest is the request for streaming orchestration.
type StreamOrchestrateRequest struct {
	Message string `json:"message"`
}

// handleStreamOrchestrate streams orchestration results via SSE.
func (s *Server) handleStreamOrchestrate(w http.ResponseWriter, r *http.Request) {
	if s.config.Orchestrator == nil {
		writeError(w, NewBadRequestError("no orchestrator configured"))
		return
	}

	var req StreamOrchestrateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, NewBadRequestError("invalid request"))
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, NewInternalError("streaming not supported"))
		return
	}

	state := orchestrate.NewSharedState(req.Message)
	result, err := s.config.Orchestrator.Run(r.Context(), state)
	if err != nil {
		s.writeSSE(w, flusher, "error", map[string]string{"message": err.Error()})
		return
	}

	if result.Primary != nil {
		s.writeSSE(w, flusher, "primary", map[string]string{
			"text": result.Primary.Generated.ReplyText,
		})
	}

	if result.AgentResults != nil {
		agentStates := make(map[string]string, len(result.AgentResults))
		for name, tr := range result.AgentResults {
			if tr.Generated != nil {
				agentStates[name] = tr.Generated.ReplyText
			}
		}
		s.writeSSE(w, flusher, "agents", agentStates)
	}

	s.writeSSE(w, flusher, "done", map[string]any{
		"trace":    result.Trace,
		"metadata": result.Metadata,
	})
}

// Orchestrate is a Go library method for running orchestration programmatically.
func (s *Server) Orchestrate(ctx context.Context, message string) (*OrchestrateResponse, error) {
	if s.config.Orchestrator == nil {
		return nil, NewBadRequestError("no orchestrator configured")
	}

	state := orchestrate.NewSharedState(message)
	result, err := s.config.Orchestrator.Run(ctx, state)
	if err != nil {
		return nil, err
	}

	resp := &OrchestrateResponse{
		Trace:    result.Trace,
		Metadata: result.Metadata,
	}

	if result.Primary != nil {
		resp.Primary = result.Primary.Generated.ReplyText
	}

	if result.AgentResults != nil {
		resp.AgentStates = make(map[string]string, len(result.AgentResults))
		for name, tr := range result.AgentResults {
			if tr.Generated != nil {
				resp.AgentStates[name] = tr.Generated.ReplyText
			}
		}
	}

	return resp, nil
}
