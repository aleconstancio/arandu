package db

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"
	"github.com/aleconstancio/thoth/go-libs/db"
)

type ConnectOption = db.ConnectOption

var WithPool = db.WithPool

func Connect(dsn string, opts ...ConnectOption) (*sql.DB, error) {
	allOpts := []ConnectOption{db.WithRetry(5, 3*time.Second)}
	allOpts = append(allOpts, opts...)

	database, err := db.Connect(dsn, allOpts...)
	if err != nil {
		return nil, fmt.Errorf("connect to database: %w", err)
	}
	return database, nil
}
