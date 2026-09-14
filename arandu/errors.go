package arandu

import (
	"net/http"

	"github.com/urupedev/arandu/v2/infra/httperror"
)

// APIError is a structured error response returned by HTTP handlers.
type APIError struct {
	Code    int    `json:"-"`
	Message string `json:"error"`
	Detail  string `json:"detail,omitempty"`
}

func (e *APIError) Error() string { return e.Message }

// NewNotFoundError returns a 404 error.
func NewNotFoundError(msg string) *APIError {
	return &APIError{Code: http.StatusNotFound, Message: msg}
}

// NewBadRequestError returns a 400 error.
func NewBadRequestError(msg string) *APIError {
	return &APIError{Code: http.StatusBadRequest, Message: msg}
}

// NewInternalError returns a 500 error.
func NewInternalError(msg string) *APIError {
	return &APIError{Code: http.StatusInternalServerError, Message: msg}
}

// writeError writes an APIError (or generic error) as JSON to the response.
// Uses jatai httperror for standardized error responses with logging.
func writeError(w http.ResponseWriter, r *http.Request, err error) {
	if apiErr, ok := err.(*APIError); ok {
		switch apiErr.Code {
		case http.StatusBadRequest:
			httperror.SendError(w, "BAD_REQUEST", apiErr.Message, http.StatusBadRequest)
		case http.StatusNotFound:
			httperror.SendError(w, "NOT_FOUND", apiErr.Message, http.StatusNotFound)
		default:
			httperror.SendInternalError(w, r, "INTERNAL_ERROR", err, http.StatusInternalServerError)
		}
		return
	}

	httperror.SendInternalError(w, r, "INTERNAL_ERROR", err, http.StatusInternalServerError)
}
