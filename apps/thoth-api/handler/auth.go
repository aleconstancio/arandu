package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/aleconstancio/thoth/apps/thoth-api/service"
	"github.com/aleconstancio/thoth/go-libs/util/httperror"
)

type refreshRequest struct {
	Token string `json:"token"`
}

type logoutRequest struct {
	Token string `json:"token"`
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req service.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httperror.SendErrorContext(r.Context(), w, "INVALID_REQUEST", "Invalid request body", http.StatusBadRequest)
		return
	}

	if !strings.Contains(req.Email, "@") {
		httperror.SendErrorContext(r.Context(), w, "INVALID_REQUEST", "Invalid email format", http.StatusBadRequest)
		return
	}

	resp, err := h.auth.Login(r.Context(), req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			httperror.SendErrorContext(r.Context(), w, "INVALID_CREDENTIALS", "Invalid email or password", http.StatusUnauthorized)
			return
		}
		httperror.SendInternalError(w, r, "LOGIN_FAILED", err, http.StatusInternalServerError)
		return
	}

	httperror.WriteJSON(w, http.StatusOK, resp)
}

func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req refreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httperror.SendErrorContext(r.Context(), w, "INVALID_REQUEST", "Invalid request body", http.StatusBadRequest)
		return
	}

	resp, err := h.auth.RefreshToken(r.Context(), req.Token)
	if err != nil {
		httperror.SendInternalError(w, r, "REFRESH_FAILED", err, http.StatusUnauthorized)
		return
	}

	httperror.WriteJSON(w, http.StatusOK, resp)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req logoutRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httperror.SendErrorContext(r.Context(), w, "INVALID_REQUEST", "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.auth.Logout(r.Context(), req.Token); err != nil {
		httperror.SendInternalError(w, r, "LOGOUT_FAILED", err, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
