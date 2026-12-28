package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/export"
	a "github.com/cendekia-app/platform/apps/backend/modules/importer/internal/application"
)

// Records reads every module's datasets in one read-only transaction under the caller's unit.
type Records struct{ Pool *pgxpool.Pool }

func (r Records) Snapshot(ctx context.Context, read func(a.Reader) error) error {
	err := pgx.BeginTxFunc(ctx, r.Pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		return read(snapshot{tx})
	})
	if err != nil {
		return fmt.Errorf("read school records: %w", err)
	}
	return nil
}

type snapshot struct{ tx pgx.Tx }

func (s snapshot) Check(ctx context.Context, c export.Check) error { return c.Run(ctx, s.tx) }

func (s snapshot) Read(ctx context.Context, d export.Dataset, head func([]string) error, yield func([]any) error) error {
	return d.Read(ctx, s.tx, head, yield)
}
