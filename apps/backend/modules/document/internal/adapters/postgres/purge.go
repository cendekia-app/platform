package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type PendingObjects interface {
	// Delete must tolerate retries if the transaction fails after removal.
	Delete(context.Context, string) error
}

// PurgeUploads runs under the reconcile role. Lock one row per transaction,
// advancing past failed deletes so one bad object cannot block the queue.
func PurgeUploads(ctx context.Context, pool *pgxpool.Pool, objects PendingObjects) error {
	var after time.Time
	var id value.ID
	var failed int
	deleteFailed := errors.New("object delete failed")
	for {
		var done bool
		err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			var unit value.ID
			err := tx.QueryRow(ctx, `SELECT expires_at,id,unit_id FROM document.upload
 WHERE status='pending' AND expires_at <= statement_timestamp()-interval '24 hours'
 AND (expires_at,id)>($1,$2) ORDER BY expires_at,id LIMIT 1 FOR UPDATE SKIP LOCKED`, after, id).Scan(&after, &id, &unit)
			if errors.Is(err, pgx.ErrNoRows) {
				done = true
				return nil
			}
			if err != nil {
				return fmt.Errorf("lock upload: %w", err)
			}
			if err := objects.Delete(ctx, "uploads/"+unit.String()+"/"+id.String()); err != nil {
				return deleteFailed
			}
			tag, err := tx.Exec(ctx, "UPDATE document.upload SET status='expired' WHERE id=$1 AND status='pending'", id)
			if err != nil {
				return fmt.Errorf("expire upload: %w", err)
			}
			if tag.RowsAffected() != 1 {
				return errors.New("pending upload not expired")
			}
			return nil
		})
		if errors.Is(err, deleteFailed) {
			failed++
			continue
		}
		if err != nil {
			return fmt.Errorf("purge uploads: %w", err)
		}
		if done {
			break
		}
	}
	if failed > 0 {
		return fmt.Errorf("purge uploads: %d deletions failed", failed)
	}
	return nil
}
