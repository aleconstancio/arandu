package api

// Standard error codes for the talos-agentd API.
const (
	ErrCodeInvalidJSON     = "INVALID_JSON"
	ErrCodePromptRequired  = "PROMPT_REQUIRED"
	ErrCodeSessionRequired = "SESSION_REQUIRED"
	ErrCodeNotFound        = "NOT_FOUND"
	ErrCodeInvalidTool     = "INVALID_TOOL"
	ErrCodeInvalidName     = "INVALID_NAME"
	ErrCodeInvalidWebhook  = "INVALID_WEBHOOK"
	ErrCodeChatError       = "CHAT_ERROR"
	ErrCodeInternal        = "INTERNAL_ERROR"
)
