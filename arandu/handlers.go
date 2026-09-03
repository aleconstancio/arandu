package arandu

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/aleconstancio/arandu/v2/engine/core/agent/acp"
	"github.com/aleconstancio/arandu/v2/engine/core/agent/mode"
	"github.com/aleconstancio/arandu/v2/engine/core/agent/reference"
)

// handlePolicyEvaluate evaluates a policy against an action+resource.
func (s *Server) handlePolicyEvaluate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Action   string `json:"action"`
		Resource string `json:"resource"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, r, NewBadRequestError("invalid request"))
		return
	}

	effect := s.config.PolicyService.Evaluate(req.Action, req.Resource)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"effect": string(effect)})
}

// handleGetMode returns the current agent mode.
func (s *Server) handleGetMode(w http.ResponseWriter, r *http.Request) {
	mode := s.config.ModeService.Current()
	cfg := s.config.ModeService.Config()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"mode":       string(mode),
		"deny_write": cfg.DenyWrite,
		"deny_exec":  cfg.DenyExec,
	})
}

// handleSetMode switches the agent mode.
func (s *Server) handleSetMode(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Mode string `json:"mode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, r, NewBadRequestError("invalid request"))
		return
	}

	if err := s.config.ModeService.Switch(mode.Mode(req.Mode)); err != nil {
		writeError(w, r, NewBadRequestError(err.Error()))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"mode": req.Mode})
}

// handleListSkills returns all available skills.
func (s *Server) handleListSkills(w http.ResponseWriter, r *http.Request) {
	skills := s.config.SkillService.List()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(skills)
}

// handleGetSkill returns a skill's content.
func (s *Server) handleGetSkill(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	content, err := s.config.SkillService.Load(name)
	if err != nil {
		writeError(w, r, NewNotFoundError(err.Error()))
		return
	}
	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte(content))
}

// handleListReferences returns all references.
func (s *Server) handleListReferences(w http.ResponseWriter, r *http.Request) {
	refs := s.config.RefService.List()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(refs)
}

// handleAddReference adds a new reference.
func (s *Server) handleAddReference(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name   string `json:"name"`
		Path   string `json:"path"`
		Type   string `json:"type"`
		Desc   string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, r, NewBadRequestError("invalid request"))
		return
	}

	var source reference.Source
	if req.Type == "git" {
		source = reference.GitSource{Repository: req.Path, Description: req.Desc}
	} else {
		source = reference.LocalSource{Path: req.Path, Description: req.Desc}
	}

	if err := s.config.RefService.Add(req.Name, source); err != nil {
		writeError(w, r, NewInternalError(err.Error()))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "added"})
}

// handleShare creates a share link for a session.
func (s *Server) handleShare(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SessionID string `json:"session_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, r, NewBadRequestError("invalid request"))
		return
	}

	link, err := s.config.ShareService.Create(r.Context(), req.SessionID)
	if err != nil {
		writeError(w, r, NewInternalError(err.Error()))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(link)
}

// handleGetShared returns a shared conversation.
func (s *Server) handleGetShared(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	// Get the share link
	link, err := s.config.ShareService.Get(id)
	if err != nil {
		writeError(w, r, NewNotFoundError(err.Error()))
		return
	}

	// Export the session data
	data, err := s.config.ShareService.Export(r.Context(), id, s.sessionStore)
	if err != nil {
		// If export fails, just return the link
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(link)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

// handleListQuestions returns pending questions.
func (s *Server) handleListQuestions(w http.ResponseWriter, r *http.Request) {
	questions := s.config.QuestionSvc.List()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(questions)
}

// handleReplyQuestion replies to a pending question.
func (s *Server) handleReplyQuestion(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req struct {
		Values []string `json:"values"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, r, NewBadRequestError("invalid request"))
		return
	}

	if err := s.config.QuestionSvc.Reply(id, req.Values); err != nil {
		writeError(w, r, NewInternalError(err.Error()))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "replied"})
}

// handleACP processes ACP JSON-RPC messages.
func (s *Server) handleACP(w http.ResponseWriter, r *http.Request) {
	var raw json.RawMessage
	if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
		writeError(w, r, NewBadRequestError("invalid JSON"))
		return
	}

	type messageHandler interface {
		HandleMessage(ctx context.Context, data []byte) []byte
	}

	if handler, ok := s.config.ACPSvc.(messageHandler); ok {
		resp := handler.HandleMessage(r.Context(), raw)
		w.Header().Set("Content-Type", "application/json")
		w.Write(resp)
		return
	}

	resp := &acp.Message{
		JSONRPC: "2.0",
		Error:   &acp.Error{Code: -32601, Message: "ACP handler not available"},
	}
	out, _ := json.Marshal(resp)
	w.Header().Set("Content-Type", "application/json")
	w.Write(out)
}
