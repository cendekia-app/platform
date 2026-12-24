//go:build integration

package integration

import (
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// TestSchoolEventsOverHTTP covers 0007 AC-068: one calendar entry from its first save to its removal.
func TestSchoolEventsOverHTTP(t *testing.T) {
	t.Parallel()
	f := newSetupFixture(t)
	const december = "/school-events?from=2026-12-01&to=2026-12-31"
	event := func(title, start, end, note string) string {
		return `{"title":"` + title + `","kind":"exam","startsOn":"` + start + `","endsOn":"` + end + `","note":"` + note + `"}`
	}

	f.trail.fail = true
	f.call(http.MethodPost, "/school-events", event("Ujian akhir", "2026-11-30", "2026-12-04", ""), 503, "audit-unavailable")
	f.trail.fail = false
	first := f.call(http.MethodPost, "/school-events", event(" Ujian akhir ", "2026-11-30", "2026-12-04", ""), 201, `"title":"Ujian akhir"`)
	f.call(http.MethodPost, "/school-events", event("Rapat", "2027-01-04", "2027-01-04", ""), 201, "Rapat")
	f.call(http.MethodPost, "/school-events", event("Ujian", "2026-12-04", "2026-12-01", ""), 422, "body.endsOn")

	// The exam week began in November and still belongs to December's page.
	if items := f.call(http.MethodGet, december, "", 200, "Ujian akhir").Items; len(items) != 1 || items[0].ID != first.ID {
		t.Fatalf("December shows %+v", items)
	}
	f.call(http.MethodGet, "/school-events?from=2026-12-31&to=2026-12-01", "", 422, "query.to")
	f.call(http.MethodGet, "/school-events?from=2026-01-01&to=2027-12-31", "", 422, "query.to")
	f.call(http.MethodGet, "/school-events", "", 422, "query.from")

	path := "/school-events/" + first.ID.String()
	f.call(http.MethodPut, path, event("Ujian akhir", "2026-11-30", "2026-12-04", "Pukul 07.30"), 200, "Pukul 07.30")
	f.call(http.MethodPost, path+"/remove", "", 412, "version-mismatch") // the fixture always sends version 1
	if _, err := f.db.Owner.Exec(f.ctx, "UPDATE roster.school_event SET version = 1 WHERE id = $1", first.ID); err != nil {
		t.Fatal(err)
	}
	f.call(http.MethodPost, path+"/remove", "", 200, "Ujian akhir")
	f.call(http.MethodPost, path+"/remove", "", 404, "not-found")
	f.call(http.MethodGet, december, "", 200, `"items":[]`)

	for action, changes := range map[string]string{
		"create": `[{"field":"kind","new":"exam"},{"field":"startsOn","new":"2026-11-30"}]`,
		"update": `[]`,
		"remove": `[{"field":"removed","old":"false","new":"true"}]`,
	} {
		var n int
		if err := f.db.Owner.QueryRow(f.ctx, "SELECT count(*) FROM audit.entry WHERE unit_id=$1 AND action=$2 AND changes @> $3::jsonb",
			f.unit, "roster.school_event."+action, changes).Scan(&n); err != nil || n != 1 {
			t.Errorf("%s: %d entries, %v", action, n, err)
		}
	}
	var leaked bool
	if err := f.db.Owner.QueryRow(f.ctx, "SELECT EXISTS (SELECT FROM audit.entry WHERE changes::text LIKE ANY (ARRAY['%07.30%', '%Ujian%']))").Scan(&leaked); err != nil || leaked {
		t.Fatalf("the event's text reached the audit trail: %v, %v", leaked, err)
	}
}

// TestSchoolEventsStayInTheirUnit proves that row-level security, not only the query, hides another unit's calendar.
func TestSchoolEventsStayInTheirUnit(t *testing.T) {
	t.Parallel()
	f := newSetupFixture(t)
	other := value.NewID()
	if _, err := f.db.Owner.Exec(f.ctx, `INSERT INTO roster.school_event (id, unit_id, title, kind, starts_on, ends_on)
 VALUES ($1, $2, 'Unit lain', 'activity', '2026-12-10', '2026-12-10')`, other, value.NewID()); err != nil {
		t.Fatal(err)
	}
	f.call(http.MethodGet, "/school-events?from=2026-12-01&to=2026-12-31", "", 200, `"items":[]`)
	f.call(http.MethodPost, "/school-events/"+other.String()+"/remove", "", 404, "not-found")

	pool, err := pgxpool.New(f.ctx, f.db.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	tx, err := pool.Begin(f.ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(f.ctx) }()
	if err := db.ScopeTx(f.ctx, tx); err != nil {
		t.Fatal(err)
	}
	var visible int
	if err := tx.QueryRow(f.ctx, "SELECT count(*) FROM roster.school_event").Scan(&visible); err != nil || visible != 0 {
		t.Fatalf("%d rows of another unit are visible, %v", visible, err)
	}
}
