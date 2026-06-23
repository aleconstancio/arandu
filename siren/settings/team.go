package settings

import (
	"net/http"

	"github.com/aleconstancio/talos/util/httperror"
)

func (h *Handler) InviteMember(w http.ResponseWriter, r *http.Request) {
	httperror.WriteJSON(w, http.StatusOK, map[string]string{"status": "invited"})
}

func (h *Handler) RemoveMember(w http.ResponseWriter, r *http.Request) {
	httperror.WriteJSON(w, http.StatusOK, map[string]string{"status": "removed"})
}
