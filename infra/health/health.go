package health

import (
	"context"
	"database/sql"
	"net/http"

	"github.com/urupedev/arandu/v2/infra/httperror"
)

type Checker interface {
	Ping(ctx context.Context) error
}

type DBChecker struct {
	DB *sql.DB
}

func (c *DBChecker) Ping(ctx context.Context) error {
	return c.DB.PingContext(ctx)
}

// Handler returns an HTTP handler that checks health status.
// Returns 200 OK if healthy, 503 Service Unavailable if degraded.
func Handler(checker Checker) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := checker.Ping(r.Context()); err != nil {
			httperror.SendError(w, "DEGRADED", err.Error(), http.StatusServiceUnavailable)
			return
		}
		httperror.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}
}
