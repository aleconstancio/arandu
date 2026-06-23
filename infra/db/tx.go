package db

import (
	"context"
	"database/sql"
)

// TxFunc is a function that runs inside a transaction.
type TxFunc func(tx *sql.Tx) error

// RunInTx executes fn inside a database transaction. The transaction is
// automatically rolled back if fn returns an error, or committed on success.
//
// An optional contextFn is called after the transaction begins, allowing
// callers to set session-level configuration (e.g. PostgreSQL SET statements
// for RLS or organization context). If contextFn is nil it is skipped.
//
// Usage:
//
//	import "github.com/aleconstancio/thoth/infra/db"
//
//	err := db.RunInTx(conn, ctx, func(tx *sql.Tx) error {
//	    _, err := tx.ExecContext(ctx, "UPDATE items SET status = $1", "done")
//	    return err
//	})
//
// With organization context:
//
//	err := db.RunInTx(conn, ctx, func(tx *sql.Tx) error {
//	    _, err := tx.ExecContext(ctx, "SELECT set_config('app.current_organization', $1, true)", organizationID)
//	    return nil
//	}, func(tx *sql.Tx) error {
//	    // ... queries that depend on app.current_organization
//	})
func RunInTx(db *sql.DB, ctx context.Context, fn TxFunc) (err error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	if err = fn(tx); err != nil {
		return err
	}

	return tx.Commit()
}

// RunInTxWithSetup executes fn inside a transaction, calling setup before fn
// and passing the transaction to both. setup is typically used for session
// configuration (SET statements). The order is: begin → setup → fn → commit.
func RunInTxWithSetup(db *sql.DB, ctx context.Context, setup, fn TxFunc) (err error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	if err = setup(tx); err != nil {
		return err
	}

	if err = fn(tx); err != nil {
		return err
	}

	return tx.Commit()
}
