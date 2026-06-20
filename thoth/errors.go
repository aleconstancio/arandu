package thoth

import (
	"encoding/json"
	"net/http"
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
func writeError(w http.ResponseWriter, err error) {
	if apiErr, ok := err.(*APIError); ok {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(apiErr.Code)
		json.NewEncoder(w).Encode(apiErr)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusInternalServerError)
	json.NewEncoder(w).Encode(&APIError{
		Code:    http.StatusInternalServerError,
		Message: err.Error(),
	})
}
