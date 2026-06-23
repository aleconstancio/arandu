package handler

import (
	"net/http"

	authmw "github.com/aleconstancio/thoth/util/middleware/auth"
	"github.com/aleconstancio/thoth/util/sse"
)

func (h *Handler) SSEStream(w http.ResponseWriter, r *http.Request) {
	organizationID := authmw.GetOrganizationID(r.Context())
	sse.ServeStream(h.broker, w, r, organizationID)
}
