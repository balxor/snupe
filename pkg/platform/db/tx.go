// Package db runs PostgreSQL transactions scoped to the tenant in the context.
package db

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/balxor/snupe/pkg/platform/tenant"
)

// Beginner is satisfied by *pgxpool.Pool and *pgx.Conn.
type Beginner interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

// WithTenantTx begins a transaction, sets app.tenant_id for that transaction
// only (equivalent to SET LOCAL, written as set_config(..., true) so the value
// is a bound parameter), runs fn and commits. The setting ends with the
// transaction, so it cannot leak to the next user of a pooled connection.
// Row-Level Security policies in specs/db/schema.sql read this setting.
func WithTenantTx(ctx context.Context, b Beginner, fn func(ctx context.Context, tx pgx.Tx) error) (err error) {
	id, err := tenant.FromContext(ctx)
	if err != nil {
		return err
	}
	tx, err := b.Begin(ctx)
	if err != nil {
		return fmt.Errorf("db: begin: %w", err)
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			panic(p)
		}
		if err != nil {
			if rbErr := tx.Rollback(ctx); rbErr != nil && !errors.Is(rbErr, pgx.ErrTxClosed) {
				err = errors.Join(err, fmt.Errorf("db: rollback: %w", rbErr))
			}
		}
	}()
	if _, err = tx.Exec(ctx, "SELECT set_config('app.tenant_id', $1, true)", id.String()); err != nil {
		return fmt.Errorf("db: set tenant: %w", err)
	}
	if err = fn(ctx, tx); err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("db: commit: %w", err)
	}
	return nil
}
