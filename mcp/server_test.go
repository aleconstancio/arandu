package mcp_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aleconstancio/probat"
	"github.com/aleconstancio/probat/engine"
	"github.com/aleconstancio/probat/httpapi"
	"github.com/aleconstancio/probat/mcp"
)

func TestMCPStdioInitializeAndPropose(t *testing.T) {
	eng, err := engine.New()
	if err != nil {
		t.Fatal(err)
	}
	srv := mcp.NewServer(eng, probat.Scope{TenantID: "t1", ActorID: "agent-1"})

	input := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"probat.propose","arguments":{"work_id":"w1","action":"file_petition","privilege":30}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"probat.list_pending_approvals","arguments":{"work_id":"w1"}}}`,
	}, "\n") + "\n"

	var out bytes.Buffer
	if err := srv.ServeStdio(context.Background(), strings.NewReader(input), &out); err != nil {
		t.Fatalf("ServeStdio: %v", err)
	}
	res := out.String()
	if !strings.Contains(res, `"probat.propose"`) || !strings.Contains(res, `escalated`) || !strings.Contains(res, `"probat.list_pending_approvals"`) {
		t.Fatalf("unexpected MCP output: %s", res)
	}
}

func TestMCPRemoteAndSelfApprovalBoundToScope(t *testing.T) {
	eng, err := engine.New()
	if err != nil {
		t.Fatal(err)
	}
	httpSrv := httptest.NewServer(httpapi.NewServer(httpapi.ServerConfig{
		ScopeResolver: func(r *http.Request) (probat.Scope, error) {
			return probat.Scope{
				TenantID: r.Header.Get("X-Tenant-ID"),
				ActorID:  r.Header.Get("X-Actor-ID"),
			}, nil
		},
		Engine: eng,
	}))
	defer httpSrv.Close()

	agentScope := probat.Scope{TenantID: "t1", ActorID: "agent-1"}
	dec, err := eng.Propose(context.Background(), agentScope, probat.Proposal{
		WorkID:    "w1",
		Action:    "file_petition",
		Privilege: probat.PrivilegePrivileged,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Agent tries to spoof actor_id in probat.approve args; must still fail with ErrSelfApproval (409).
	agentMCP := mcp.NewRemoteServer(httpSrv.URL, agentScope)
	var agentOut bytes.Buffer
	agentReq := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"probat.approve","arguments":{"decision_id":"` + dec.ID + `","actor_id":"partner-1","approved":true}}}` + "\n"
	if serveErr := agentMCP.ServeStdio(context.Background(), strings.NewReader(agentReq), &agentOut); serveErr != nil {
		t.Fatal(serveErr)
	}
	if !strings.Contains(agentOut.String(), `"isError":true`) {
		t.Fatalf("expected self-approval rejection, got: %s", agentOut.String())
	}

	// Reviewer in separate MCP session succeeds.
	reviewerMCP := mcp.NewRemoteServer(httpSrv.URL, probat.Scope{TenantID: "t1", ActorID: "partner-1"})
	var revOut bytes.Buffer
	revReq := `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"probat.approve","arguments":{"decision_id":"` + dec.ID + `","approved":true,"expected_challenge_hash":"` + dec.ChallengeHash + `"}}}` + "\n"
	if serveErr := reviewerMCP.ServeStdio(context.Background(), strings.NewReader(revReq), &revOut); serveErr != nil {
		t.Fatal(serveErr)
	}
	if !strings.Contains(revOut.String(), `\"approved\"`) {
		t.Fatalf("expected approved decision, got: %s", revOut.String())
	}
}
