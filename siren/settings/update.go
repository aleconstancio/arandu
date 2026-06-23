package settings

import (
	"net/http"

	"github.com/aleconstancio/talos/util/httperror"
)

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	httperror.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
