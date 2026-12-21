package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

func exportOwner(ctx context.Context) (string, error) {
	s, ok := tenancy.From(ctx)
	if !ok || !s.Write || s.Unit == (value.ID{}) || s.Subject == "" {
		return "", application.ErrReportDenied
	}
	return s.Subject, nil
}

func (r *SavingsRepository) StartExport(ctx context.Context, key string, params []byte) (application.Export, bool, error) {
	var e application.Export
	owner, err := exportOwner(ctx)
	if err != nil {
		return e, false, err
	}
	var replay bool
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,0))", "finance.report:"+owner); err != nil {
			return fmt.Errorf("lock exports: %w", err)
		}
		var same bool
		err := tx.QueryRow(ctx, `SELECT id,status,created_at,finished_at,delivery IS NOT NULL,parameters=$3::jsonb
 FROM report_export WHERE owner_subject=$1 AND request_key=$2`, owner, key, params).Scan(&e.ID, &e.Status, &e.Created, &e.Finished, &e.Available, &same)
		if err == nil {
			if !same {
				return application.ErrExportConflict
			}
			replay = true
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("replay export: %w", err)
		}
		var count int
		if err = tx.QueryRow(ctx, `SELECT count(*) FROM report_export WHERE owner_subject=$1 AND status='running'`, owner).Scan(&count); err != nil {
			return fmt.Errorf("count exports: %w", err)
		}
		if count >= 3 {
			return application.ErrExportLimit
		}
		e = application.Export{ID: value.NewID(), Status: "running", Created: r.clock.Now()}
		_, err = tx.Exec(ctx, `INSERT INTO report_export(id,owner_subject,request_key,parameters,created_at) VALUES($1,$2,$3,$4,$5)`, e.ID, owner, key, params, e.Created)
		if err != nil {
			return fmt.Errorf("start export: %w", err)
		}
		return nil
	})
	if err != nil {
		return e, replay, fmt.Errorf("start export transaction: %w", err)
	}
	return e, replay, nil
}

func (r *SavingsRepository) FinishExport(ctx context.Context, id value.ID, file []byte) error {
	owner, err := exportOwner(ctx)
	if err != nil {
		return err
	}
	return db.InTenantBatch(ctx, r.pool, func(b *pgx.Batch) {
		b.Queue(`UPDATE report_export SET status=CASE WHEN $3::bytea IS NULL THEN 'failed' ELSE 'succeeded' END,delivery=$3,finished_at=$4
 WHERE id=$1 AND owner_subject=$2 AND status='running'`, id, owner, file, r.clock.Now())
	})
}

func (r *SavingsRepository) ReadExport(ctx context.Context, id value.ID, file bool) (application.Export, error) {
	var e application.Export
	owner, err := exportOwner(ctx)
	if err != nil {
		return e, err
	}
	err = db.InTenantBatch(ctx, r.pool, func(b *pgx.Batch) {
		b.Queue(`SELECT id,status,created_at,finished_at,delivery IS NOT NULL,parameters,CASE WHEN $3 THEN delivery END FROM report_export WHERE id=$1 AND owner_subject=$2`, id, owner, file).QueryRow(func(row pgx.Row) error {
			err := row.Scan(&e.ID, &e.Status, &e.Created, &e.Finished, &e.Available, &e.Params, &e.File)
			if errors.Is(err, pgx.ErrNoRows) {
				return application.ErrReportMissing
			}
			if err != nil {
				return fmt.Errorf("read export: %w", err)
			}
			return nil
		})
	})
	return e, err
}
