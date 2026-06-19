package health

import (
	"context"
	"database/sql"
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
