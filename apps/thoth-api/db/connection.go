package db

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"
	"github.com/aleconstancio/thoth/go-libs/db"
)

func Connect(dsn string) (*sql.DB, error) {
	database, err := db.Connect(dsn,
		db.WithRetry(5, 3*time.Second),
	)
	if err != nil {
		return nil, fmt.Errorf("connect to database: %w", err)
	}
	return database, nil
}
