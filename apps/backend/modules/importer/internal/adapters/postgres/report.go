package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	a "github.com/cendekia-app/platform/apps/backend/modules/importer/internal/application"
)

type delivery interface {
	Stage(context.Context, pgx.Tx, string, []byte) error
	DownloadURL(context.Context, string) (string, error)
	Delete(context.Context, string) error
}

func (s Store) ErrorReport(ctx context.Context, id value.ID, format string, until time.Time) (string, error) {
	storage, ok := s.Objects.(delivery)
	if !ok {
		return "", errors.New("report storage unavailable")
	}
	scope, _ := tenancy.From(ctx)
	export := value.NewID()
	key := "units/" + scope.Unit.String() + "/importer.report/" + export.String()
	var data []byte
	err := s.run(ctx, func(tx pgx.Tx, subject string) error {
		var purged bool
		err := tx.QueryRow(ctx, `SELECT purged_at IS NOT NULL FROM importer.import WHERE id=$1 AND unit_id=tenancy.current_unit() FOR SHARE`, id).Scan(&purged)
		if errors.Is(err, pgx.ErrNoRows) {
			return a.ErrMissing
		}
		if err != nil {
			return fmt.Errorf("read report status: %w", err)
		}
		if purged {
			return a.ErrPurged
		}
		data, err = a.Report(format, diagnostics(ctx, tx, id))
		if err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	if s.Audit == nil || s.Audit.RecordRead(ctx, audit.Read{Operation: "getImportErrorReport", Purpose: "export", TargetType: "importer.import", TargetIDs: []value.ID{id}, TargetCount: 1}) != nil {
		return "", a.ErrAudit
	}
	err = s.run(ctx, func(tx pgx.Tx, subject string) error {
		_, err := tx.Exec(ctx, `INSERT INTO importer.export(id,subject,source,format,status,object_key,expires_at) VALUES($1,$2,'import_errors',$3,'running',$4,$5)`, export, subject, format, key, until)
		if err != nil {
			return fmt.Errorf("reserve report: %w", err)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	if err = storage.Stage(ctx, nil, key, data); err != nil {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		return "", errors.Join(err, s.run(cleanup, func(tx pgx.Tx, _ string) error {
			if _, e := tx.Exec(cleanup, "UPDATE importer.export SET status='failed',expires_at=now() WHERE id=$1", export); e != nil {
				return fmt.Errorf("fail report: %w", e)
			}
			return nil
		}))
	}
	err = s.run(ctx, func(tx pgx.Tx, _ string) error {
		_, e := tx.Exec(ctx, "UPDATE importer.export SET status='succeeded' WHERE id=$1", export)
		if e != nil {
			return fmt.Errorf("finish report: %w", e)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	return storage.DownloadURL(ctx, key)
}

func diagnostics(ctx context.Context, tx pgx.Tx, id value.ID) a.ReportRows {
	return func(emit func([]string) error) error {
		rows, err := tx.Query(ctx, `SELECT sheet,row_number,issues FROM importer.import_row WHERE import_id=$1 AND NOT excluded ORDER BY sheet,row_number`, id)
		if err != nil {
			return fmt.Errorf("read report issues: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var o a.Outcome
			if e := rows.Scan(&o.Sheet, &o.Number, &o.Issues); e != nil {
				return fmt.Errorf("read issue: %w", e)
			}
			if e := o.ReportIssues(emit); e != nil {
				return e
			}
		}
		if err = rows.Err(); err != nil {
			return fmt.Errorf("read report: %w", err)
		}
		return nil
	}
}

func (s Store) purgeExports(ctx context.Context, unit value.ID, now time.Time) error {
	var ids []value.ID
	err := s.run(ctx, func(tx pgx.Tx, _ string) error {
		rows, e := tx.Query(ctx, "SELECT id FROM importer.export WHERE object_key IS NOT NULL AND expires_at<=$1 AND unit_id=tenancy.current_unit()", now)
		if e != nil {
			return fmt.Errorf("find expired exports: %w", e)
		}
		ids, e = pgx.CollectRows(rows, pgx.RowTo[value.ID])
		if e != nil {
			return fmt.Errorf("collect expired exports: %w", e)
		}
		return nil
	})
	if err != nil {
		return err
	}
	for _, id := range ids {
		err = errors.Join(err, s.run(ctx, func(tx pgx.Tx, _ string) error {
			f := expiredFile{id: id}
			e := tx.QueryRow(ctx, "SELECT object_key FROM importer.export WHERE id=$1 AND object_key IS NOT NULL AND expires_at<=$2 AND unit_id=tenancy.current_unit() FOR UPDATE SKIP LOCKED", id, now).Scan(&f.key)
			if errors.Is(e, pgx.ErrNoRows) {
				return nil
			}
			if e != nil {
				return fmt.Errorf("lock expired export: %w", e)
			}
			storage, ok := s.Objects.(delivery)
			if !ok || f.key != exportKey(unit, f.id) && f.key != "units/"+unit.String()+"/importer.report/"+f.id.String() {
				return errors.New("invalid report storage")
			}
			if e := storage.Delete(ctx, f.key); e != nil {
				return e
			}
			if _, e := tx.Exec(ctx, "UPDATE importer.export SET status='expired',object_key=NULL,updated_at=now() WHERE id=$1", f.id); e != nil {
				return fmt.Errorf("expire report: %w", e)
			}
			return nil
		}))
	}
	return err
}
