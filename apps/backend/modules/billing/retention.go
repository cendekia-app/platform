package billing

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Retain expires ticket replay keys on installations with console access.
func Retain(ctx context.Context, url string, clock value.Clock) error {
	pool, err := db.OpenConsolePool(ctx, url, 1)
	if err != nil || pool.Pool == nil {
		return err
	}
	defer pool.Pool.Close()
	ctx = tenancy.WithConsole(ctx)
	return db.InConsoleTx(ctx, pool.Pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "DELETE FROM billing.console_idempotency WHERE created_at<=$1", clock.Now().Add(-7*24*time.Hour)); err != nil {
			return fmt.Errorf("expire ticket replay keys: %w", err)
		}
		return nil
	})
}
