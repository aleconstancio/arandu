# db - Database Utilities

Package `db` provides PostgreSQL connection pooling, migrations, and transaction helpers.

## Key Types

- `ConnectOption` - Configures connection pool settings
- `Migration` - Numbered migration with up/down SQL
- `TxFunc` - Function that runs inside a transaction

## Quick Usage

```go
import "github.com/aleconstancio/thoth/go-libs/db"

// Connect with options
conn, err := db.Connect("postgres://localhost:5432/mydb",
    db.WithPool(50, 10),
    db.WithRetry(3, time.Second),
)
defer conn.Close()

// Run migrations
err = db.MigrateFromFS(conn, migrationFS, "migrations")

// Execute in transaction
err = db.RunInTx(conn, ctx, func(tx *sql.Tx) error {
    _, err := tx.ExecContext(ctx, "UPDATE items SET status = $1", "done")
    return err
})
```

## Features

- Configurable connection pool with retry logic
- Embedded filesystem migrations with advisory locking
- Transaction helpers with automatic rollback
- Health check utilities
