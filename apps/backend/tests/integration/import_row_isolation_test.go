//go:build integration

package integration

import (
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/importer"
)

func TestImportRowIsolation(t *testing.T) {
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
		_, e = tx.Exec(ctx, `INSERT INTO importer.import_row(id,import_id,sheet,row_number,cells,display) VALUES ($1,$2,'students',2,'{}','{}')`, value.NewID(), id)
		return e
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"import", "job", "import_row"} {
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
				if n != tc.want {
					t.Fatalf("%s visible %d, want %d", table, n, tc.want)
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			if tc.scope.Unit != unit {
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
}
