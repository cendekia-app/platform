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

// PurgeUploads runs under the reconcile role. It removes expired temporary
// uploads and abandoned staged objects, locking one row per transaction and
// advancing past failed deletes so one bad object cannot block the queue.
func PurgeUploads(ctx context.Context, pool *pgxpool.Pool, objects PendingObjects) error {
	pendingErr := purgePendingUploads(ctx, pool, objects)
	stagedErr := purgeStagedObjects(ctx, pool, objects)
	return errors.Join(pendingErr, stagedErr)
}

func purgePendingUploads(ctx context.Context, pool *pgxpool.Pool, objects PendingObjects) error {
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

func purgeStagedObjects(ctx context.Context, pool *pgxpool.Pool, objects PendingObjects) error {
	var after time.Time
	var id value.ID
	var failed int
	deleteFailed := errors.New("staged object delete failed")
	for {
		var done bool
		err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			var uploadID, unit value.ID
			var key string
			err := tx.QueryRow(ctx, `SELECT created_at,id,upload_id,unit_id,object_key FROM document.staged_object
 WHERE state='staging' AND (created_at,id)>($1,$2) ORDER BY created_at,id LIMIT 1`, after, id).Scan(&after, &id, &uploadID, &unit, &key)
			if errors.Is(err, pgx.ErrNoRows) {
				done = true
				return nil
			}
			if err != nil {
				return fmt.Errorf("read staged object: %w", err)
			}
			return resolveStaged(ctx, tx, objects, id, uploadID, unit, key, deleteFailed)
		})
		if errors.Is(err, deleteFailed) {
			failed++
			continue
		}
		if err != nil {
			return fmt.Errorf("purge staged objects: %w", err)
		}
		if done {
			break
		}
	}
	if failed > 0 {
		return fmt.Errorf("purge staged objects: %d deletions failed", failed)
	}
	return nil
}

func resolveStaged(ctx context.Context, tx pgx.Tx, objects PendingObjects, id, uploadID, unit value.ID, key string, deleteFailed error) error {
	var acquired bool
	if err := tx.QueryRow(ctx, `SELECT pg_try_advisory_xact_lock(hashtextextended($1,0))`, uploadLockKey(unit, uploadID)).Scan(&acquired); err != nil {
		return fmt.Errorf("try staged lock: %w", err)
	}
	if !acquired {
		return nil
	}
	var state string
	err := tx.QueryRow(ctx, `SELECT state FROM document.staged_object WHERE id=$1 AND state='staging' FOR UPDATE SKIP LOCKED`, id).Scan(&state)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("lock staged object: %w", err)
	}
	var committed bool
	err = tx.QueryRow(ctx, `SELECT EXISTS (SELECT FROM document.upload WHERE id=$1 AND status='claimed')
 OR EXISTS (SELECT FROM document.staged_object WHERE object_key=$2 AND state='committed')`, uploadID, key).Scan(&committed)
	if err != nil {
		return fmt.Errorf("check staged commitment: %w", err)
	}
	if committed {
		if _, err = tx.Exec(ctx, `UPDATE document.staged_object SET state='superseded',resolved_at=clock_timestamp()
 WHERE id=$1 AND state='staging'`, id); err != nil {
			return fmt.Errorf("supersede staged object: %w", err)
		}
		return nil
	}
	if err := objects.Delete(ctx, key); err != nil {
		return deleteFailed
	}
	if _, err = tx.Exec(ctx, `UPDATE document.staged_object SET state='deleted',resolved_at=clock_timestamp()
 WHERE object_key=$1 AND state='staging'`, key); err != nil {
		return fmt.Errorf("mark staged object deleted: %w", err)
	}
	return nil
}
