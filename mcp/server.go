// Package mcp implements a stdlib-only Model Context Protocol (MCP) JSON-RPC 2.0
// server exposing Probat's evidence, artifact, proposal, confirmation, and
// audit-bundle operations to any external agent host (Claude Code, Cursor, eino, adk-go).
package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/aleconstancio/probat"
	"github.com/aleconstancio/probat/engine"
)

// Server exposes Probat Engine operations as MCP tools over stdio or any io.Reader/io.Writer.
type Server struct {
	eng   *engine.Engine
	scope probat.Scope
}

// NewServer creates an MCP Server bound to eng and a default authenticated Scope.
func NewServer(eng *engine.Engine, defaultScope probat.Scope) *Server {
	return &Server{eng: eng, scope: defaultScope}
}

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type toolSpec struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

// ServeStdio reads newline-delimited JSON-RPC 2.0 requests from r and writes responses to w.
func (s *Server) ServeStdio(ctx context.Context, r io.Reader, w io.Writer) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64<<10), 4<<20)
	enc := json.NewEncoder(w)

	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var req rpcRequest
		if err := json.Unmarshal(line, &req); err != nil {
			_ = enc.Encode(rpcResponse{JSONRPC: "2.0", Error: &rpcError{Code: -32700, Message: err.Error()}})
			continue
		}
		if req.Method == "notifications/initialized" {
			continue
		}
		resp := s.Handle(ctx, req)
		if err := enc.Encode(resp); err != nil {
			return err
		}
	}
	return scanner.Err()
}

// Handle processes a single JSON-RPC 2.0 MCP request.
func (s *Server) Handle(ctx context.Context, req rpcRequest) rpcResponse {
	switch req.Method {
	case "initialize":
		return rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"protocolVersion": "2024-11-05",
				"capabilities":    map[string]any{"tools": map[string]any{}},
				"serverInfo":      map[string]any{"name": "probat", "version": "0.1.0"},
			},
		}
	case "tools/list":
		return rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  map[string]any{"tools": toolCatalog()},
		}
	case "tools/call":
		var p struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return rpcResponse{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: -32602, Message: err.Error()}}
		}
		out, err := s.callTool(ctx, p.Name, p.Arguments)
		if err != nil {
			return rpcResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Result: map[string]any{
					"isError": true,
					"content": []map[string]string{{"type": "text", "text": err.Error()}},
				},
			}
		}
		raw, _ := json.MarshalIndent(out, "", "  ")
		return rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"content": []map[string]string{{"type": "text", "text": string(raw)}},
			},
		}
	default:
		return rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &rpcError{Code: -32601, Message: fmt.Sprintf("method %q not found", req.Method)},
		}
	}
}

func (s *Server) callTool(ctx context.Context, name string, raw json.RawMessage) (any, error) {
	switch name {
	case "probat.register_evidence":
		var in struct {
			ID         string            `json:"id"`
			SourceURI  string            `json:"source_uri"`
			RawContent string            `json:"raw_content"`
			Trust      probat.TrustLevel `json:"trust"`
		}
		if err := json.Unmarshal(raw, &in); err != nil {
			return nil, err
		}
		return s.eng.RegisterEvidence(ctx, probat.Evidence{
			ID:         in.ID,
			Scope:      s.scope,
			SourceURI:  in.SourceURI,
			RawContent: in.RawContent,
			Trust:      in.Trust,
		})
	case "probat.commit_artifact":
		var in engine.CommitArtifactRequest
		if err := json.Unmarshal(raw, &in); err != nil {
			return nil, err
		}
		return s.eng.CommitArtifact(ctx, s.scope, in)
	case "probat.propose":
		var prop probat.Proposal
		if err := json.Unmarshal(raw, &prop); err != nil {
			return nil, err
		}
		return s.eng.Propose(ctx, s.scope, prop)
	case "probat.approve":
		var in struct {
			ActorID               string `json:"actor_id"`
			DecisionID            string `json:"decision_id"`
			Approved              bool   `json:"approved"`
			ExpectedChallengeHash string `json:"expected_challenge_hash"`
			Reason                string `json:"reason"`
		}
		if err := json.Unmarshal(raw, &in); err != nil {
			return nil, err
		}
		sc := s.scope
		if in.ActorID != "" {
			sc.ActorID = in.ActorID
		}
		return s.eng.Approve(ctx, sc, engine.ApprovalInput{
			DecisionID:            in.DecisionID,
			Approved:              in.Approved,
			ExpectedChallengeHash: in.ExpectedChallengeHash,
			Reason:                in.Reason,
		})
	case "probat.get_decision":
		var in struct {
			DecisionID string `json:"decision_id"`
		}
		if err := json.Unmarshal(raw, &in); err != nil {
			return nil, err
		}
		return s.eng.GetDecision(ctx, s.scope, in.DecisionID)
	case "probat.record_outcome":
		var out probat.Outcome
		if err := json.Unmarshal(raw, &out); err != nil {
			return nil, err
		}
		if err := s.eng.RecordOutcome(ctx, s.scope, out); err != nil {
			return nil, err
		}
		return map[string]string{"status": "recorded"}, nil
	case "probat.export_bundle":
		var in struct {
			WorkID string `json:"work_id"`
		}
		if err := json.Unmarshal(raw, &in); err != nil {
			return nil, err
		}
		return s.eng.ExportBundle(ctx, s.scope, in.WorkID)
	default:
		return nil, fmt.Errorf("unknown tool %q", name)
	}
}

func toolCatalog() []toolSpec {
	obj := func(props map[string]any, req ...string) map[string]any {
		return map[string]any{"type": "object", "properties": props, "required": req}
	}
	str := func(desc string) map[string]any { return map[string]any{"type": "string", "description": desc} }
	return []toolSpec{
		{Name: "probat.register_evidence", Description: "Register SHA-256 anchored primary evidence", InputSchema: obj(map[string]any{"source_uri": str("Source URI"), "raw_content": str("Evidence text")}, "source_uri", "raw_content")},
		{Name: "probat.commit_artifact", Description: "Verify citations, mask/seal PII, version deliverable, and log to ledger", InputSchema: obj(map[string]any{"work_id": str("Work ID"), "name": str("Artifact name"), "content": str("Artifact content")}, "work_id", "name", "content")},
		{Name: "probat.propose", Description: "Evaluate a proposal against evidence, authority, and deterministic gates", InputSchema: obj(map[string]any{"work_id": str("Work ID"), "action": str("Action name")}, "work_id", "action")},
		{Name: "probat.approve", Description: "Confirm or reject an escalated decision with anti-TOCTOU ChallengeHash", InputSchema: obj(map[string]any{"decision_id": str("Decision ID"), "actor_id": str("Approver ID")}, "decision_id")},
		{Name: "probat.get_decision", Description: "Retrieve a Decision by ID", InputSchema: obj(map[string]any{"decision_id": str("Decision ID")}, "decision_id")},
		{Name: "probat.record_outcome", Description: "Record observed post-execution outcome", InputSchema: obj(map[string]any{"decision_id": str("Decision ID"), "status": str("Outcome status")}, "decision_id", "status")},
		{Name: "probat.export_bundle", Description: "Export signed offline-verifiable AuditBundle for a WorkID", InputSchema: obj(map[string]any{"work_id": str("Work ID")}, "work_id")},
	}
}
