package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/aleconstancio/probat"
	"github.com/aleconstancio/probat/engine"
)

func (s *Server) handleRegisterEvidence(w http.ResponseWriter, r *http.Request, scope probat.Scope) {
	if s.cfg.Engine == nil {
		writeError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "probat engine not configured")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var ev probat.Evidence
	if err := json.NewDecoder(r.Body).Decode(&ev); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", err.Error())
		return
	}
	ev.Scope = scope
	out, err := s.cfg.Engine.RegisterEvidence(r.Context(), ev)
	if err != nil {
		mapRunError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, out)
}

func (s *Server) handleCommitArtifact(w http.ResponseWriter, r *http.Request, scope probat.Scope) {
	if s.cfg.Engine == nil {
		writeError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "probat engine not configured")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req engine.CommitArtifactRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", err.Error())
		return
	}
	req.WorkID = r.PathValue("id")
	res, err := s.cfg.Engine.CommitArtifact(r.Context(), scope, req)
	if err != nil {
		mapRunError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

func (s *Server) handlePropose(w http.ResponseWriter, r *http.Request, scope probat.Scope) {
	if s.cfg.Engine == nil {
		writeError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "probat engine not configured")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var prop probat.Proposal
	if err := json.NewDecoder(r.Body).Decode(&prop); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", err.Error())
		return
	}
	prop.WorkID = r.PathValue("id")
	dec, err := s.cfg.Engine.Propose(r.Context(), scope, prop)
	if err != nil {
		mapRunError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, dec)
}

func (s *Server) handleGetDecision(w http.ResponseWriter, r *http.Request, scope probat.Scope) {
	if s.cfg.Engine == nil {
		writeError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "probat engine not configured")
		return
	}
	dec, err := s.cfg.Engine.GetDecision(r.Context(), scope, r.PathValue("id"))
	if err != nil {
		mapRunError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dec)
}

func (s *Server) handleApproveDecision(w http.ResponseWriter, r *http.Request, scope probat.Scope) {
	if s.cfg.Engine == nil {
		writeError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "probat engine not configured")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var in engine.ApprovalInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", err.Error())
		return
	}
	in.DecisionID = r.PathValue("id")
	dec, err := s.cfg.Engine.Approve(r.Context(), scope, in)
	if err != nil {
		mapRunError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dec)
}

func (s *Server) handleWorkAudit(w http.ResponseWriter, r *http.Request, scope probat.Scope) {
	if s.cfg.Engine == nil {
		writeError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "probat engine not configured")
		return
	}
	bundle, err := s.cfg.Engine.ExportBundle(r.Context(), scope, r.PathValue("id"))
	if err != nil {
		mapRunError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, bundle)
}
