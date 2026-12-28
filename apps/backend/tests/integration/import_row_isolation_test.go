//go:build integration

package integration

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/importer"
)

func TestImportRowIsolation(t *testing.T) {
	t.Parallel()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, importer.Module)
	ctx := t.Context()
	pool, err := pgxpool.New(ctx, d.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	unit, other, id, job := value.NewID(), value.NewID(), value.NewID(), value.NewID()
	as := func(scope tenancy.Scope, fn func(pgx.Tx) error) error {
		return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			if e := db.ScopeTx(tenancy.With(ctx, scope), tx); e != nil {
				return e
			}
			return fn(tx)
		})
	}
	err = as(tenancy.Scope{Unit: unit, Write: true}, func(tx pgx.Tx) error {
		_, e := tx.Exec(ctx, `INSERT INTO importer.import(id,job_id,request_key,request_hash,file_name,kind,source,origin,source_unit_namespace,source_unit_identifier,extracted_on,template_revision,status,created_by,expires_at) VALUES ($1,$2,'k','h','x.csv','students','correction','emis','nsm','001234567890',current_date,'1','validating','subject',now())`, id, job)
		if e != nil {
			return e
		}
		_, e = tx.Exec(ctx, `INSERT INTO importer.job(id,import_id,subject,kind,status) VALUES ($1,$2,'subject','import_validate','queued')`, job, id)
		if e != nil {
			return e
		}
		_, e = tx.Exec(ctx, `INSERT INTO importer.import_key(id,import_id,kind,key_digest,source,recorded) VALUES ($1,$2,'students',$3,'client_submission',true)`, value.NewID(), id, make([]byte, 32))
		if e != nil {
			return e
		}
		_, e = tx.Exec(ctx, `INSERT INTO importer.export(id,subject,source,format,status) VALUES ($1,'subject','import_errors','csv','queued')`, value.NewID())
		if e != nil {
			return e
		}
		if _, e = tx.Exec(ctx, `INSERT INTO importer.outbox VALUES(gen_random_uuid(),'test',tenancy.current_unit(),now(),'{}',NULL)`); e != nil {
			return e
		}
		_, e = tx.Exec(ctx, `INSERT INTO importer.import_row(id,import_id,sheet,row_number,cells,display) VALUES ($1,$2,'students',2,'{}','{}')`, value.NewID(), id)
		return e
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"import", "job", "import_row", "export", "import_key", "outbox"} {
		for _, tc := range []struct {
			scope tenancy.Scope
			want  int
		}{{tenancy.Scope{Unit: unit, Write: true}, 1}, {tenancy.Scope{Unit: other, Write: true}, 0}, {tenancy.Scope{Units: []value.ID{unit}}, 1}} {
			err = as(tc.scope, func(tx pgx.Tx) error {
				var n int
				e := tx.QueryRow(ctx, "SELECT count(*) FROM importer."+table).Scan(&n)
				if e != nil {
					return e
				}
				if table == "outbox" && !tc.scope.Write {
					tc.want = 0
				}
				if n != tc.want {
					t.Fatalf("%s visible %d, want %d", table, n, tc.want)
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			if tc.scope.Unit != unit && table != "import_key" && table != "outbox" {
				err = as(tc.scope, func(tx pgx.Tx) error {
					tag, e := tx.Exec(ctx, "UPDATE importer."+table+" SET id=id")
					if tag.RowsAffected() != 0 {
						t.Fatal("cross-unit update")
					}
					return e
				})
				if err != nil && tc.scope.Write {
					t.Fatal(err)
				}
			}
		}
	}
	if err = as(tenancy.Scope{Units: []value.ID{unit}}, func(tx pgx.Tx) error {
		tag, e := tx.Exec(ctx, `DELETE FROM importer.import_row WHERE import_id=$1`, id)
		if tag.RowsAffected() != 0 {
			t.Fatal("foundation reader deleted staged rows")
		}
		return e
	}); err != nil {
		t.Fatal(err)
	}
	if err = as(tenancy.Scope{Unit: other, Write: true}, func(tx pgx.Tx) error {
		_, e := tx.Exec(ctx, `INSERT INTO importer.import_row(id,unit_id,import_id,sheet,row_number,cells,display) VALUES ($1,$2,$3,'students',3,'{}','{}')`, value.NewID(), unit, id)
		return e
	}); err == nil {
		t.Fatal("cross-unit insert")
	}

	checkImporterOutbox(t, d.WorkerURL, unit, other, as)
}

func checkImporterOutbox(t *testing.T, workerURL string, unit, other value.ID, as func(tenancy.Scope, func(pgx.Tx) error) error) {
	t.Helper()
	ctx := t.Context()
	worker, err := pgxpool.New(ctx, workerURL)
	if err != nil {
		t.Fatal(err)
	}
	defer worker.Close()
	if _, err = worker.Exec(ctx, `INSERT INTO importer.outbox_failure(event_id,handler,event_name,unit_id,attempts,error_class)
 SELECT id,'test',name,unit_id,1,'test' FROM importer.outbox`); err != nil {
		t.Fatal(err)
	}
	var n int
	if err = worker.QueryRow(ctx, "SELECT count(*) FROM importer.outbox_failure").Scan(&n); err != nil || n != 1 {
		t.Fatalf("relay failure rows %d %v", n, err)
	}
	for _, scope := range []tenancy.Scope{{Unit: unit, Write: true}, {Unit: other, Write: true}, {Units: []value.ID{unit}}} {
		for _, statement := range []string{"UPDATE importer.import_key SET recorded=false", "DELETE FROM importer.import_key", "SELECT * FROM importer.due_import_units()", "SELECT * FROM importer.due_export_units()", "SELECT * FROM importer.stalled_import_units()", "SELECT * FROM importer.outbox_failure", "DELETE FROM importer.outbox_failure", "UPDATE importer.outbox SET published_at=now()"} {
			err = as(scope, func(tx pgx.Tx) error { _, e := tx.Exec(ctx, statement); return e })
			var pe *pgconn.PgError
			if !errors.As(err, &pe) || pe.Code != "42501" {
				t.Fatalf("expected permission denial for %s, got %v", statement, err)
			}
		}
	}
	err = as(tenancy.Scope{Unit: other, Write: true}, func(tx pgx.Tx) error {
		_, e := tx.Exec(ctx, `INSERT INTO importer.outbox VALUES(gen_random_uuid(),'test',$1,now(),'{}',NULL)`, unit)
		return e
	})
	var pe *pgconn.PgError
	if !errors.As(err, &pe) || pe.Code != "42501" {
		t.Fatalf("expected cross-unit outbox denial, got %v", err)
	}
}
