package db

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ReadableUnit names the caller's unit in a read, where tenancy.current_unit() is NULL for a read-only scope.
const ReadableUnit = "(SELECT coalesce(tenancy.current_unit(),(tenancy.readable_units())[1]))"

// TenantTx is one transaction in the caller's tenant scope. Its errors say what was being done.
type TenantTx struct{ pgx.Tx }

// InTenantTx runs fn in one transaction that sees only the caller's units. what names the work in an error.
func InTenantTx(ctx context.Context, pool *pgxpool.Pool, what string, fn func(TenantTx) error) error {
	return Doing(what, pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if err := ScopeTx(ctx, tx); err != nil {
			return err
		}
		return fn(TenantTx{tx})
	}))
}

// Run executes a statement and returns the rows it touched.
func (t TenantTx) Run(ctx context.Context, what, query string, args ...any) (int64, error) {
	tag, err := t.Exec(ctx, query, args...)
	return tag.RowsAffected(), Doing(what, err)
}

// List reads every row of a query.
func List[T any](ctx context.Context, t TenantTx, what, query string, args []any, scan pgx.RowToFunc[T]) ([]T, error) {
	rows, err := t.Query(ctx, query, args...)
	if err != nil {
		return nil, Doing(what, err)
	}
	out, err := pgx.CollectRows(rows, scan)
	return out, Doing(what, err)
}

// Doing wraps an error with what failed and leaves nil alone.
func Doing(what string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", what, err)
}

// Containing is the LIKE pattern for a word anywhere, with the signs of LIKE taken literally. No word gives "".
func Containing(word string) string {
	if word = strings.TrimSpace(word); word == "" {
		return ""
	}
	return "%" + strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(word) + "%"
}
