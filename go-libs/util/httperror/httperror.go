package httperror

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
)

type contextKey string

const requestIDKey contextKey = "request_id"

// WithRequestID stores a request ID in the context for later retrieval by
// SendErrorContext or GetRequestID.
func WithRequestID(ctx context.Context, reqID string) context.Context {
	return context.WithValue(ctx, requestIDKey, reqID)
}

// GetRequestID retrieves a request ID previously stored via WithRequestID.
func GetRequestID(ctx context.Context) string {
	if reqID, ok := ctx.Value(requestIDKey).(string); ok {
		return reqID
	}
	return ""
}

// ErrorResponse is the standard JSON error body returned by SendError* functions.
type ErrorResponse struct {
	Code      string `json:"code,omitempty"`
	Message   string `json:"message"`
	RequestID string `json:"request_id,omitempty"`
}

// SendError writes a JSON error response with the given code, message, and HTTP status.
func SendError(w http.ResponseWriter, code string, message string, status int) {
	w.Header().Set("Content-Type", "application/json")
	if w.Header().Get("X-Content-Type-Options") == "" {
		w.Header().Set("X-Content-Type-Options", "nosniff")
	}
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(ErrorResponse{Code: code, Message: message})

	if status >= 500 {
		log.Printf("[API Error] %d %s: %s", status, code, message)
	}
}

// SendInternalError logs the internal error and returns a sanitized message to
// the client (without exposing internals).
func SendInternalError(w http.ResponseWriter, r *http.Request, code string, internalErr error, status int) {
	reqID := GetRequestID(r.Context())
	log.Printf("[API Error] req=%s %s %s: %v", reqID, r.Method, r.URL.Path, internalErr)

	w.Header().Set("Content-Type", "application/json")
	if w.Header().Get("X-Content-Type-Options") == "" {
		w.Header().Set("X-Content-Type-Options", "nosniff")
	}
	w.WriteHeader(status)

	resp := ErrorResponse{
		Code:      code,
		Message:   "An internal error occurred",
		RequestID: reqID,
	}
	json.NewEncoder(w).Encode(resp)
}

// SendErrorContext writes a JSON error response enriched with the request ID
// from context.
func SendErrorContext(ctx context.Context, w http.ResponseWriter, code string, message string, status int) {
	reqID := GetRequestID(ctx)

	w.Header().Set("Content-Type", "application/json")
	if w.Header().Get("X-Content-Type-Options") == "" {
		w.Header().Set("X-Content-Type-Options", "nosniff")
	}
	w.WriteHeader(status)

	resp := ErrorResponse{
		Code:      code,
		Message:   message,
		RequestID: reqID,
	}
	json.NewEncoder(w).Encode(resp)

	if status >= 500 {
		log.Printf("[API Error] req=%s status=%d code=%s: %s", reqID, status, code, message)
	}
}

// WriteJSON is a convenience helper for returning arbitrary JSON responses.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
