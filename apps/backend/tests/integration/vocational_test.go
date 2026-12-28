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

const (
	vocationalPartners = "/vocational/partners"
	internships        = "/vocational/placements"
	competencyTests    = "/vocational/tests"
	childVocational    = "/vocational/family/overview"
	childJournal       = "/vocational/family/journal/"
)

// vocationalWorld is a school with a portal and internships. homeroom_a and homeroom_b supervise. It is Friday 12
// February 2027, 10:00.
func vocationalWorld(t *testing.T) *studentWorld {
	t.Helper()
	w := newStudentWorld(t)
	w.exec(`INSERT INTO entitlement.activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by)
 SELECT $1,agreement_id,unit_id,'vocational',starts_on,ends_on,created_by FROM entitlement.activation WHERE unit_id=$2 AND module='finance'`, value.NewID(), w.unit)
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('vocational.internships',$1,true)`, w.unit)
	w.openDoor()
	w.subjects["principal"] = w.principal("kepala")
	return w
}

func partnerBody(name, until string, archived bool) string {
	agreement := `"agreement":""`
	if until != "" {
		agreement = `"agreement":"PKS-1","agreementUntil":"` + until + `"`
	}
	return fmt.Sprintf(`{"name":"%s","kind":"industry","address":"Jalan Contoh 1","contact":"Bagian SDM",%s,"archived":%t}`, name, agreement, archived)
}

func (w *familyWorld) partner(name, until string) string {
	w.t.Helper()
	return w.office(vocationalPartners, partnerBody(name, until, false))
}

func (w *familyWorld) placementBody(partner, role, starts, ends, more string, children ...string) string {
	ids := make([]string, len(children))
	for i, c := range children {
		ids[i] = `"` + w.students[c].String() + `"`
	}
	if more == "" {
		more = `"mode":"onsite","consent":false`
	}
	return fmt.Sprintf(`{"partnerId":"%s","studentIds":[%s],"supervisorId":"%s","mentor":"Joko","starts":"%s","ends":"%s",%s}`, partner, strings.Join(ids, ","), w.staff[role], starts, ends, more)
}

func (w *familyWorld) place(partner, role, starts, ends string, children ...string) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.teacher("operator", "POST", internships, w.placementBody(partner, role, starts, ends, "", children...))
}

// placedAt is the newest placement of a child that still stands.
func (w *familyWorld) placedAt(child string) map[string]any {
	w.t.Helper()
	for _, p := range rows(w.must(w.teacher("operator", "GET", internships, ""), 200), "items") {
		if p["studentId"] == w.students[child].String() && p["cancelReason"] == nil {
			return p
		}
	}
	w.t.Fatalf("%s has no placement", child)
	return nil
}

func (w *familyWorld) versioned(role, method, path string, version any, body string) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.as(w.subjects[role], method, path, body, tenancy.Header, w.unit.String(), "If-Match", fmt.Sprintf(`"%v"`, version))
}

func (w *familyWorld) writes(user, child, day string, version int, text string) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.as(user, "PUT", childJournal+day, fmt.Sprintf(`{"status":"present","text":"%s"}`, text), tenancy.ChildHeader, w.students[child].String(), "If-Match", fmt.Sprintf(`"%d"`, version))
}

const assessed = `{"goals":[{"text":"Merawat rem","score":90,"description":"Baik, perlu lebih teliti"},{"text":"Tertib K3","score":80,"description":""}],"absent":2,"mentor":"Joko","on":"2027-02-11","note":"Rajin","certificate":"S-9"}`

func TestVocationalIsOffByDefault(t *testing.T) {
	t.Parallel()
	w := vocationalWorld(t)
	w.exec(`UPDATE flag.feature_flags SET enabled=false WHERE key='vocational.internships' AND unit_id=$1`, w.unit)
	w.openDoor()
	wantProblem(t, w.teacher("operator", "GET", vocationalPartners, ""), 403, "vocational-off")
	wantProblem(t, w.teacher("homeroom_a", "GET", internships, ""), 403, "vocational-off")
	wantProblem(t, w.about("ibu", "a1", childVocational), 403, "vocational-off")
}

// AC-001: what stops a placement, for the whole list.
func TestPupilsArePlacedTogetherOrNotAtAll(t *testing.T) {
	t.Parallel()
	w := vocationalWorld(t)
	good, ended, none := w.partner("Bengkel Contoh", "2027-12-31"), w.partner("Toko Contoh", "2027-01-31"), w.partner("Kantor Contoh", "")
	wantProblem(t, w.teacher("operator", "POST", vocationalPartners, partnerBody("bengkel contoh", "", false)), 409, "vocational-name-taken")
	wantProblem(t, w.place(ended, "homeroom_a", "2027-02-01", "2027-03-01", "a1"), 409, "agreement-missing")
	wantProblem(t, w.place(none, "homeroom_a", "2027-02-01", "2027-03-01", "a1"), 409, "agreement-missing")
	wantProblem(t, w.teacher("operator", "POST", internships, w.placementBody(good, "homeroom_a", "2027-02-01", "2027-03-01", `"mode":"online","consent":false`, "a1")), 422, "validation-failed")
	w.students["nobody"] = value.NewID()
	unknown := w.place(good, "homeroom_a", "2027-02-01", "2027-03-01", "a1", "nobody")
	wantProblem(t, unknown, 422, "validation-failed")
	if !strings.Contains(unknown.Body.String(), "studentIds[1]") {
		t.Errorf("the refusal does not name the pupil: %s", unknown.Body)
	}
	wantProblem(t, w.place(good, "homeroom_a", "2027-02-01", "2027-03-01", "a1", "a1"), 422, "validation-failed")
	w.must(w.versioned("operator", "PUT", vocationalPartners+"/"+good, 1, partnerBody("Bengkel Contoh", "2027-12-31", true)), 200)
	wantProblem(t, w.place(good, "homeroom_a", "2027-02-01", "2027-03-01", "a1"), 422, "validation-failed")
	if n := w.count(`SELECT count(*) FROM vocational.placement`); n != 0 {
		t.Fatalf("%d refused placements were stored", n)
	}
	w.must(w.versioned("operator", "PUT", vocationalPartners+"/"+good, 2, partnerBody("Bengkel Contoh", "2027-12-31", false)), 200)
	w.must(w.place(good, "homeroom_a", "2027-02-01", "2027-03-01", "a1", "b1"), 204)
	if n := len(rows(w.must(w.teacher("operator", "GET", internships, ""), 200), "items")); n != 2 {
		t.Errorf("%d placements", n)
	}
}

// AC-002: one partner at a time, also for two requests at once and a later last day.
func TestAPupilIsAtOnePartnerAtATime(t *testing.T) {
	t.Parallel()
	w := vocationalWorld(t)
	one, two := w.partner("Bengkel Contoh", "2027-12-31"), w.partner("Toko Contoh", "2027-12-31")
	codes := make([]int, 2)
	var wait sync.WaitGroup
	for i, partner := range []string{one, two} {
		wait.Go(func() { codes[i] = w.place(partner, "homeroom_a", "2027-02-01", "2027-02-28", "a1").Code })
	}
	wait.Wait()
	if codes[0]+codes[1] != 204+422 {
		t.Fatalf("two placements at once gave %v", codes)
	}
	wantProblem(t, w.place(two, "homeroom_a", "2027-02-28", "2027-03-31", "a1"), 422, "validation-failed")
	early := w.placedAt("a1")
	w.must(w.place(two, "homeroom_a", "2027-03-01", "2027-03-31", "a1"), 204)
	path := fmt.Sprintf("%s/%v", internships, early["id"])
	change := func(version int, ends string) *httptest.ResponseRecorder {
		return w.versioned("operator", "PUT", path, version, fmt.Sprintf(`{"supervisorId":"%s","mentor":"Joko","ends":"%s","mode":"onsite","consent":false}`, w.staff["homeroom_b"], ends))
	}
	wantProblem(t, change(1, "2027-03-01"), 422, "validation-failed")
	w.must(change(1, "2027-02-20"), 204)
	wantProblem(t, change(1, "2027-02-21"), 412, "version-conflict")
	w.must(w.teacher("operator", "POST", path+"/cancel", `{"reason":"Mitra tutup"}`), 204)
	wantProblem(t, change(3, "2027-02-21"), 409, "placement-closed")
	w.must(w.place(two, "homeroom_a", "2027-02-01", "2027-02-20", "a1"), 204)
}

// AC-003 and AC-004: only the pupil writes, for a week, until the supervisor read it.
func TestOnlyThePupilWritesTheJournal(t *testing.T) {
	t.Parallel()
	w := vocationalWorld(t)
	partner := w.partner("Bengkel Contoh", "2027-12-31")
	w.must(w.place(partner, "homeroom_a", "2027-02-08", "2027-02-28", "a1"), 204)
	w.must(w.place(partner, "homeroom_a", "2027-01-04", "2027-02-28", "b1"), 204)
	w.enrol("murid", "a1")
	w.enrol("teman", "b1")

	w.must(w.writes("murid", "a1", "2027-02-12", 0, "Merakit rem"), 204)
	wantProblem(t, w.writes("murid", "a1", "2027-02-12", 0, "Lagi"), 412, "version-conflict")
	w.must(w.writes("murid", "a1", "2027-02-12", 1, "Merakit rem depan"), 204)
	wantProblem(t, w.writes("murid", "a1", "2027-02-13", 0, "Besok"), 409, "journal-closed")
	wantProblem(t, w.writes("murid", "a1", "2027-02-07", 0, "Sebelum mulai"), 409, "journal-closed")
	w.must(w.writes("teman", "b1", "2027-02-05", 0, "Tujuh hari lalu"), 204)
	wantProblem(t, w.writes("teman", "b1", "2027-02-04", 0, "Delapan hari lalu"), 409, "journal-closed")
	wantProblem(t, w.writes("murid", "b1", "2027-02-12", 0, "Punya teman"), 404, "child-not-found")
	if rec := w.writes("ibu", "a1", "2027-02-11", 0, "Ibu menulis"); rec.Code != 403 {
		t.Errorf("a guardian writes the journal: %d %s", rec.Code, rec.Body)
	}
	write := func(child string, day string) string {
		return fmt.Sprintf(`SELECT vocational.family_write('%v','%s','present','x',1,'2027-02-12T03:00:00Z')::int`, w.placedAt(child)["id"], day)
	}
	pupil := tenancy.Scope{Subject: "x", Unit: w.unit, Foundation: w.foundation, Child: w.students["a1"], ChildClass: w.classes["homeroom_a"], Self: true, Write: true}
	for name, c := range map[string]struct {
		scope tenancy.Scope
		sql   string
		want  int
	}{
		"the pupil":        {pupil, write("a1", "2027-02-10"), 1},
		"another pupil":    {pupil, write("b1", "2027-02-10"), 0},
		"tomorrow":         {pupil, write("a1", "2027-02-13"), 0},
		"before the start": {pupil, write("a1", "2027-02-07"), 0},
	} {
		if n, err := w.scopedCount(c.scope, c.sql); err != nil || n != c.want {
			t.Errorf("%s in the database: %d %v", name, n, err)
		}
	}
	if n, err := w.familyCount("a1", w.guardians["a1"], write("a1", "2027-02-11")); err != nil || n != 0 {
		t.Errorf("a guardian writes in the database: %d %v", n, err)
	}

	path := fmt.Sprintf("%s/%v/readings", internships, w.placedAt("a1")["id"])
	read := func(role string, version int) *httptest.ResponseRecorder {
		return w.teacher(role, "POST", path, fmt.Sprintf(`{"items":[{"day":"2027-02-12","version":%d}]}`, version))
	}
	wantProblem(t, read("homeroom_b", 2), 404, "not-found")
	wantProblem(t, read("homeroom_a", 1), 409, "journal-changed")
	codes := make([]int, 2)
	var wait sync.WaitGroup
	wait.Go(func() { codes[0] = read("homeroom_a", 2).Code })
	wait.Go(func() { codes[1] = w.writes("murid", "a1", "2027-02-12", 2, "Diubah").Code })
	wait.Wait()
	if codes[0]+codes[1] != 204+409 {
		t.Errorf("reading and changing at once gave %v", codes)
	}
	if codes[0] != 204 {
		w.must(read("homeroom_a", 3), 204)
	}
	wantProblem(t, w.writes("murid", "a1", "2027-02-12", 3, "Terlambat"), 409, "journal-closed")
	if n := w.count(`SELECT count(*) FROM audit.entry e WHERE action='vocational.journal.update' AND (actor_kind<>'student' OR e::text ILIKE '%merakit%')`); n != 0 {
		t.Errorf("%d journal entries in the trail name the wrong actor or hold text", n)
	}
}

// AC-005: what a placement lacks, and what the assessment closes.
func TestAPlacementNamesWhatItLacks(t *testing.T) {
	t.Parallel()
	w := vocationalWorld(t)
	// The shared portal fixture gives each pupil a local number only.
	identifier := strings.Repeat("1", 10)
	w.exec(`UPDATE people.student SET nisn=$1 WHERE id=$2`, identifier, w.students["a1"])
	partner := w.partner("Bengkel Contoh", "2027-12-31")
	w.must(w.place(partner, "homeroom_a", "2027-01-04", "2027-02-12", "a1"), 204)
	w.must(w.place(partner, "homeroom_a", "2027-01-04", "2027-02-13", "b1"), 204)
	w.enrol("murid", "a1")
	w.must(w.writes("murid", "a1", "2027-02-11", 0, "Merakit rem"), 204)
	needs := func(want string) {
		t.Helper()
		if got := fmt.Sprint(w.placedAt("a1")["needs"]); got != want {
			t.Errorf("needs %s, want %s", got, want)
		}
	}
	needs("map[assessment:true reading:true visit:true]")
	path := fmt.Sprintf("%s/%v", internships, w.placedAt("a1")["id"])
	visit := func(day, note string) *httptest.ResponseRecorder {
		return w.teacher("homeroom_a", "PUT", path+"/visits/"+day, `{"way":"visit","note":"`+note+`"}`)
	}
	wantProblem(t, visit("2027-02-13", "Besok"), 422, "validation-failed")
	w.must(visit("2027-02-01", "Baik"), 204)
	w.must(visit("2027-02-01", "Baik sekali"), 204)
	w.must(w.teacher("homeroom_a", "POST", path+"/readings", `{"items":[{"day":"2027-02-11","version":1}]}`), 204)
	needs("map[assessment:true reading:false visit:false]")

	other := fmt.Sprintf("%s/%v/assessment", internships, w.placedAt("b1")["id"])
	wantProblem(t, w.versioned("homeroom_a", "PUT", other, 0, assessed), 409, "placement-running")
	w.must(w.versioned("homeroom_a", "PUT", path+"/assessment", 0, assessed), 204)
	wantProblem(t, w.versioned("operator", "PUT", path+"/assessment", 0, assessed), 412, "version-conflict")
	w.must(w.versioned("operator", "PUT", path+"/assessment", 1, assessed), 204)
	needs("map[assessment:false reading:false visit:false]")
	wantProblem(t, w.writes("murid", "a1", "2027-02-12", 0, "Setelah dinilai"), 409, "journal-closed")
	wantProblem(t, w.teacher("operator", "POST", path+"/cancel", `{"reason":"Salah"}`), 409, "placement-closed")
	wantProblem(t, w.versioned("operator", "PUT", path+"/assessment", 2, strings.Replace(assessed, `"absent":2`, `"absent":41`, 1)), 422, "validation-failed")
	page := w.must(w.teacher("homeroom_a", "GET", path, ""), 200)
	if mark := page["assessment"].(map[string]any); mark["absent"] != 2.0 || len(rows(mark, "goals")) != 2 || rows(mark, "goals")[0]["score"] != 90.0 {
		t.Error("the mark sheet lost the days absent or the assessed goals")
	}
	if page["class"] != "7A" || page["nisn"] != identifier {
		t.Error("the mark sheet does not match the pupil's class and national number")
	}
	// The next pupil at this partner is assessed on the same goals, and elsewhere on those of the ministry.
	if goals := fmt.Sprint(w.must(w.teacher("homeroom_a", "GET", strings.TrimSuffix(other, "/assessment"), ""), 200)["goals"]); goals != "[Merawat rem Tertib K3]" {
		t.Errorf("the next pupil is assessed on %s", goals)
	}
	factory := w.office(vocationalPartners, strings.Replace(partnerBody("Teaching Factory", "", false), "industry", "school", 1))
	w.must(w.place(factory, "homeroom_a", "2027-02-15", "2027-02-20", "a1"), 204)
	if goals := w.must(w.teacher("homeroom_a", "GET", fmt.Sprintf("%s/%v", internships, w.placedAt("a1")["id"]), ""), 200)["goals"].([]any); len(goals) != 4 {
		t.Errorf("a first assessment starts from %v", goals)
	}
	if own := rows(w.must(w.about("ibu", "a1", childVocational), 200), "internships"); len(own) != 2 || fmt.Sprint(own[1]["assessment"].(map[string]any)["goals"]) != fmt.Sprint(page["assessment"].(map[string]any)["goals"]) {
		t.Errorf("the family reads %v", own)
	}
	if followed := rows(page, "followed"); len(followed) != 1 || followed[0]["note"] != "Baik sekali" {
		t.Errorf("followed %v", followed)
	}
	if n := w.count(`SELECT count(*) FROM audit.entry e WHERE action LIKE 'vocational.%' AND (e::text ILIKE '%baik%' OR e::text ILIKE '%joko%' OR e::text ILIKE '%rajin%')`); n != 0 {
		t.Errorf("%d audit entries hold text", n)
	}
}

// AC-006: results agree with the scores, and a retest keeps the first one.
func TestCompetencyTestsKeepEveryResult(t *testing.T) {
	t.Parallel()
	w := vocationalWorld(t)
	body := func(day string, children ...string) string {
		ids := make([]string, len(children))
		for i, c := range children {
			ids[i] = `"` + w.students[c].String() + `"`
		}
		return fmt.Sprintf(`{"scheme":"Servis ringan","pattern":"lsp","body":"LSP Contoh","examiner":"Rina","place":"Bengkel","on":"%s","studentIds":[%s]}`, day, strings.Join(ids, ","))
	}
	first := w.office(competencyTests, body("2027-02-10", "a1", "b1"))
	wantProblem(t, w.teacher("operator", "POST", competencyTests, body("2027-02-10", "a1")), 409, "test-exists")
	results := func(test string, version int, items ...string) *httptest.ResponseRecorder {
		return w.versioned("operator", "PUT", competencyTests+"/"+test+"/results", version, `{"items":[`+strings.Join(items, ",")+`]}`)
	}
	mark := func(child, outcome string, score int) string {
		return fmt.Sprintf(`{"studentId":"%s","outcome":"%s","score":%d,"certificate":""}`, w.students[child], outcome, score)
	}
	wantProblem(t, results(first, 1, mark("a1", "competent", 79), mark("b1", "not_yet", 60)), 422, "validation-failed")
	wantProblem(t, results(first, 1, mark("a1", "not_yet", 80), mark("b1", "not_yet", 60)), 422, "validation-failed")
	wantProblem(t, results(first, 1, mark("a1", "competent", 80)), 422, "validation-failed")
	w.must(results(first, 1, mark("a1", "competent", 80), mark("b1", "not_yet", 79)), 204)
	wantProblem(t, results(first, 1, mark("a1", "competent", 90), mark("b1", "not_yet", 79)), 412, "version-conflict")
	wantProblem(t, w.versioned("operator", "PUT", competencyTests+"/"+first, 2, body("2027-02-11", "a1")), 409, "test-closed")
	wantProblem(t, w.teacher("operator", "POST", competencyTests+"/"+first+"/cancel", `{"reason":"Salah"}`), 409, "test-closed")

	again := w.office(competencyTests, body("2027-02-13", "a1", "b1"))
	w.must(w.versioned("operator", "PUT", competencyTests+"/"+again, 1, body("2027-02-13", "b1")), 204)
	wantProblem(t, results(again, 2, mark("b1", "competent", 88)), 409, "test-not-begun")
	w.must(w.versioned("operator", "PUT", competencyTests+"/"+again, 2, body("2027-02-12", "b1")), 204)
	w.must(results(again, 3, mark("b1", "competent", 88)), 204)
	outcomes := make([]any, 0, 2)
	for _, test := range rows(w.must(w.about("lain", "b1", childVocational), 200), "tests") {
		outcomes = append(outcomes, test["result"].(map[string]any)["outcome"])
	}
	if fmt.Sprint(outcomes) != "[competent not_yet]" {
		t.Errorf("the pupil has %v", outcomes)
	}
	unused := w.office(competencyTests, body("2027-02-20", "a1"))
	w.must(w.teacher("operator", "POST", competencyTests+"/"+unused+"/cancel", `{"reason":"Penguji sakit"}`), 204)
	if n := len(rows(w.must(w.about("ibu", "a1", childVocational), 200), "tests")); n != 1 {
		t.Errorf("a family reads %d tests, the cancelled one included", n)
	}
}

// AC-007: who reaches which pupil.
func TestSupervisorsReachTheirOwnPupils(t *testing.T) {
	t.Parallel()
	w := vocationalWorld(t)
	partner := w.partner("Bengkel Contoh", "2027-12-31")
	w.must(w.place(partner, "homeroom_a", "2027-01-04", "2027-02-10", "a1"), 204)
	path := fmt.Sprintf("%s/%v", internships, w.placedAt("a1")["id"])
	for _, role := range []string{"operator", "principal", "homeroom_a"} {
		w.must(w.teacher(role, "GET", path, ""), 200)
	}
	wantProblem(t, w.teacher("homeroom_b", "GET", path, ""), 404, "not-found")
	wantProblem(t, w.teacher("homeroom_b", "PUT", path+"/visits/2027-02-01", `{"way":"call","note":"x"}`), 404, "not-found")
	wantProblem(t, w.versioned("homeroom_b", "PUT", path+"/assessment", 0, assessed), 404, "not-found")
	if n := len(rows(w.must(w.teacher("homeroom_b", "GET", internships, ""), 200), "items")); n != 0 {
		t.Errorf("another teacher lists %d pupils", n)
	}
	for name, rec := range map[string]*httptest.ResponseRecorder{
		"the principal assesses":       w.versioned("principal", "PUT", path+"/assessment", 0, assessed),
		"the principal adds a partner": w.teacher("principal", "POST", vocationalPartners, partnerBody("X", "", false)),
		"a supervisor places":          w.teacher("homeroom_a", "POST", internships, w.placementBody(partner, "homeroom_a", "2027-04-01", "2027-04-02", "", "a1")),
		"a supervisor reads tests":     w.teacher("homeroom_a", "GET", competencyTests, ""),
		"a supervisor reads partners":  w.teacher("homeroom_a", "GET", vocationalPartners, ""),
		"the treasurer reads":          w.teacher("treasurer", "GET", internships, ""),
		"the teller reads":             w.teacher("teller", "GET", path, ""),
	} {
		if rec.Code != 403 {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body)
		}
	}
	other := tenancy.Scope{Subject: "x", Unit: value.NewID(), Foundation: w.foundation, Write: true}
	for _, table := range []string{"partner", "vacancy", "placement", "journal", "visit", "assessment", "test", "participant"} {
		if n, err := w.scopedCount(other, `SELECT count(*) FROM vocational.`+table); err != nil || n != 0 {
			t.Errorf("another unit reads %d of %s: %v", n, table, err)
		}
	}
}

// AC-008: a family reads its own record and the vacancies that are open today.
func TestFamilyReadsItsOwnInternship(t *testing.T) {
	t.Parallel()
	w := vocationalWorld(t)
	partner := w.partner("Bengkel Contoh", "2027-12-31")
	w.must(w.place(partner, "homeroom_a", "2027-02-08", "2027-02-28", "a1", "b1"), 204)
	w.enrol("murid", "a1")
	w.must(w.writes("murid", "a1", "2027-02-12", 0, "Merakit rem"), 204)
	vacancy := func(title, until string) string {
		return fmt.Sprintf(`{"partnerId":"%s","title":"%s","description":"Servis motor","how":"Kirim surat lamaran","until":"%s"}`, partner, title, until)
	}
	wantProblem(t, w.teacher("operator", "POST", "/vocational/vacancies", vacancy("Kemarin", "2027-02-11")), 422, "validation-failed")
	open := w.office("/vocational/vacancies", vacancy("Mekanik", "2027-02-12"))
	wantProblem(t, w.teacher("operator", "POST", "/vocational/vacancies", vacancy("mekanik", "2027-02-12")), 409, "vocational-name-taken")
	for who, writable := range map[string]int{"ibu": 0, "murid": 5} {
		out := w.must(w.about(who, "a1", childVocational), 200)
		found := rows(out, "internships")
		if len(found) != 1 || len(rows(found[0], "journal")) != 1 || found[0]["supervisor"] == "" {
			t.Fatalf("%s reads %v", who, found)
		}
		if days := found[0]["writable"].([]any); len(days) != writable {
			t.Errorf("%s may write on %v", who, days)
		}
		if len(rows(out, "vacancies")) != 1 {
			t.Errorf("%s reads vacancies %v", who, out["vacancies"])
		}
	}
	if j := rows(rows(w.must(w.about("lain", "b1", childVocational), 200), "internships")[0], "journal"); len(j) != 0 {
		t.Errorf("another family reads the journal: %v", j)
	}
	wantProblem(t, w.about("ibu", "b1", childVocational), 404, "child-not-found")
	if n, err := w.familyCount("a1", w.guardians["a1"], `SELECT count(*) FROM vocational.family_vacancies('2027-02-13')`); err != nil || n != 0 {
		t.Errorf("%d vacancies after the last day: %v", n, err)
	}
	for _, table := range []string{"partner", "vacancy", "placement", "journal", "visit", "assessment", "test", "participant"} {
		if _, err := w.familyCount("a1", w.guardians["a1"], `SELECT count(*) FROM vocational.`+table); err == nil {
			t.Errorf("a family reads the table %s", table)
		}
	}
	w.must(w.versioned("operator", "PUT", "/vocational/vacancies/"+open, 1, `{"title":"Mekanik","description":"Servis motor","how":"Surat","until":"2027-02-12","closed":true}`), 200)
	w.must(w.teacher("operator", "POST", fmt.Sprintf("%s/%v/cancel", internships, w.placedAt("a1")["id"]), `{"reason":"Mitra tutup"}`), 204)
	out := w.must(w.about("ibu", "a1", childVocational), 200)
	if len(rows(out, "vacancies"))+len(rows(out, "internships")) != 0 {
		t.Errorf("closed and cancelled things reach the family: %v", out)
	}
}
