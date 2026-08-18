package store

import (
	"context"
	"database/sql"
)

// InTx runs fn inside a single transaction. SetMaxOpenConns(1) already
// serializes access, but grouping multi-row writes in a tx keeps them atomic.
func (db *DB) InTx(ctx context.Context, fn func(tx *sql.Tx) error) error {
	tx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

// Exec wraps a single ad-hoc statement for callers that need a one-off write
// without going through the typed Put* helpers.
func (db *DB) Exec(ctx context.Context, query string, args ...any) error {
	_, err := db.sql.ExecContext(ctx, query, args...)
	return err
}
