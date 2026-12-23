package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
)

// Console work runs on the console login: the app login reads plans and credit
// but never writes a plan, a tariff, a top-up or an activation record. That
// login's search path is public, so these queries name the billing schema.

func inConsoleTx(ctx context.Context, console db.ConsolePool, fn func(pgx.Tx) error) error {
	return db.InConsoleTx(ctx, console.Pool, fn)
}

func inConsoleBatch(ctx context.Context, console db.ConsolePool, fn func(*pgx.Batch)) error {
	if console.Pool == nil {
		return db.ErrNoConsole
	}
	return db.InConsoleBatch(ctx, console.Pool, fn)
}
