package mcp_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/aleconstancio/probat"
	"github.com/aleconstancio/probat/engine"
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
	}, "\n") + "\n"

	var out bytes.Buffer
	if err := srv.ServeStdio(context.Background(), strings.NewReader(input), &out); err != nil {
		t.Fatalf("ServeStdio: %v", err)
	}
	res := out.String()
	if !strings.Contains(res, `"probat.propose"`) || !strings.Contains(res, `escalated`) {
		t.Fatalf("unexpected MCP output: %s", res)
	}
}
