//go:build integration

package integration

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// foundationWorld is the school of booksWorld with a second school beside it, a board member of both, and a third school that is
// not in the view of the foundation.
type foundationWorld struct {
	*booksWorld
	foundation, first, second, hidden value.ID
	board                             string
}

func newFoundationWorld(t *testing.T) foundationWorld {
	t.Helper()
	w := foundationWorld{booksWorld: newBooksWorld(t, "consolidation"), second: value.NewID(), hidden: value.NewID(), board: value.NewID().String()}
	w.first = w.unit
	if err := w.db.Owner.QueryRow(t.Context(), `SELECT foundation_id FROM auth.account WHERE id=$1`, w.treasurer).Scan(&w.foundation); err != nil {
		t.Fatal(err)
	}
	for _, u := range []value.ID{w.second, w.hidden} {
		w.exec(`INSERT INTO org.unit(id,name,institution_id,level) SELECT $1,$3,institution_id,'mi' FROM org.unit WHERE id=$2`, u, w.first, "Sekolah "+u.String()[30:])
		w.exec(`INSERT INTO entitlement.activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by)
 SELECT gen_random_uuid(),agreement_id,$1,module,starts_on,ends_on,created_by FROM entitlement.activation WHERE unit_id=$2`, u, w.first)
		w.exec(`INSERT INTO access.membership(unit_id,account_id,foundation_id,read_only) VALUES ($1,$2,$3,false)`, u, w.treasurer, w.foundation)
		w.exec(`INSERT INTO access.membership_role(unit_id,account_id,role) VALUES ($1,$2,'treasurer')`, u, w.treasurer)
		w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('accounting.books',$1,true)`, u)
	}
	w.exec(`INSERT INTO auth.account(id,clerk_user_id,kind,foundation_id) VALUES ($1,$2,'board',$3)`, w.board, "board", w.foundation)
	for _, u := range []value.ID{w.first, w.second, w.hidden} {
		w.exec(`INSERT INTO access.membership(unit_id,account_id,foundation_id,read_only) VALUES ($1,$2,$3,true)`, u, w.board, w.foundation)
		w.exec(`INSERT INTO access.membership_role(unit_id,account_id,role) VALUES ($1,$2,'foundation_board')`, u, w.board)
		if u != w.hidden {
			w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('consolidation.foundation',$1,true)`, u)
		}
	}
	return w
}

// read calls a foundation operation. The unit header is left as it is, because the foundation scope must ignore it.
func (w foundationWorld) read(subject, path string, foundation value.ID) *httptest.ResponseRecorder {
	return w.call(subject, "GET", path, "", tenancy.FoundationHeader, foundation.String())
}

// AC-001 and AC-002: each school has its own figures, what it does not use is absent, and only the board reads.
func TestFoundationOverview(t *testing.T) {
	t.Parallel()
	w := newFoundationWorld(t)
	w.bill("2027-01-20", 300000)
	w.bill("2027-02-03", 100000)
	marks := fmt.Sprintf(`[{"studentId":"%s","status":"hadir","late":true},{"studentId":"%s","status":"sakit","late":false}]`, w.students["a1"], w.students["a2"])
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('attendance.daily_register',$1,true)`, w.first)
	for n, m := range []string{strings.ReplaceAll(marks, "sakit", "alpa"), marks} {
		w.exec(`INSERT INTO attendance.register_revision(id,unit_id,register_id,class_group_id,school_day,semester_id,revision,actor_id,request_key,fingerprint,basis,marks,reason,correct_through,created_at)
 VALUES (gen_random_uuid(),$1,$2,$3,'2027-02-11',$4,$5::int,$2,$5::text,repeat('a',64),repeat('b',64),$6,CASE WHEN $5::int=1 THEN '' ELSE 'entry_error' END,'2027-02-14',now())`,
			w.first, w.staff["homeroom_a"], w.classes["homeroom_a"], w.semester, n+1, m)
	}

	const path = "/consolidation/foundation/overview"
	out := w.must(w.read(w.board, path, w.foundation), 200)
	units := rows(out, "units")
	if len(units) != 2 || out["month"] != "2027-02-01" {
		t.Fatalf("the board sees %v", out)
	}
	one, two := lineOf(units, "unitId", w.first.String()), lineOf(units, "unitId", w.second.String())
	if number(one, "pupils") != 4 || number(one, "staff") != 7 || number(one, "attendance", "present") != 1 || number(one, "attendance", "counted") != 2 {
		t.Errorf("people of the first school: %v", one)
	}
	if number(one, "fees", "billed") != 100000 || number(one, "fees", "received") != 50000 || number(one, "fees", "unpaid") != 200000 {
		t.Errorf("fees of the first school: %v", one["fees"])
	}
	for _, key := range []string{"attendance", "savings", "fees", "unlockedSince"} {
		if two[key] != nil {
			t.Errorf("the second school has %s = %v without using it", key, two[key])
		}
	}
	if number(two, "pupils") != 0 {
		t.Errorf("the second school counts pupils of the first: %v", two)
	}

	for _, who := range []string{w.treasurer, w.head, w.home} {
		w.refused(w.read(who, path, w.foundation), 403, "forbidden")
	}
	w.refused(w.read(w.board, path, value.NewID()), 403, "no-membership")
}

// AC-004: money between two schools counts once, one side alone is a difference, and a school without books is named.
func TestFoundationStatements(t *testing.T) {
	t.Parallel()
	w := newFoundationWorld(t)
	const path = "/accounting/foundation/statements?from=2027-01-01&to=2027-02-12"
	w.open()
	w.record("sent", w.entry("2027-02-02", "5810", "1130", w.general, 250000))

	alone := w.must(w.read(w.board, path, w.foundation), 200)
	if units := rows(alone, "units"); len(units) != 2 || lineOf(units, "unitId", w.second.String())["statement"] != nil {
		t.Errorf("a school without books: %v", units)
	}
	if number(alone, "unmatched") == 0 {
		t.Errorf("money that left and never arrived is not a difference: %v", alone["unmatched"])
	}

	w.unit = w.second
	w.open()
	w.record("came", w.entry("2027-02-03", "1130", "4310", w.general, 250000))
	w.unit = w.first
	both := w.must(w.read(w.board, path, w.foundation), 200)
	if number(both, "unmatched") != 0 {
		t.Errorf("unmatched = %v", both["unmatched"])
	}
	if total := fmt.Sprint(both["total"]); strings.Contains(total, "from_units") || strings.Contains(total, "to_units") {
		t.Errorf("the total still has money between schools: %s", total)
	}

	for _, who := range []string{w.treasurer, w.head} {
		w.refused(w.read(who, path, w.foundation), 403, "forbidden")
	}
	w.refused(w.read(w.board, "/accounting/foundation/statements?from=2027-03-01&to=2027-02-12", w.foundation), 422, "period-invalid")
}
