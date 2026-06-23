package billing

import (
	"encoding/json"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/stripe/stripe-go/v82"
	billingsession "github.com/stripe/stripe-go/v82/billingportal/session"
	checkoutsession "github.com/stripe/stripe-go/v82/checkout/session"
	"github.com/stripe/stripe-go/v82/customer"
	authmw "github.com/aleconstancio/thoth/util/middleware/auth"
	"github.com/aleconstancio/thoth/util/httperror"
)

type Handler struct {
	repo *Repository
}

func NewHandler(repo *Repository) *Handler {
	stripe.Key = os.Getenv("STRIPE_SECRET_KEY")
	return &Handler{repo: repo}
}

func (h *Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Post("/subscribe", h.Subscribe)
	r.Post("/portal", h.Portal)
	r.Post("/cancel", h.Cancel)
	return r
}

func (h *Handler) Subscribe(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PriceID string `json:"priceId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httperror.SendError(w, "INVALID_REQUEST", "Invalid request body", http.StatusBadRequest)
		return
	}

	orgID := authmw.GetOrganizationID(r.Context())

	cust, err := customer.New(&stripe.CustomerParams{
		Metadata: map[string]string{"org_id": orgID},
	})
	if err != nil {
		httperror.SendInternalError(w, r, "STRIPE_CUSTOMER_FAILED", err, http.StatusInternalServerError)
		return
	}

	params := &stripe.CheckoutSessionParams{
		Customer: stripe.String(cust.ID),
		Mode:     stripe.String(string(stripe.CheckoutSessionModeSubscription)),
		LineItems: []*stripe.CheckoutSessionLineItemParams{
			{Price: stripe.String(req.PriceID), Quantity: stripe.Int64(1)},
		},
		SuccessURL: stripe.String(os.Getenv("FRONTEND_URL") + "/billing?success=true"),
		CancelURL:  stripe.String(os.Getenv("FRONTEND_URL") + "/billing?cancelled=true"),
		Metadata:   map[string]string{"org_id": orgID},
	}

	s, err := checkoutsession.New(params)
	if err != nil {
		httperror.SendInternalError(w, r, "STRIPE_SESSION_FAILED", err, http.StatusInternalServerError)
		return
	}

	httperror.WriteJSON(w, http.StatusOK, map[string]string{"url": s.URL})
}

func (h *Handler) Portal(w http.ResponseWriter, r *http.Request) {
	orgID := authmw.GetOrganizationID(r.Context())
	sub, err := h.repo.GetByOrg(r.Context(), orgID)
	if err != nil {
		httperror.SendError(w, "NO_SUBSCRIPTION", "No active subscription found", http.StatusBadRequest)
		return
	}

	params := &stripe.BillingPortalSessionParams{
		Customer:  stripe.String(sub.StripeCustomerID),
		ReturnURL: stripe.String(os.Getenv("FRONTEND_URL") + "/billing"),
	}

	ps, err := billingsession.New(params)
	if err != nil {
		httperror.SendInternalError(w, r, "STRIPE_PORTAL_FAILED", err, http.StatusInternalServerError)
		return
	}

	httperror.WriteJSON(w, http.StatusOK, map[string]string{"url": ps.URL})
}

func (h *Handler) Cancel(w http.ResponseWriter, r *http.Request) {
	orgID := authmw.GetOrganizationID(r.Context())
	sub, err := h.repo.GetByOrg(r.Context(), orgID)
	if err != nil {
		httperror.SendError(w, "NO_SUBSCRIPTION", "No active subscription found", http.StatusBadRequest)
		return
	}

	if err := h.repo.UpdateStatus(r.Context(), sub.StripeSubscriptionID, "cancelled"); err != nil {
		httperror.SendInternalError(w, r, "CANCEL_FAILED", err, http.StatusInternalServerError)
		return
	}

	httperror.WriteJSON(w, http.StatusOK, map[string]string{"status": "cancelled"})
}
