package billing

import (
	"context"
	"database/sql"
	"time"
)

type Subscription struct {
	ID                   string     `json:"id"`
	OrganizationID       string     `json:"organizationId"`
	StripeCustomerID     string     `json:"stripeCustomerId"`
	StripeSubscriptionID string     `json:"stripeSubscriptionId"`
	StripePriceID        string     `json:"stripePriceId"`
	Status               string     `json:"status"`
	CurrentPeriodEnd     *time.Time `json:"currentPeriodEnd"`
}

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetByOrg(ctx context.Context, orgID string) (*Subscription, error) {
	var s Subscription
	err := r.db.QueryRowContext(ctx,
		`SELECT id, stripe_customer_id, stripe_subscription_id, stripe_price_id, status, current_period_end
		 FROM subscriptions WHERE organization_id = $1 AND deleted_at IS NULL`, orgID,
	).Scan(&s.ID, &s.StripeCustomerID, &s.StripeSubscriptionID, &s.StripePriceID, &s.Status, &s.CurrentPeriodEnd)
	if err != nil {
		return nil, err
	}
	s.OrganizationID = orgID
	return &s, nil
}

func (r *Repository) Upsert(ctx context.Context, orgID, customerID, subscriptionID, priceID, status string) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO subscriptions (organization_id, stripe_customer_id, stripe_subscription_id, stripe_price_id, status)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (organization_id) DO UPDATE SET stripe_customer_id = $2, stripe_subscription_id = $3, stripe_price_id = $4, status = $5, updated_at = NOW()`,
		orgID, customerID, subscriptionID, priceID, status,
	)
	return err
}

func (r *Repository) UpdateStatus(ctx context.Context, subscriptionID, status string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE subscriptions SET status = $1, updated_at = NOW() WHERE stripe_subscription_id = $2 AND deleted_at IS NULL`,
		status, subscriptionID,
	)
	return err
}
