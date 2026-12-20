//go:build integration

package integration

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

func TestIdentifierRetention(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, people.Module)
	connect := func(url string) *pgxpool.Pool {
		t.Helper()
		pool, err := pgxpool.New(ctx, url)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(pool.Close)
		return pool
	}
	owner, job, app := connect(d.OwnerURL), connect(d.ReconcileURL), connect(d.AppURL)
	a, b := value.NewID(), value.NewID()
	// Use one subject in both units so an incomplete revision join would cross tenants.
	subject := value.NewID()
	seed := func(unit, entity value.ID, age int, decided bool) value.ID {
		t.Helper()
		id := value.NewID()
		_, err := owner.Exec(ctx, `INSERT INTO people.identifier_candidate
    (id,unit_id,entity_kind,entity_id,namespace,version,ciphertext,key_version,recorded_by,created_at)
    VALUES ($1,$2,'student',$3,'nik',1,'x',1,$1,now()-interval '200 days'),
           (gen_random_uuid(),$2,'student',$3,'nik',2,'y',1,$1,now()-make_interval(days=>$4))`, id, unit, entity, age)
		if err != nil {
			t.Fatal(err)
		}
		if decided {
			_, err = owner.Exec(ctx, `INSERT INTO people.identifier_check
    (id,unit_id,candidate_id,issuer_source,outcome,checked_on,verified_by)
    VALUES ($1,$2,$1,'dukcapil_civil_record','conflict',current_date,$1)`, id, unit)
			if err != nil {
				t.Fatal(err)
			}
		}
		return id
	}
	expired := seed(a, subject, 90, true)
	other := seed(b, value.NewID(), 91, true)
	seed(b, subject, 89, true)
	seed(a, value.NewID(), 100, false)
	for _, stmt := range []string{"SELECT ciphertext FROM people.identifier_candidate", "UPDATE people.identifier_candidate SET purged_at=now()", "DELETE FROM people.identifier_check"} {
		if _, err := job.Exec(ctx, stmt); err == nil {
			t.Fatalf("reconcile unexpectedly allowed %s", stmt)
		}
	}
	if _, err := app.Exec(ctx, "SELECT people.purge_identifiers()"); err == nil {
		t.Fatal("application could purge")
	}
	scoped := tenancy.With(ctx, tenancy.Scope{Subject: "job:reconcile", Unit: a, Write: true})
	if err := db.InTenantBatch(scoped, job, func(batch *pgx.Batch) { batch.Queue("SELECT people.purge_identifiers()") }); err != nil {
		t.Fatal(err)
	}
	check := func(want int) time.Time {
		t.Helper()
		var kept, cleared, decisions int
		var at time.Time
		err := owner.QueryRow(ctx, `SELECT
    count(*) FILTER (WHERE ciphertext IS NOT NULL AND key_version=1 AND purged_at IS NULL),
    count(*) FILTER (WHERE ciphertext IS NULL AND key_version IS NULL AND purged_at IS NOT NULL
      AND id IN ($1,$2) AND recorded_by=id),
    (SELECT count(*) FROM people.identifier_check WHERE outcome='conflict'),
    max(purged_at) FILTER (WHERE id=$1)
    FROM people.identifier_candidate`, expired, other).Scan(&kept, &cleared, &decisions, &at)
		if err != nil || kept != 8-want || cleared != want || decisions != 3 {
			t.Fatalf("kept %d cleared %d decisions %d: %v", kept, cleared, decisions, err)
		}
		return at
	}
	first := check(1)
	for range 2 {
		if err := people.PurgeIdentifiers(ctx, d.ReconcileURL); err != nil {
			t.Fatal(err)
		}
		if !first.Equal(check(2)) {
			t.Fatal("retry changed purge time")
		}
	}
}
