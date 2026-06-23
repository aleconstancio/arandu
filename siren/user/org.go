package user

import (
	"net/http"

	"github.com/aleconstancio/thoth/util/httperror"
)

func (h *Handler) ChangeOrg(w http.ResponseWriter, r *http.Request) {
	httperror.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
