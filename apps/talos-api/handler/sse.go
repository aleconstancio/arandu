package handler

import (
	"net/http"

	authmw "github.com/aleconstancio/talos/util/middleware/auth"
	"github.com/aleconstancio/talos/util/sse"
)

func (h *Handler) SSEStream(w http.ResponseWriter, r *http.Request) {
	organizationID := authmw.GetOrganizationID(r.Context())
	sse.ServeStream(h.broker, w, r, organizationID)
}
