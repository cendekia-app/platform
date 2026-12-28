package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/importer/internal/application"
)

func (s Store) Cancel(ctx context.Context, id value.ID, version int32) (i a.Import, err error) {
	err = s.run(ctx, func(tx pgx.Tx, _ string) error {
		current, e := scan(tx.QueryRow(ctx, `SELECT `+columns+` FROM importer.import WHERE id=$1 FOR UPDATE`, id))
		if e != nil {
			return e
		}
		if current.Version != version {
			return a.ErrVersion
		}
		if current.Status != "ready" && current.Status != "has_errors" && current.Status != "validating" {
			return a.ErrConflict
		}
		i, e = scan(tx.QueryRow(ctx, `UPDATE importer.import SET status='cancelled',version=version+1,updated_at=now() WHERE id=$1 RETURNING `+columns, id))
		return e
	})
	return
}

// Sweep discovers only unit IDs. Every read and write of an import runs
// under a single writable unit, including retries after object-store errors.
func (s Store) Sweep(ctx context.Context, now time.Time) error {
	rows, err := s.Pool.Query(ctx, "SELECT * FROM importer.due_import_units() UNION SELECT * FROM importer.due_export_units() UNION SELECT * FROM importer.stalled_import_units()")
	if err != nil {
		return fmt.Errorf("discover import retention: %w", err)
	}
	units, err := pgx.CollectRows(rows, pgx.RowTo[value.ID])
	if err != nil {
		return fmt.Errorf("read retention units: %w", err)
	}
	var result error
	for _, unit := range units {
		scoped := tenancy.With(ctx, tenancy.Scope{Unit: unit, Write: true, Subject: "import-retention"})
		result = errors.Join(result, s.Purge(scoped, now), s.purgeExports(scoped, unit, now))
	}
	return result
}

type expiredFile struct {
	id  value.ID
	key string
}

func (s Store) Purge(ctx context.Context, cutoff time.Time) error {
	if err := s.recoverStalled(ctx, cutoff); err != nil {
		return err
	}
	var storageErr error
	err := s.run(ctx, func(tx pgx.Tx, _ string) error {
		rows, e := tx.Query(ctx, `UPDATE importer.import SET
 status=CASE WHEN status IN ('validating','ready','has_errors','committing') THEN 'expired' ELSE status END,
 file_name=CASE WHEN kind='workbook' THEN 'impor.xlsx' ELSE 'impor.csv' END,
 purged_at=CASE WHEN object_key IS NULL THEN now() END,updated_at=now(),version=version+1
 WHERE purged_at IS NULL AND unit_id=tenancy.current_unit() AND
 (status IN ('failed','expired','cancelled','committed') OR
 (status IN ('validating','ready','has_errors','committing') AND expires_at <= $1))
 RETURNING id,coalesce(object_key,'')`, cutoff)
		if e != nil {
			return fmt.Errorf("expire imports: %w", e)
		}
		files, e := pgx.CollectRows(rows, func(r pgx.CollectableRow) (expiredFile, error) {
			var f expiredFile
			err := r.Scan(&f.id, &f.key)
			if err != nil {
				return f, fmt.Errorf("scan expired object: %w", err)
			}
			return f, nil
		})
		if e != nil {
			return fmt.Errorf("read expired imports: %w", e)
		}
		for _, f := range files {
			if _, e = tx.Exec(ctx, "DELETE FROM importer.import_row WHERE import_id=$1", f.id); e != nil {
				return fmt.Errorf("clear staged rows: %w", e)
			}
			if _, e = tx.Exec(ctx, "UPDATE importer.job SET status='failed',finished_at=now(),error_code='import-expired' WHERE import_id=$1 AND status IN ('queued','running')", f.id); e != nil {
				return fmt.Errorf("stop import job: %w", e)
			}
			if f.key == "" {
				continue
			}
			if s.Objects == nil || s.Objects.DeleteImport(ctx, f.key) != nil {
				storageErr = errors.New("import object deletion pending")
				continue
			}
			if _, e = tx.Exec(ctx, "UPDATE importer.import SET object_key=NULL,purged_at=now() WHERE id=$1", f.id); e != nil {
				return fmt.Errorf("clear import key: %w", e)
			}
		}
		return nil
	})
	return errors.Join(err, storageErr)
}

// Validate holds the job lock through owner writes and commit. Skip its live
// transaction. A later delivery can claim only a job still marked queued.
func (s Store) recoverStalled(ctx context.Context, now time.Time) error {
	return s.run(ctx, func(tx pgx.Tx, _ string) error {
		_, err := tx.Exec(ctx, `WITH stalled AS (
 SELECT id FROM importer.job WHERE unit_id=tenancy.current_unit() AND kind IN ('import_validate','import_commit')
 AND status IN ('queued','running') AND created_at<$1 FOR UPDATE SKIP LOCKED
 ), failed AS (
 UPDATE importer.job j SET status='failed',finished_at=$2,error_code=CASE WHEN kind='import_commit' THEN 'commit-failed' ELSE 'validation-failed' END
 FROM stalled WHERE j.id=stalled.id RETURNING j.id,j.import_id
 )
 UPDATE importer.import i SET status=CASE WHEN i.status='committing' THEN 'ready' ELSE 'failed' END,version=version+1,updated_at=$2
 FROM failed WHERE i.id=failed.import_id AND i.job_id=failed.id AND i.status IN ('committing','validating')`, now.Add(-15*time.Minute), now)
		if err != nil {
			return fmt.Errorf("recover stalled imports: %w", err)
		}
		// Lock the export before its job, as Claim and Deliver do. A late Deliver finds no running export and stops.
		if _, err = tx.Exec(ctx, `WITH stalled AS (
 SELECT e.id FROM importer.export e JOIN importer.job j ON j.export_id=e.id AND j.unit_id=e.unit_id
 WHERE e.unit_id=tenancy.current_unit() AND e.status IN ('queued','running') AND j.created_at<$1 FOR UPDATE OF e SKIP LOCKED
 ), failed AS (
 UPDATE importer.export e SET status='failed',filters='{}',error_code='export-failed',updated_at=$2
 FROM stalled WHERE e.id=stalled.id RETURNING e.id
 )
 UPDATE importer.job j SET status='failed',finished_at=$2,error_code='export-failed'
 FROM failed WHERE j.export_id=failed.id`, now.Add(-15*time.Minute), now); err != nil {
			return fmt.Errorf("recover stalled exports: %w", err)
		}
		return nil
	})
}
