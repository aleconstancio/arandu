package httperror

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
)

type contextKey string

func (k contextKey) String() string { return "httperror." + string(k) }

const requestIDKey = contextKey("request_id")

// WithRequestID stores a request ID in the context for later retrieval by
// SendErrorContext or GetRequestID.
func WithRequestID(ctx context.Context, reqID string) context.Context {
	return context.WithValue(ctx, requestIDKey, reqID)
}

// GetRequestID retrieves a request ID previously stored via WithRequestID.
func GetRequestID(ctx context.Context) string {
	reqID, _ := ctx.Value(requestIDKey).(string)
	return reqID
}

// ErrorResponse is the standard JSON error body returned by SendError* functions.
type ErrorResponse struct {
	Code      string `json:"code,omitempty"`
	Message   string `json:"message"`
	RequestID string `json:"request_id,omitempty"`
}

// writeJSONResponse sets standard headers, writes the status code, and encodes
// resp as JSON. It logs encoding failures via slog.
func writeJSONResponse(w http.ResponseWriter, status int, resp ErrorResponse) {
	w.Header().Set("Content-Type", "application/json")
	if w.Header().Get("X-Content-Type-Options") == "" {
		w.Header().Set("X-Content-Type-Options", "nosniff")
	}
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		slog.Error("failed to encode error response", "error", err)
	}
}

// SendError writes a JSON error response with the given code, message, and HTTP status.
func SendError(w http.ResponseWriter, code string, message string, status int) {
	writeJSONResponse(w, status, ErrorResponse{Code: code, Message: message})

	if status >= 500 {
		slog.Error("api error", "status", status, "code", code, "message", message)
	}
}

// SendInternalError logs the internal error and returns a sanitized message to
// the client (without exposing internals).
func SendInternalError(w http.ResponseWriter, r *http.Request, code string, internalErr error, status int) {
	reqID := GetRequestID(r.Context())
	slog.Error("api error", "req_id", reqID, "method", r.Method, "path", r.URL.Path, "error", internalErr)

	writeJSONResponse(w, status, ErrorResponse{
		Code:      code,
		Message:   "An internal error occurred",
		RequestID: reqID,
	})
}

// SendErrorContext writes a JSON error response enriched with the request ID
// from context.
func SendErrorContext(ctx context.Context, w http.ResponseWriter, code string, message string, status int) {
	reqID := GetRequestID(ctx)

	writeJSONResponse(w, status, ErrorResponse{
		Code:      code,
		Message:   message,
		RequestID: reqID,
	})

	if status >= 500 {
		slog.Error("api error", "req_id", reqID, "status", status, "code", code, "message", message)
	}
}

// WriteJSON is a convenience helper for returning arbitrary JSON responses.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
