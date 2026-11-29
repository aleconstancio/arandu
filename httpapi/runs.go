package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/aleconstancio/arandu"
	"github.com/aleconstancio/arandu/run"
)

func (s *Server) handleCreateRun(w http.ResponseWriter, r *http.Request, scope arandu.Scope) {
	if s.cfg.Runs == nil {
		writeError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "run store not configured")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req run.CreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", err.Error())
		return
	}
	if req.TenantID != "" && req.TenantID != scope.TenantID {
		writeError(w, http.StatusForbidden, "TENANT_MISMATCH", "body tenant_id mismatches authenticated scope")
		return
	}
	req.TenantID = scope.TenantID
	if hdr := r.Header.Get("Idempotency-Key"); hdr != "" {
		if req.IdempotencyKey != "" && req.IdempotencyKey != hdr {
			writeError(w, http.StatusBadRequest, "IDEMPOTENCY_MISMATCH", "header and body idempotency keys differ")
			return
		}
		req.IdempotencyKey = hdr
	}

	res, err := s.cfg.Runs.Create(r.Context(), &req)
	if err != nil {
		mapRunError(w, err)
		return
	}
	status := http.StatusCreated
	if !res.Created {
		status = http.StatusOK
		w.Header().Set("Idempotency-Replayed", "true")
	}
	writeJSON(w, status, res.Run)
}

func (s *Server) handleGetRun(w http.ResponseWriter, r *http.Request, scope arandu.Scope) {
	if s.cfg.Runs == nil {
		writeError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "run store not configured")
		return
	}
	got, err := s.cfg.Runs.Get(r.Context(), scope.TenantID, r.PathValue("id"))
	if err != nil {
		mapRunError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, got)
}

func (s *Server) handleCancelRun(w http.ResponseWriter, r *http.Request, scope arandu.Scope) {
	if s.cfg.Runs == nil {
		writeError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "run store not configured")
		return
	}
	got, err := s.cfg.Runs.Cancel(r.Context(), scope.TenantID, r.PathValue("id"))
	if err != nil {
		mapRunError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, got)
}

func (s *Server) handleResumeRun(w http.ResponseWriter, r *http.Request, scope arandu.Scope) {
	if s.cfg.Runs == nil {
		writeError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "run store not configured")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req run.ResumeRequest
	if err := decodeOptionalJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", err.Error())
		return
	}
	got, err := s.cfg.Runs.Resume(r.Context(), scope.TenantID, r.PathValue("id"), req)
	if err != nil {
		mapRunError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, got)
}

func (s *Server) handleForkRun(w http.ResponseWriter, r *http.Request, scope arandu.Scope) {
	if s.cfg.Runs == nil {
		writeError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "run store not configured")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var body struct {
		CheckpointID string          `json:"checkpoint_id"`
		WorkID       string          `json:"work_id,omitempty"`
		Kind         string          `json:"kind,omitempty"`
		State        json.RawMessage `json:"state,omitempty"`
		MaxAttempts  int             `json:"max_attempts,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", err.Error())
		return
	}
	forked, err := s.cfg.Runs.Fork(r.Context(), scope.TenantID, r.PathValue("id"), body.CheckpointID, run.ForkRequest{
		WorkID:      body.WorkID,
		Kind:        body.Kind,
		State:       body.State,
		MaxAttempts: body.MaxAttempts,
	})
	if err != nil {
		mapRunError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, forked)
}

func (s *Server) handleListCheckpoints(w http.ResponseWriter, r *http.Request, scope arandu.Scope) {
	if s.cfg.Runs == nil {
		writeError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "run store not configured")
		return
	}
	cps, err := s.cfg.Runs.ListCheckpoints(r.Context(), scope.TenantID, r.PathValue("id"))
	if err != nil {
		mapRunError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, cps)
}

func (s *Server) handleListArtifacts(w http.ResponseWriter, r *http.Request, scope arandu.Scope) {
	if s.cfg.Runs == nil {
		writeError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "run store not configured")
		return
	}
	arts, err := s.cfg.Runs.ListArtifacts(r.Context(), scope.TenantID, r.PathValue("id"))
	if err != nil {
		mapRunError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, arts)
}

func (s *Server) handleGetArtifact(w http.ResponseWriter, r *http.Request, scope arandu.Scope) {
	if s.cfg.Runs == nil {
		writeError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "run store not configured")
		return
	}
	art, err := s.cfg.Runs.GetArtifact(r.Context(), scope.TenantID, r.PathValue("id"), r.PathValue("artifact_id"))
	if err != nil {
		mapRunError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, art)
}

func (s *Server) handleRunAction(w http.ResponseWriter, r *http.Request, scope arandu.Scope) {
	if s.cfg.Runs == nil {
		writeError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "run store not configured")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var body struct {
		Type       string             `json:"type"`
		ApprovalID string             `json:"approval_id,omitempty"`
		Note       string             `json:"note,omitempty"`
		Patch      *arandu.StatePatch `json:"patch,omitempty"`
		Payload    json.RawMessage    `json:"payload,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", err.Error())
		return
	}
	runID := r.PathValue("id")
	switch body.Type {
	case "approve_tool", "reject_tool":
		got, err := s.cfg.Runs.SubmitApproval(r.Context(), scope.TenantID, runID, run.ApprovalDecision{
			ApprovalID: body.ApprovalID,
			Approved:   body.Type == "approve_tool",
			DecidedBy:  scope.ActorID,
			Note:       body.Note,
		})
		if err != nil {
			mapRunError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, got)
	case "patch_state":
		if body.Patch == nil {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "patch is required")
			return
		}
		ver, state, err := s.cfg.Runs.PatchState(r.Context(), scope.TenantID, runID, *body.Patch)
		if err != nil {
			mapRunError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"version": ver, "state": state})
	case "steer":
		ev, err := s.cfg.Runs.AppendEvent(r.Context(), scope.TenantID, &run.Event{
			RunID:   runID,
			Type:    "run.steer",
			Payload: body.Payload,
		})
		if err != nil {
			mapRunError(w, err)
			return
		}
		writeJSON(w, http.StatusAccepted, ev)
	case "cancel":
		got, err := s.cfg.Runs.Cancel(r.Context(), scope.TenantID, runID)
		if err != nil {
			mapRunError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, got)
	default:
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "unsupported action type")
	}
}

func (s *Server) handleRunEvents(w http.ResponseWriter, r *http.Request, scope arandu.Scope) {
	if s.cfg.Runs == nil {
		writeError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "run store not configured")
		return
	}
	runID := r.PathValue("id")
	afterSeq := parseAfterSequence(r)

	events, err := s.cfg.Runs.Events(r.Context(), scope.TenantID, runID, afterSeq)
	if err != nil {
		mapRunError(w, err)
		return
	}

	if r.URL.Query().Get("format") == "json" || strings.Contains(r.Header.Get("Accept"), "application/json") {
		nextSeq := afterSeq
		if len(events) > 0 {
			nextSeq = events[len(events)-1].Sequence
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"run_id":        runID,
			"events":        events,
			"next_sequence": nextSeq,
			"has_more":      false,
		})
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	flusher, _ := w.(http.Flusher)
	lastSeq := afterSeq
	emitBatch := func(batch []run.Event) {
		for _, ev := range batch {
			frame := arandu.Event{
				ID:        ev.ID,
				Seq:       ev.Sequence,
				RunID:     ev.RunID,
				Type:      arandu.EventType(ev.Type),
				Payload:   ev.Payload,
				Timestamp: ev.CreatedAt,
			}
			raw, mErr := json.Marshal(frame)
			if mErr != nil {
				continue
			}
			_, _ = fmt.Fprintf(w, "id: %d\nevent: %s\ndata: %s\n\n", ev.Sequence, ev.Type, raw)
			if ev.Sequence > lastSeq {
				lastSeq = ev.Sequence
			}
		}
		if flusher != nil {
			flusher.Flush()
		}
	}

	emitBatch(events)
	if r.URL.Query().Get("follow") != "true" {
		return
	}

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		cur, getErr := s.cfg.Runs.Get(r.Context(), scope.TenantID, runID)
		if getErr != nil {
			return
		}
		if cur.Status.Terminal() {
			// Drain any final events written alongside the terminal transition.
			if nextEvents, listErr := s.cfg.Runs.Events(r.Context(), scope.TenantID, runID, lastSeq); listErr == nil && len(nextEvents) > 0 {
				emitBatch(nextEvents)
			}
			return
		}
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
			nextEvents, listErr := s.cfg.Runs.Events(r.Context(), scope.TenantID, runID, lastSeq)
			if listErr == nil && len(nextEvents) > 0 {
				emitBatch(nextEvents)
			}
		}
	}
}

func parseAfterSequence(r *http.Request) int64 {
	var best int64
	if raw := r.URL.Query().Get("after_sequence"); raw != "" {
		if v, err := strconv.ParseInt(raw, 10, 64); err == nil && v > best {
			best = v
		}
	}
	if raw := r.Header.Get("Last-Event-ID"); raw != "" {
		if v, err := strconv.ParseInt(raw, 10, 64); err == nil && v > best {
			best = v
		}
	}
	return best
}

func (s *Server) handleMemoryDigest(w http.ResponseWriter, r *http.Request, scope arandu.Scope) {
	if s.cfg.Digest == nil {
		writeError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "digest sink not configured")
		return
	}
	items, err := s.cfg.Digest.PendingArbitrations(r.Context(), scope, 20)
	if err != nil {
		mapRunError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) handleRevokeEvidence(w http.ResponseWriter, r *http.Request, scope arandu.Scope) {
	if s.cfg.Memory == nil {
		writeError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "memory store not configured")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var body struct {
		RevokingEvidenceID string `json:"revoking_evidence_id,omitempty"`
	}
	if err := decodeOptionalJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", err.Error())
		return
	}
	rep, err := s.cfg.Memory.RevokeEvidence(r.Context(), scope, r.PathValue("id"), body.RevokingEvidenceID)
	if err != nil {
		mapRunError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, rep)
}

func decodeOptionalJSON(r *http.Request, dst any) error {
	if r.Body == nil || r.ContentLength == 0 {
		return nil
	}
	err := json.NewDecoder(r.Body).Decode(dst)
	if errors.Is(err, io.EOF) {
		return nil
	}
	return err
}
