package user

import (
	"database/sql"
	"net/http"

	authmw "github.com/aleconstancio/talos/util/middleware/auth"
	"github.com/aleconstancio/talos/util/httperror"
)

func (h *Handler) GetSubscription(w http.ResponseWriter, r *http.Request) {
	orgID := authmw.GetOrganizationID(r.Context())

	var id, status, priceID string
	var currentPeriodEnd sql.NullString
	err := h.repo.db.QueryRowContext(r.Context(),
		`SELECT id, status, COALESCE(stripe_price_id, ''), current_period_end::text
		 FROM subscriptions WHERE organization_id = $1 AND deleted_at IS NULL`, orgID,
	).Scan(&id, &status, &priceID, &currentPeriodEnd)
	if err != nil {
		httperror.WriteJSON(w, http.StatusOK, map[string]any{"status": "inactive"})
		return
	}

	periodEnd := ""
	if currentPeriodEnd.Valid {
		periodEnd = currentPeriodEnd.String
	}

	httperror.WriteJSON(w, http.StatusOK, map[string]any{
		"id":               id,
		"status":           status,
		"priceId":          priceID,
		"currentPeriodEnd": periodEnd,
	})
}

func (h *Handler) GetTiers(w http.ResponseWriter, r *http.Request) {
	httperror.WriteJSON(w, http.StatusOK, []map[string]any{
		{"id": "free", "name": "Free", "price": 0, "features": []string{"1 channel", "10 posts/month"}},
		{"id": "standard", "name": "Standard", "price": 19, "features": []string{"5 channels", "100 posts/month", "Video generation"}},
		{"id": "pro", "name": "Pro", "price": 49, "features": []string{"15 channels", "Unlimited posts", "AI agent"}},
	})
}
