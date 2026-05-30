package handler

import (
	"net/http"

	authmw "github.com/aleconstancio/thoth/go-libs/util/middleware/auth"
	"github.com/aleconstancio/thoth/go-libs/util/sse"
)

func (h *Handler) SSEStream(w http.ResponseWriter, r *http.Request) {
	tenantID := authmw.GetTenantID(r.Context())
	sse.ServeStream(h.broker, w, r, tenantID)
}
