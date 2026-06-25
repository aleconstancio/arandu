package handler

import (
	"context"
	"encoding/json"
	"net/http"

	authmw "github.com/aleconstancio/minos/middleware/auth"
)

type contextKey string

// agentIDKey stores the agent identifier in context. The service layer does not
// currently read this value; it is extracted here as structural scaffolding so
// that future middleware or service methods can scope work to a specific agent
// without a signature change.
const agentIDKey contextKey = "agent_id"

func writeJSONError(w http.ResponseWriter, statusCode int, code string, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(map[string]string{"code": code, "message": message})
}

func getOrganizationID(r *http.Request) string {
	return authmw.GetOrganizationID(r.Context())
}

func setAgentID(ctx context.Context, agentID string) context.Context {
	return context.WithValue(ctx, agentIDKey, agentID)
}

func getAgentID(ctx context.Context) string {
	if v, ok := ctx.Value(agentIDKey).(string); ok {
		return v
	}
	return ""
}
