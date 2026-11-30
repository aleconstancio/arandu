package httpapi

import (
	"encoding/hex"
	"encoding/json"
	"net/http"
	"time"

	"github.com/aleconstancio/probat"
	"github.com/aleconstancio/probat/jcs"
	"github.com/aleconstancio/probat/memory"
	"github.com/aleconstancio/probat/run"
)

// AuditBundle is a self-contained compliance dossier for a single durable run,
// combining run state, checkpoints, ordered event log, HITL approvals, versioned
// artifacts, and recalled epistemic claims hashed canonically via RFC 8785 JCS.
type AuditBundle struct {
	Run          *run.Run         `json:"run"`
	Checkpoints  []run.Checkpoint `json:"checkpoints"`
	Events       []run.Event      `json:"events"`
	Approvals    []run.Approval   `json:"approvals,omitempty"`
	Artifacts    []run.Artifact   `json:"artifacts,omitempty"`
	Claims       []memory.Claim   `json:"claims,omitempty"`
	BundleSHA256 string           `json:"bundle_sha256"`
	GeneratedAt  time.Time        `json:"generated_at"`
}

// VerifyAuditBundle verifies that BundleSHA256 matches the deterministic JCS digest of the dossier contents.
func VerifyAuditBundle(bundle AuditBundle) bool {
	if bundle.BundleSHA256 == "" || bundle.Run == nil {
		return false
	}
	return hashAuditBundle(bundle.Run, bundle.Checkpoints, bundle.Events, bundle.Approvals, bundle.Artifacts, bundle.Claims) == bundle.BundleSHA256
}

func (s *Server) handleRunAudit(w http.ResponseWriter, r *http.Request, scope probat.Scope) {
	if s.cfg.Runs == nil {
		writeError(w, http.StatusServiceUnavailable, "UNAVAILABLE", "run store not configured")
		return
	}
	runID := r.PathValue("id")
	curRun, err := s.cfg.Runs.Get(r.Context(), scope.TenantID, runID)
	if err != nil {
		mapRunError(w, err)
		return
	}
	cps, err := s.cfg.Runs.ListCheckpoints(r.Context(), scope.TenantID, runID)
	if err != nil {
		mapRunError(w, err)
		return
	}
	events, err := s.cfg.Runs.Events(r.Context(), scope.TenantID, runID, 0)
	if err != nil {
		mapRunError(w, err)
		return
	}
	approvals, err := s.cfg.Runs.ListApprovals(r.Context(), scope.TenantID, runID)
	if err != nil {
		mapRunError(w, err)
		return
	}
	artifacts, err := s.cfg.Runs.ListArtifacts(r.Context(), scope.TenantID, runID)
	if err != nil {
		mapRunError(w, err)
		return
	}

	var claims []memory.Claim
	if s.cfg.Memory != nil {
		refIDs := extractReferencedClaimIDs(events)
		if len(refIDs) > 0 {
			if memBundle, memErr := s.cfg.Memory.QueryMemory(r.Context(), memory.RecallQuery{
				Scope: scope,
				Limit: 10000,
			}); memErr == nil {
				for i := range memBundle.Claims {
					if refIDs[memBundle.Claims[i].ID] {
						claims = append(claims, memBundle.Claims[i])
					}
				}
			}
		}
	}

	bundle := AuditBundle{
		Run:         curRun,
		Checkpoints: cps,
		Events:      events,
		Approvals:   approvals,
		Artifacts:   artifacts,
		Claims:      claims,
		GeneratedAt: time.Now().UTC(),
	}
	bundle.BundleSHA256 = hashAuditBundle(curRun, cps, events, approvals, artifacts, claims)
	writeJSON(w, http.StatusOK, bundle)
}

func extractReferencedClaimIDs(events []run.Event) map[string]bool {
	ids := make(map[string]bool)
	for _, ev := range events {
		if ev.Type != string(probat.EventMemoryRef) || len(ev.Payload) == 0 {
			continue
		}
		var ref probat.MemoryRefPayload
		if err := json.Unmarshal(ev.Payload, &ref); err == nil && ref.ID != "" {
			ids[ref.ID] = true
		}
	}
	return ids
}

func hashAuditBundle(
	r *run.Run,
	cps []run.Checkpoint,
	events []run.Event,
	approvals []run.Approval,
	artifacts []run.Artifact,
	claims []memory.Claim,
) string {
	if len(cps) == 0 {
		cps = nil
	}
	if len(events) == 0 {
		events = nil
	}
	if len(approvals) == 0 {
		approvals = nil
	}
	if len(artifacts) == 0 {
		artifacts = nil
	}
	if len(claims) == 0 {
		claims = nil
	}
	sum, err := jcs.SHA256(struct {
		Run         *run.Run         `json:"run"`
		Checkpoints []run.Checkpoint `json:"checkpoints,omitempty"`
		Events      []run.Event      `json:"events,omitempty"`
		Approvals   []run.Approval   `json:"approvals,omitempty"`
		Artifacts   []run.Artifact   `json:"artifacts,omitempty"`
		Claims      []memory.Claim   `json:"claims,omitempty"`
	}{
		Run:         r,
		Checkpoints: cps,
		Events:      events,
		Approvals:   approvals,
		Artifacts:   artifacts,
		Claims:      claims,
	})
	if err != nil {
		return ""
	}
	return hex.EncodeToString(sum[:])
}
