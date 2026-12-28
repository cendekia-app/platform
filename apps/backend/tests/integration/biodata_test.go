//go:build integration

package integration

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type biodataWorld struct {
	reportWorld
	operator string
}

func newBiodataWorld(t *testing.T) biodataWorld {
	t.Helper()
	w := biodataWorld{reportWorld: reportWorld{savingsWorld: savingsWorldOn(t, nil)}}
	w.operator = w.subjects["operator"]
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('people.biodata',$1,true)`, w.unit)
	return w
}

func biodataPath(student value.ID, rest string) string {
	return "/people/students/" + student.String() + rest
}

func answers(pairs ...string) string {
	out := make([]string, 0, len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		out = append(out, fmt.Sprintf(`{"key":%q,"value":%q}`, pairs[i], pairs[i+1]))
	}
	return `{"answers":[` + strings.Join(out, ",") + `]}`
}

func (w biodataWorld) save(who, path, body, version string) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.call(who, "PUT", path, body, "If-Match", `"`+version+`"`)
}

func answerOf(part map[string]any, key string) any {
	return lineOf(rows(part, "answers"), "key", key)["value"]
}

func TestBiodataIsOffByDefault(t *testing.T) {
	t.Parallel()
	w := reportWorld{savingsWorld: savingsWorldOn(t, nil)}
	w.refused(w.call(w.subjects["operator"], "GET", biodataPath(w.students["a1"], "/biodata"), ""), 403, "biodata-off")
}

// AC-001 of 0059: biodata saves and returns by part, and what is refused.
func TestBiodataByPart(t *testing.T) {
	t.Parallel()
	w := newBiodataWorld(t)
	child := w.students["a1"]
	address := biodataPath(child, "/biodata/address")

	parts := rows(w.must(w.call(w.operator, "GET", biodataPath(child, "/biodata"), ""), 200), "parts")
	if len(parts) != 10 || len(rows(lineOf(parts, "key", "child"), "answers")) != 0 || lineOf(parts, "key", "health")["sensitive"] != true {
		t.Fatalf("parts = %v", parts)
	}
	first := w.must(w.save(w.operator, address, answers("street", "Jl. Contoh 1", "city", "Bandung"), "1"), 200)
	if number(first, "version") != 2 || answerOf(first, "city") != "Bandung" {
		t.Errorf("saved %v", first)
	}
	w.refused(w.save(w.operator, address, answers("city", "Bogor"), "1"), 412, "version-conflict")
	second := w.must(w.save(w.operator, address, answers("city", "Bogor"), "2"), 200)
	if number(second, "version") != 3 || answerOf(second, "street") != nil {
		t.Errorf("a part is replaced whole: %v", second)
	}
	for name, body := range map[string]string{"unknown": answers("nope", "x"), "type": answers("postal_code", "abc"), "choice": answers("transport", "rocket")} {
		if rec := w.save(w.operator, address, body, "3"); rec.Code != 422 || strings.Contains(rec.Body.String(), "rocket") {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body)
		}
	}
	if rec := w.save(w.operator, biodataPath(child, "/biodata/health"), answers("allergy", "Kacang"), "1"); rec.Code != 422 {
		t.Errorf("health through the ordinary door: %d", rec.Code)
	}

	// Health has a permission of its own. The homeroom teacher reads the ordinary parts of their own class.
	health := biodataPath(child, "/sensitive-biodata/health")
	w.must(w.save(w.operator, health, answers("allergy", "Kacang tanah"), "1"), 200)
	if got := w.must(w.call(w.operator, "GET", health, ""), 200); answerOf(got, "allergy") != "Kacang tanah" {
		t.Errorf("health = %v", got)
	}
	homeroom := w.subjects["homeroom_a"]
	seen := w.must(w.call(homeroom, "GET", biodataPath(child, "/biodata"), ""), 200)
	if strings.Contains(fmt.Sprint(seen), "Kacang") || answerOf(lineOf(rows(seen, "parts"), "key", "address"), "city") != "Bogor" {
		t.Errorf("the homeroom teacher reads %v", seen)
	}
	w.refused(w.call(homeroom, "GET", health, ""), 403, "forbidden")
	w.refused(w.save(homeroom, address, answers("city", "Depok"), "3"), 403, "forbidden")
	if rec := w.call(homeroom, "GET", biodataPath(w.students["b1"], "/biodata"), ""); rec.Code != 403 && rec.Code != 404 {
		t.Errorf("a pupil of another class: %d", rec.Code)
	}
	w.refused(w.call(w.subjects["treasurer"], "GET", biodataPath(child, "/biodata"), ""), 403, "forbidden")
	w.refused(w.call(w.operator, "GET", biodataPath(value.NewID(), "/biodata"), ""), 404, "not-found")

	// BR-003: sealed at rest, and no trace names an answer.
	if n := w.count(`SELECT count(*) FROM people.student_biodata WHERE encode(ciphertext,'escape') LIKE '%Kacang%' OR encode(ciphertext,'escape') LIKE '%Bogor%'`); n != 0 {
		t.Error("an answer is readable in the table")
	}
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE unit_id=$1 AND action IN ('people.biodata.update','people.sensitive_biodata.update')`, w.unit); n != 3 {
		t.Errorf("%d audit entries, want 3", n)
	}
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE changes::text ~ 'Kacang|Bogor|Bandung'`); n != 0 {
		t.Error("the audit names an answer")
	}

	w.exec(`UPDATE people.student SET status='withdrawn' WHERE id=$1`, child)
	w.refused(w.save(w.operator, address, answers("city", "Depok"), "3"), 409, "student-read-only")
}

// otherUnit is a second school in which the same operator works.
func (w biodataWorld) otherUnit() value.ID {
	w.t.Helper()
	other := value.NewID()
	w.exec(`INSERT INTO org.unit(id,name,institution_id,level) SELECT $1,'Sekolah Lain',institution_id,level FROM org.unit WHERE id=$2`, other, w.unit)
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('people.biodata',$1,true)`, other)
	w.exec(`INSERT INTO entitlement.activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by)
 SELECT gen_random_uuid(),agreement_id,$1,module,starts_on,ends_on,created_by FROM entitlement.activation WHERE unit_id=$2`, other, w.unit)
	w.exec(`INSERT INTO access.membership(unit_id,account_id,foundation_id,read_only) SELECT $1,account_id,foundation_id,false FROM access.membership WHERE unit_id=$2 AND account_id=$3`, other, w.unit, w.operator)
	w.exec(`INSERT INTO access.membership_role(unit_id,account_id,role) VALUES ($1,$2,'operator')`, other, w.operator)
	return other
}

// Another unit sees nothing, whatever ID it knows, and cannot write under a forged unit.
func TestBiodataStaysInItsUnit(t *testing.T) {
	t.Parallel()
	w := newBiodataWorld(t)
	child := w.students["a1"]
	w.must(w.save(w.operator, biodataPath(child, "/biodata/child"), answers("nickname", "Ana"), "1"), 200)
	other := w.otherUnit()
	for _, rec := range []*httptest.ResponseRecorder{
		w.call(w.operator, "GET", biodataPath(child, "/biodata"), "", tenancy.Header, other.String()),
		w.call(w.operator, "PUT", biodataPath(child, "/biodata/child"), answers("nickname", "Lain"), "If-Match", `"2"`, tenancy.Header, other.String()),
	} {
		w.refused(rec, 404, "not-found")
	}
}

// Two people who save a new part at once cannot both win.
func TestBiodataSavedTwiceAtOnce(t *testing.T) {
	t.Parallel()
	w := newBiodataWorld(t)
	path := biodataPath(w.students["a1"], "/biodata/child")
	codes := make([]int, 6)
	var all sync.WaitGroup
	for n := range codes {
		all.Go(func() { codes[n] = w.save(w.operator, path, answers("nickname", fmt.Sprint("Ana ", n)), "1").Code })
	}
	all.Wait()
	won := 0
	for _, code := range codes {
		if code == 200 {
			won++
		} else if code != 412 {
			t.Errorf("status %d", code)
		}
	}
	if won != 1 {
		t.Errorf("%d of %d saves won", won, len(codes))
	}
}
