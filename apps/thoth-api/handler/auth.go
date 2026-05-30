package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/aleconstancio/thoth/apps/thoth-api/service"
	"github.com/aleconstancio/thoth/go-libs/util/httperror"
)

type refreshRequest struct {
	Token string `json:"token"`
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req service.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httperror.SendErrorContext(r.Context(), w, "INVALID_REQUEST", "Invalid request body", http.StatusBadRequest)
		return
	}

	resp, err := h.auth.Login(r.Context(), req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			httperror.SendErrorContext(r.Context(), w, "INVALID_CREDENTIALS", "Invalid email or password", http.StatusUnauthorized)
			return
		}
		httperror.SendErrorContext(r.Context(), w, "LOGIN_FAILED", err.Error(), http.StatusInternalServerError)
		return
	}

	httperror.WriteJSON(w, http.StatusOK, resp)
}

func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httperror.SendErrorContext(r.Context(), w, "INVALID_REQUEST", "Invalid request body", http.StatusBadRequest)
		return
	}

	resp, err := h.auth.RefreshToken(r.Context(), req.Token)
	if err != nil {
		httperror.SendErrorContext(r.Context(), w, "REFRESH_FAILED", err.Error(), http.StatusUnauthorized)
		return
	}

	httperror.WriteJSON(w, http.StatusOK, resp)
}
