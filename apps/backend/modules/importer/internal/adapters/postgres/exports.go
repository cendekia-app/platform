package postgres

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	a "github.com/cendekia-app/platform/apps/backend/modules/importer/internal/application"
)

const exportSelect = `SELECT e.id,j.id,e.source,e.format,coalesce(e.csv_delimiter,''),e.filters,
 CASE WHEN e.status='succeeded' AND e.expires_at<=now() THEN 'expired' ELSE e.status END,
 e.row_count,coalesce(e.error_code,''),e.created_at,e.expires_at,coalesce(e.object_key,''),e.parts
 FROM importer.export e JOIN importer.job j ON j.export_id=e.id AND j.unit_id=e.unit_id
 WHERE e.subject=$1`

func scanExport(r pgx.Row) (a.Export, error) {
	var x a.Export
	err := r.Scan(&x.ID, &x.JobID, &x.Source, &x.Format, &x.Delimiter, &x.Filters, &x.Status, &x.Count, &x.Code, &x.Created, &x.Expires, &x.Key, &x.Parts)
	if errors.Is(err, pgx.ErrNoRows) {
		return x, a.ErrMissing
	}
	if err != nil {
		return x, fmt.Errorf("read export: %w", err)
	}
	return x, nil
}

func (s Store) Lookup(ctx context.Context, id value.ID) (x a.Export, err error) {
	err = s.run(ctx, func(tx pgx.Tx, subject string) error {
		x, err = scanExport(tx.QueryRow(ctx, exportSelect+" AND e.id=$2", subject, id))
		return err
	})
	return
}

func (s Store) History(ctx context.Context, status string, limit, offset int32) (list []a.Export, err error) {
	err = s.run(ctx, func(tx pgx.Tx, subject string) error {
		rows, e := tx.Query(ctx, exportSelect+` AND ($2='' OR (CASE WHEN e.status='succeeded' AND e.expires_at<=now() THEN 'expired' ELSE e.status END)=$2)
 ORDER BY e.created_at DESC,e.id LIMIT $3 OFFSET $4`, subject, status, limit, offset)
		if e != nil {
			return fmt.Errorf("list exports: %w", e)
		}
		list, e = pgx.CollectRows(rows, func(r pgx.CollectableRow) (a.Export, error) { return scanExport(r) })
		if e != nil {
			return fmt.Errorf("read export history: %w", e)
		}
		return nil
	})
	return
}

func (s Store) Reserve(ctx context.Context, key string, req a.ExportRequest) (x a.Export, err error) {
	if req.Filters == nil {
		req.Filters = map[string]string{}
	}
	raw, _ := json.Marshal(req)
	hash := sha256.Sum256(raw)
	err = s.run(ctx, func(tx pgx.Tx, subject string) error {
		if _, e := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended(tenancy.current_unit()::text||$1,0))`, subject); e != nil {
			return fmt.Errorf("lock exports: %w", e)
		}
		var old []byte
		e := tx.QueryRow(ctx, `SELECT id,request_hash FROM importer.export WHERE unit_id=tenancy.current_unit() AND subject=$1 AND request_key=$2`, subject, key).Scan(&x.ID, &old)
		if e == nil {
			if !bytes.Equal(old, hash[:]) {
				return a.ErrKeyReused
			}
			x, err = scanExport(tx.QueryRow(ctx, exportSelect+" AND e.id=$2", subject, x.ID))
			x.Status, x.Count, x.Expires, x.Code, x.Key, x.Replay = "queued", nil, nil, "", "", true
			return err
		}
		if !errors.Is(e, pgx.ErrNoRows) {
			return fmt.Errorf("lookup export: %w", e)
		}
		var n int
		e = tx.QueryRow(ctx, `SELECT count(*) FROM importer.export WHERE unit_id=tenancy.current_unit() AND subject=$1 AND status IN ('queued','running') AND source<>'import_errors'`, subject).Scan(&n)
		if e != nil {
			return fmt.Errorf("count exports: %w", e)
		}
		if n >= 3 {
			return a.ErrRunning
		}
		x = a.Export{ExportRequest: req, ID: value.NewID(), JobID: value.NewID(), Status: "queued", Created: s.Clock.Now().UTC().Truncate(time.Microsecond)}
		if _, e = tx.Exec(ctx, `INSERT INTO importer.export(id,subject,source,format,csv_delimiter,filters,status,created_at,request_key,request_hash)
 VALUES($1,$2,$3,$4,nullif($5,''),$6,'queued',$7,$8,$9)`, x.ID, subject, x.Source, x.Format, x.Delimiter, x.Filters, x.Created, key, hash[:]); e != nil {
			return fmt.Errorf("reserve export: %w", e)
		}
		_, e = tx.Exec(ctx, `INSERT INTO importer.job(id,subject,kind,export_id,status,created_at) VALUES($1,$2,'export',$3,'queued',$4)`, x.JobID, subject, x.ID, x.Created)
		if e != nil {
			return fmt.Errorf("queue export: %w", e)
		}
		return nil
	})
	return
}

func (s Store) Claim(ctx context.Context, id value.ID) (x a.Export, err error) {
	err = s.run(ctx, func(tx pgx.Tx, subject string) error {
		x, err = scanExport(tx.QueryRow(ctx, exportSelect+" AND e.id=$2 AND e.status='queued' FOR UPDATE OF e", subject, id))
		if err != nil {
			return err
		}
		if _, e := tx.Exec(ctx, `UPDATE importer.export SET status='running',updated_at=now() WHERE id=$1`, id); e != nil {
			return fmt.Errorf("start export: %w", e)
		}
		_, e := tx.Exec(ctx, `UPDATE importer.job SET status='running' WHERE export_id=$1`, id)
		if e != nil {
			return fmt.Errorf("claim export: %w", e)
		}
		return nil
	})
	return
}

func (s Store) Reject(ctx context.Context, id value.ID, code string) error {
	return s.run(ctx, func(tx pgx.Tx, subject string) error {
		_, e := tx.Exec(ctx, `WITH failed AS (UPDATE importer.export SET status='failed',filters='{}',error_code=$3,updated_at=now()
 WHERE id=$1 AND subject=$2 AND status IN ('running','queued') RETURNING id)
 UPDATE importer.job SET status='failed',error_code=$3,finished_at=now() WHERE export_id IN (SELECT id FROM failed)`, id, subject, code)
		if e != nil {
			return fmt.Errorf("fail export: %w", e)
		}
		return nil
	})
}

func exportKey(unit, id value.ID) string {
	return "units/" + unit.String() + "/importer.export/" + id.String()
}

func exportRead(x a.Export, file a.File) audit.Read {
	details := &audit.ExportDetails{Format: x.Format, Filters: []string{}}
	for k, v := range x.Filters {
		details.Filters = append(details.Filters, k)
		if k == "q" {
			n := utf8.RuneCountInString(v)
			details.QueryLength = &n
		}
	}
	slices.Sort(details.Filters)
	details.Columns = file.Parts
	return audit.Read{Operation: "createExport", Purpose: "export", TargetType: x.Source, TargetCount: file.Count, Export: details}
}

func (s Store) Deliver(ctx context.Context, x a.Export, file a.File) error {
	storage, ok := s.Objects.(delivery)
	if !ok {
		return a.ErrMissing
	}
	if s.Audit == nil || s.Audit.RecordRead(ctx, exportRead(x, file)) != nil {
		return a.ErrAudit
	}
	scope, _ := tenancy.From(ctx)
	key := exportKey(scope.Unit, x.ID)
	now := s.Clock.Now()
	// Reserve cleanup before PUT so an interrupted or ambiguous upload still expires.
	err := s.run(ctx, func(tx pgx.Tx, subject string) error {
		tag, e := tx.Exec(ctx, `UPDATE importer.export SET object_key=$3,expires_at=$4,filters='{}' WHERE id=$1 AND subject=$2 AND status='running'`, x.ID, subject, key, now.Add(24*time.Hour))
		if e != nil {
			return fmt.Errorf("reserve file: %w", e)
		}
		if tag.RowsAffected() != 1 {
			return a.ErrMissing
		}
		return nil
	})
	if err != nil {
		return err
	}
	if err = storage.Stage(ctx, nil, key, file.Data); err != nil {
		return err
	}
	return s.run(ctx, func(tx pgx.Tx, subject string) error {
		tag, e := tx.Exec(ctx, `UPDATE importer.export SET status='succeeded',row_count=$3,updated_at=$4,expires_at=$5,parts=$6 WHERE id=$1 AND subject=$2 AND status='running'`, x.ID, subject, file.Count, now, now.Add(24*time.Hour), append([]string{}, file.Parts...))
		if e != nil {
			return fmt.Errorf("finish export: %w", e)
		}
		if tag.RowsAffected() != 1 {
			return a.ErrMissing
		}
		if _, e = tx.Exec(ctx, `UPDATE importer.job SET status='succeeded',progress=100,finished_at=$2 WHERE export_id=$1`, x.ID, now); e != nil {
			return fmt.Errorf("finish export job: %w", e)
		}
		ev, e := event.New("importer.export_completed", scope.Unit, now, map[string]any{"unitId": scope.Unit, "exportId": x.ID, "subject": subject, "source": x.Source, "rowCount": file.Count})
		if e != nil {
			return fmt.Errorf("build export event: %w", e)
		}
		return event.Publish(ctx, tx, "importer", ev)
	})
}

func (s Store) Link(ctx context.Context, x a.Export, fileName string) (string, error) {
	storage, ok := s.Objects.(interface {
		DownloadFile(ctx context.Context, key, name string, until time.Time) (string, error)
	})
	scope, _ := tenancy.From(ctx)
	if !ok || x.Key != exportKey(scope.Unit, x.ID) || x.Expires == nil || x.Expires.Sub(s.Clock.Now()) < time.Second {
		return "", a.ErrMissing
	}
	read := audit.Read{
		Operation: "getExport", Purpose: "export", TargetType: "importer.export", TargetIDs: []value.ID{x.ID},
		Export: &audit.ExportDetails{Format: x.Format, Filters: []string{}, Columns: x.Parts},
	}
	if x.Count != nil {
		read.TargetCount = *x.Count
	}
	if s.Audit == nil || s.Audit.RecordRead(ctx, read) != nil {
		return "", a.ErrAudit
	}
	return storage.DownloadFile(ctx, x.Key, fileName, *x.Expires)
}

// ActiveAccount rechecks the authenticated subject at request, job and link time.
func (s Store) ActiveAccount(ctx context.Context) bool {
	return s.Authority.active(ctx)
}
