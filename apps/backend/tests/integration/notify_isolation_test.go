//go:build integration

package integration

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/notify"
)

func TestNotifyIsolation(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, notify.Module)
	connect := func(url string) *pgxpool.Pool {
		t.Helper()
		p, err := pgxpool.New(ctx, url)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(p.Close)
		return p
	}
	app, worker, reconcile := connect(d.AppURL), connect(d.WorkerURL), connect(d.ReconcileURL)
	a, b := value.NewID(), value.NewID()
	const denied = -1
	check := func(t *testing.T, pool *pgxpool.Pool, unit value.ID, want int64, stmt string, args ...any) {
		t.Helper()
		var tag pgconn.CommandTag
		err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			// The worker also inherits application privileges. Exercise just its relay grants.
			if pool == worker {
				if _, err := tx.Exec(ctx, "SET LOCAL ROLE cendekia_relay"); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := tx.Exec(ctx, "SELECT set_config('app.unit_id',$1,true)", unit.String()); err != nil {
				t.Fatal(err)
			}
			var e error
			tag, e = tx.Exec(ctx, stmt, args...)
			return e
		})
		var dbErr *pgconn.PgError
		if want == denied && errors.As(err, &dbErr) && dbErr.Code == "42501" {
			return
		}
		if err != nil || tag.RowsAffected() != want {
			t.Fatalf("%s: got %d rows, %v, want %d", stmt, tag.RowsAffected(), err, want)
		}
	}
	for _, tc := range []struct{ table, insert, update string }{
		{"notification", `INSERT INTO notify.notification(unit_id,id,recipient_staff_id,template,title,body,source_key,created_at) VALUES($1,gen_random_uuid(),gen_random_uuid(),'test','title','body','key',now())`, "read_at=now()"},
		{"email_delivery", `INSERT INTO notify.email_delivery(unit_id,id,address_hash,template,params,source_key,status,queued_at) VALUES($1,gen_random_uuid(),'hash','test','{}','key','queued',now())`, "status='sent'"},
		{"email_suppression", `INSERT INTO notify.email_suppression(unit_id,address_hash,reason,created_at) VALUES($1,'hash','complaint',now())`, "reason='hard_bounce'"},
		{"inbox", `INSERT INTO notify.inbox(unit_id,event_id,handler) VALUES($1,gen_random_uuid(),'test')`, "outcome='no_recipient'"},
		{"outbox", `INSERT INTO notify.outbox(unit_id,id,name,occurred_at,payload) VALUES($1,gen_random_uuid(),'test',now(),'{}')`, "published_at=now()"},
	} {
		t.Run(tc.table, func(t *testing.T) {
			table := pgx.Identifier{"notify", tc.table}.Sanitize()
			read := "SELECT * FROM " + table
			update := "UPDATE " + table + " SET " + tc.update
			remove := "DELETE FROM " + table
			check(t, app, a, denied, tc.insert, b)
			check(t, app, b, 1, tc.insert, b)
			check(t, app, b, 1, read)
			check(t, app, a, 0, read)
			if tc.table == "outbox" {
				check(t, app, a, denied, update)
				check(t, worker, a, 1, read)
				check(t, worker, a, 1, update)
				check(t, worker, a, denied, "UPDATE notify.outbox SET payload='{}'")
			} else {
				check(t, app, a, 0, update)
				check(t, worker, b, denied, read)
				check(t, worker, b, denied, update)
			}
			check(t, worker, b, denied, tc.insert, b)
			check(t, worker, b, denied, remove)
			check(t, reconcile, b, denied, tc.insert, b)
			check(t, reconcile, b, denied, update)
			if tc.table == "inbox" || tc.table == "outbox" {
				check(t, app, a, denied, remove)
				check(t, reconcile, b, denied, read)
				check(t, reconcile, b, denied, remove)
				return
			}
			check(t, app, a, 0, remove)
			check(t, reconcile, a, 0, read)
			check(t, reconcile, a, 0, remove)
			check(t, reconcile, b, 1, read)
			if tc.table == "email_delivery" {
				check(t, reconcile, a, 0, "UPDATE notify.email_delivery SET address=NULL,secret_params=NULL")
				check(t, reconcile, b, 1, "UPDATE notify.email_delivery SET address=NULL,secret_params=NULL")
			}
			check(t, reconcile, b, 1, remove)
		})
	}
}
