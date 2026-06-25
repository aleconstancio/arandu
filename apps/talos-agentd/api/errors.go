package api

import "net/http"

// Standard error codes for the talos-agentd API.
const (
	ErrCodeInvalidJSON   = "INVALID_JSON"
	ErrCodePromptRequired = "PROMPT_REQUIRED"
	ErrCodeSessionRequired = "SESSION_REQUIRED"
	ErrCodeNotFound      = "NOT_FOUND"
	ErrCodeInvalidTool   = "INVALID_TOOL"
	ErrCodeInvalidName   = "INVALID_NAME"
	ErrCodeInvalidWebhook = "INVALID_WEBHOOK"
	ErrCodeChatError     = "CHAT_ERROR"
	ErrCodeInternal      = "INTERNAL_ERROR"
)

// StatusCode maps an error code to its default HTTP status code.
func StatusCode(code string) int {
	switch code {
	case ErrCodeInvalidJSON, ErrCodePromptRequired, ErrCodeSessionRequired,
		ErrCodeInvalidTool, ErrCodeInvalidName, ErrCodeInvalidWebhook:
		return http.StatusBadRequest
	case ErrCodeNotFound:
		return http.StatusNotFound
	default:
		return http.StatusInternalServerError
	}
}
