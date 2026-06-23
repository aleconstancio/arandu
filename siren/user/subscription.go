package user

import (
	"database/sql"
	"net/http"

	authmw "github.com/aleconstancio/thoth/util/middleware/auth"
	"github.com/aleconstancio/thoth/util/httperror"
)

func (h *Handler) GetSubscription(w http.ResponseWriter, r *http.Request) {
	orgID := authmw.GetOrganizationID(r.Context())

	var status, tier, period string
	var priceID sql.NullString
	err := h.repo.db.QueryRowContext(r.Context(),
		`SELECT status, tier, period, stripe_price_id FROM subscriptions WHERE organization_id = $1 AND deleted_at IS NULL`, orgID,
	).Scan(&status, &tier, &period, &priceID)
	if err != nil {
		httperror.WriteJSON(w, http.StatusOK, map[string]any{"status": "inactive"})
		return
	}

	httperror.WriteJSON(w, http.StatusOK, map[string]any{
		"status":  status,
		"tier":    tier,
		"period":  period,
		"priceId": priceID.String,
	})
}

func (h *Handler) GetTiers(w http.ResponseWriter, r *http.Request) {
	httperror.WriteJSON(w, http.StatusOK, []map[string]any{
		{"id": "free", "name": "Free", "price": 0, "features": []string{"1 channel", "10 posts/month"}},
		{"id": "standard", "name": "Standard", "price": 19, "features": []string{"5 channels", "100 posts/month", "Video generation"}},
		{"id": "pro", "name": "Pro", "price": 49, "features": []string{"15 channels", "Unlimited posts", "AI agent"}},
	})
}
