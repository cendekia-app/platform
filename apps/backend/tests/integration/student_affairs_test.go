//go:build integration

package integration

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func newAffairsWorld(t *testing.T) reportWorld {
	t.Helper()
	w := newReportWorld(t, "affairs")
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('affairs.student_life',$1,true),('affairs.counselling',$1,true)`, w.unit)
	return w
}

// post sends a creation with its key.
func (w reportWorld) post(who, path, key, body string) (string, string, string, string, string, string) {
	return who, "POST", path, body, "Idempotency-Key", key
}

// put sends a change of the version the caller read.
func (w reportWorld) put(who, path string, version int, body string) (string, string, string, string, string, string) {
	return who, "PUT", path, body, "If-Match", fmt.Sprintf(`"%d"`, version)
}

func (w reportWorld) breach(pupil, rule, day string) string {
	return fmt.Sprintf(`{"studentId":"%s","ruleId":"%s","happenedOn":"%s","note":"Rahasia kejadian"}`, w.students[pupil], rule, day)
}

func (w reportWorld) conclude(who, id string, version int, outcome, guidance string) (string, string, string, string, string, string) {
	return who, "POST", "/affairs/conduct/incidents/" + id + "/conclusion", fmt.Sprintf(`{"outcome":"%s","guidance":"%s"}`, outcome, guidance), "If-Match", fmt.Sprintf(`"%d"`, version)
}

// From a report to a pupil's record: AC-001 to AC-003.
func TestConduct(t *testing.T) {
	t.Parallel()
	w := newAffairsWorld(t)
	policy := `{"rules":[{"title":"Terlambat","points":5},{"title":"Merokok","points":30}],"steps":[{"points":25,"action":"Panggil wali"},{"points":10,"action":"Teguran"}]}`
	w.refused(w.call(w.put(w.maths, "/affairs/conduct/policy", 1, policy)), 403, "forbidden")
	saved := w.must(w.call(w.put(w.operator, "/affairs/conduct/policy", 1, policy)), 200)
	w.refused(w.call(w.put(w.operator, "/affairs/conduct/policy", 1, policy)), 412, "version-conflict")
	late, smoke := rows(saved, "rules")[0]["id"].(string), rows(saved, "rules")[1]["id"].(string)

	const list = "/affairs/conduct/incidents"
	w.refused(w.call(w.post(w.maths, list, "x", w.breach("a1", value.NewID().String(), "2027-02-10"))), 422, "affairs-rule-invalid")
	w.refused(w.call(w.post(w.maths, list, "x", w.breach("a1", late, "2027-02-13"))), 422, "validation-failed")
	w.refused(w.call(w.post(w.maths, list, "x", w.breach("a1", late, "2026-12-25"))), 422, "validation-failed")
	w.refused(w.call(w.post(w.operator, list, "x", w.breach("a1", late, "2027-02-10"))), 403, "forbidden")
	first := w.must(w.call(w.post(w.maths, list, "one", w.breach("a1", late, "2027-02-10"))), 201)
	again := w.must(w.call(w.post(w.maths, list, "one", w.breach("a1", late, "2027-02-10"))), 201)
	w.refused(w.call(w.post(w.maths, list, "one", w.breach("a2", late, "2027-02-10"))), 422, "idempotency-key-reused")
	id := first["id"].(string)
	if again["id"] != id || first["canEdit"] != true || first["canConclude"] != false || first["className"] != "7A" {
		t.Errorf("report = %v, retry = %v", first, again["id"])
	}

	// Only the author corrects it, only the class's homeroom teacher or a principal concludes it.
	w.refused(w.call(w.put(w.home, list+"/"+id, 1, w.breach("a1", smoke, "2027-02-10"))), 404, "not-found")
	w.must(w.call(w.put(w.maths, list+"/"+id, 1, w.breach("a1", smoke, "2027-02-10"))), 200)
	homeB := w.subjects["homeroom_b"]
	w.refused(w.call(w.conclude(homeB, id, 2, "confirmed", "Janji")), 404, "not-found")
	w.refused(w.call(w.conclude(w.maths, id, 2, "confirmed", "Janji")), 403, "forbidden")
	w.refused(w.call(w.conclude(w.home, id, 2, "confirmed", "")), 422, "validation-failed")
	w.refused(w.call(w.conclude(w.home, id, 2, "referred", "")), 422, "validation-failed")
	record := func(who string) map[string]any {
		return w.must(w.call(who, "GET", "/affairs/pupils/"+w.students["a1"].String()+"/record", ""), 200)
	}
	if r := record(w.home); r["points"] != float64(0) || len(rows(r, "reports")) != 1 {
		t.Errorf("an open report counts: %v", r["points"])
	}
	w.must(w.call(w.conclude(w.home, id, 2, "confirmed", "Janji tidak mengulang")), 200)
	w.refused(w.call(w.put(w.maths, list+"/"+id, 3, w.breach("a1", late, "2027-02-10"))), 409, "affairs-concluded")
	w.refused(w.call(w.conclude(w.home, id, 3, "unfounded", "")), 409, "affairs-concluded")

	// A new number of points leaves the earlier report alone.
	w.must(w.call(w.put(w.head, "/affairs/conduct/policy", 2, fmt.Sprintf(`{"rules":[{"id":"%s","title":"Terlambat","points":5}],"steps":[{"points":25,"action":"Panggil wali"},{"points":10,"action":"Teguran"}]}`, late))), 200)
	second := w.must(w.call(w.post(w.home, list, "two", w.breach("a1", late, "2027-02-11"))), 201)["id"].(string)
	w.must(w.call(w.conclude(w.home, second, 1, "unfounded", "")), 200)
	r := record(w.head)
	if step, _ := r["step"].(map[string]any); r["points"] != float64(30) || step["action"] != "Panggil wali" || len(rows(r, "reports")) != 1 {
		t.Errorf("record = %v points, step %v, %d reports", r["points"], r["step"], len(rows(r, "reports")))
	}
	w.refused(w.call(homeB, "GET", "/affairs/pupils/"+w.students["a1"].String()+"/record", ""), 404, "not-found")
	w.refused(w.call(w.maths, "GET", "/affairs/pupils/"+w.students["a1"].String()+"/record", ""), 404, "not-found")

	seen := func(who, query string) int {
		return len(rows(w.must(w.call(who, "GET", list+query, ""), 200), "items"))
	}
	if a, b, c, d := seen(w.maths, ""), seen(w.home, ""), seen(homeB, ""), seen(w.head, "?state=open"); a != 1 || b != 2 || c != 0 || d != 0 {
		t.Errorf("reports seen: author %d, homeroom %d, other class %d, open %d", a, b, c, d)
	}

	// A teacher on duty finds a pupil of any class.
	found := w.must(w.call(w.maths, "GET", "/affairs/pupils?classId="+w.classes["homeroom_b"].String(), ""), 200)
	if len(rows(found, "classes")) != 2 || len(rows(found, "pupils")) != 1 {
		t.Errorf("directory = %v", found)
	}
	opens := func(who string) (n int) {
		for _, c := range rows(w.must(w.call(who, "GET", "/affairs/pupils", ""), 200), "classes") {
			if c["open"] == true {
				n++
			}
		}
		return n
	}
	if a, b, c, d := opens(w.maths), opens(w.home), opens(w.head), opens(w.operator); a != 0 || b != 1 || c != 2 || d != 0 {
		t.Errorf("classes whose records open: teacher %d, homeroom %d, principal %d, office %d", a, b, c, d)
	}
	w.tellsNothing("Rahasia kejadian|Janji|Merokok")
}

// tellsNothing proves that no text reached the audit trail or the log (AC-007).
func (w reportWorld) tellsNothing(texts string) {
	w.t.Helper()
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE changes::text ~ $1`, texts); n != 0 {
		w.t.Errorf("the audit trail keeps %d texts", n)
	}
	for _, text := range append(strings.Split(texts, "|"), "Siswa a1") {
		if strings.Contains(w.logs.String(), text) {
			w.t.Errorf("%q reached the log", text)
		}
	}
}

// A team's achievement is in the record of each pupil, and a colleague cannot change it: AC-004.
func TestAchievements(t *testing.T) {
	t.Parallel()
	w := newAffairsWorld(t)
	form := func(title string, pupils ...string) string {
		ids := make([]string, len(pupils))
		for i, p := range pupils {
			ids[i] = `"` + w.students[p].String() + `"`
		}
		return fmt.Sprintf(`{"title":"%s","organiser":"Dinas","level":"district","field":"sport","achievedOn":"2027-02-01","studentIds":[%s]}`, title, strings.Join(ids, ","))
	}
	const list = "/affairs/achievements"
	won := w.must(w.call(w.post(w.maths, list, "a", form("Juara voli", "a1", "b1"))), 201)
	one := list + "/" + won["id"].(string)
	if again := w.must(w.call(w.post(w.maths, list, "a", form("Juara voli", "a1", "b1"))), 201); again["id"] != won["id"] {
		t.Error("a retry recorded it twice")
	}
	w.refused(w.call(w.post(w.maths, list, "a", form("Juara catur", "a1"))), 422, "idempotency-key-reused")
	w.refused(w.call(w.put(w.home, one, 1, form("Diubah", "a1"))), 404, "not-found")
	for _, p := range []string{"a1", "b1"} {
		got := rows(w.must(w.call(w.head, "GET", "/affairs/pupils/"+w.students[p].String()+"/record", ""), 200), "achievements")
		if len(got) != 1 || len(rows(got[0], "pupils")) != 1 {
			t.Errorf("%s: %v", p, got)
		}
	}
	changed := w.must(w.call(w.put(w.operator, one, 1, form("Juara 2 voli", "a1", "a2"))), 200)
	if changed["title"] != "Juara 2 voli" || len(rows(changed, "pupils")) != 2 {
		t.Errorf("changed = %v", changed)
	}
	w.must(w.call(w.post(w.maths, list, "b", form("Juara catur", "a2"))), 201)
	first := w.must(w.call(w.home, "GET", list+"?limit=1", ""), 200)
	next, _ := first["nextCursor"].(string)
	rest := w.must(w.call(w.home, "GET", list+"?limit=1&cursor="+next, ""), 200)
	if a, b := rows(first, "items"), rows(rest, "items"); len(a) != 1 || len(b) != 1 || a[0]["title"] != "Juara catur" || b[0]["id"] != won["id"] || rest["nextCursor"] != nil {
		t.Errorf("pages = %v, %v", first, rest)
	}
	w.refused(w.call(w.maths, "POST", one+"/discard", "", "If-Match", `"1"`), 412, "version-conflict")
	w.must(w.call(w.maths, "POST", one+"/discard", "", "If-Match", `"2"`), 204)
	if n := len(rows(w.must(w.call(w.maths, "GET", list, ""), 200), "items")); n != 1 {
		t.Errorf("%d left, want 1", n)
	}
	w.tellsNothing("Juara")
}

// A coach keeps their own club: AC-005.
func TestClubs(t *testing.T) {
	t.Parallel()
	w := newAffairsWorld(t)
	form := func(name, coach, more string) string {
		return fmt.Sprintf(`{"name":"%s","coachId":"%s","weekday":5,"startsAt":"15:00","endsAt":"16:30","place":"Lapangan"%s}`, name, coach, more)
	}
	coach := w.staff["maths"].String()
	w.refused(w.call(w.post(w.maths, "/affairs/clubs", "c", form("Pramuka", coach, ""))), 403, "forbidden")
	w.refused(w.call(w.post(w.operator, "/affairs/clubs", "c", form("Pramuka", value.NewID().String(), ""))), 422, "validation-failed")
	made := w.must(w.call(w.post(w.operator, "/affairs/clubs", "c", form("Pramuka", coach, ""))), 201)
	one := "/affairs/clubs/" + made["id"].(string)
	members := func(names ...string) string {
		ids := make([]string, len(names))
		for i, n := range names {
			ids[i] = `"` + w.students[n].String() + `"`
		}
		return `{"studentIds":[` + strings.Join(ids, ",") + `]}`
	}
	w.refused(w.call(w.put(w.home, one+"/members", 1, members("a1"))), 404, "not-found")
	w.must(w.call(w.put(w.maths, one+"/members", 1, members("a1", "b1"))), 200)

	marks := func(items ...string) string {
		return `{"activity":"Tali-temali","marks":[` + strings.Join(items, ",") + `]}`
	}
	mark := func(pupil, state string) string {
		return fmt.Sprintf(`{"studentId":"%s","state":"%s"}`, w.students[pupil], state)
	}
	meet := func(who, day, body string) (string, string, string, string) {
		return who, "PUT", one + "/meetings/" + day, body
	}
	w.refused(w.call(meet(w.home, "2027-02-05", marks(mark("a1", "present")))), 404, "not-found")
	w.refused(w.call(meet(w.maths, "2027-02-19", marks(mark("a1", "present")))), 422, "validation-failed")
	w.refused(w.call(meet(w.maths, "2027-02-05", marks(mark("a2", "present")))), 404, "not-found")
	for range 2 {
		w.must(w.call(meet(w.maths, "2027-02-05", marks(mark("a1", "present"), mark("b1", "absent")))), 200)
	}
	w.must(w.call(meet(w.maths, "2027-02-12", marks(mark("a1", "present"), mark("b1", "excused")))), 200)

	// A new meeting never replaces the one of that day, whoever recorded it. The recorder's own retry changes nothing.
	taken := func(who, body string) *httptest.ResponseRecorder {
		who, method, path, body := meet(who, "2027-02-12", body)
		return w.call(who, method, path, body, "If-None-Match", "*")
	}
	w.must(taken(w.maths, marks(mark("a1", "present"), mark("b1", "excused"))), 200)
	w.refused(taken(w.operator, marks(mark("a1", "present"), mark("b1", "excused"))), 412, "affairs-meeting-taken")
	w.refused(taken(w.maths, marks(mark("a1", "present"), mark("b1", "present"))), 412, "affairs-meeting-taken")
	if got := rows(w.must(w.call(w.maths, "GET", one+"/meetings/2027-02-12", ""), 200), "marks"); len(got) != 2 || got[0]["state"] == got[1]["state"] {
		t.Errorf("a refused meeting changed the marks: %v", got)
	}

	// Somebody who left keeps their marks and can still be corrected on that day.
	w.must(w.call(w.put(w.maths, one+"/members", 2, members("a1"))), 200)
	w.must(w.call(meet(w.maths, "2027-02-12", marks(mark("a1", "excused"), mark("b1", "present")))), 200)
	club := w.must(w.call(w.maths, "GET", one, ""), 200)
	m := rows(club, "members")
	if len(m) != 1 || m[0]["present"] != float64(1) || m[0]["excused"] != float64(1) || m[0]["absent"] != float64(0) {
		t.Errorf("members = %v", m)
	}
	if met := rows(club, "meetings"); len(met) != 2 || met[0]["day"] != "2027-02-12" || met[0]["present"] != float64(1) || met[0]["total"] != float64(2) {
		t.Errorf("meetings = %v", met)
	}
	w.must(w.call(meet(w.maths, "2027-02-12", marks())), 200)
	w.refused(w.call(w.maths, "GET", one+"/meetings/2027-02-12", ""), 404, "not-found")
	w.refused(w.call(w.put(w.maths, one, 3, form("Pramuka", coach, `,"archived":true`))), 403, "forbidden")
	w.must(w.call(w.put(w.head, one, 3, form("Pramuka", w.staff["homeroom_a"].String(), `,"archived":false`))), 200)
	w.refused(w.call(w.maths, "GET", one, ""), 404, "not-found")
	w.tellsNothing("Tali-temali|Pramuka")
}

// Counselling notes stay among counsellors, in the API and in the database: AC-006.
func TestCounselling(t *testing.T) {
	t.Parallel()
	w := newAffairsWorld(t)
	form := func(note, day string) string {
		return fmt.Sprintf(`{"studentId":"%s","heldOn":"%s","field":"personal","note":"%s","followUp":""}`, w.students["a1"], day, note)
	}
	const list, notes = "/affairs/counselling", "/affairs/counselling/notes"
	w.refused(w.call(w.maths, "GET", list, ""), 403, "affairs-counsellors-only")
	for _, who := range []string{w.operator, w.head, w.subjects["treasurer"]} {
		w.refused(w.call(who, "GET", list, ""), 403, "forbidden")
	}
	counsellor := w.member("bk", "teacher")
	w.exec(`UPDATE people.staff_assignment SET position='counselor' WHERE staff_id=$1`, w.staff["bk"])
	file := w.must(w.call(w.post(counsellor, notes, "n", form("Cerita pribadi", "2027-02-09"))), 201)
	note := rows(file, "notes")[0]["id"].(string)
	w.must(w.call(w.post(counsellor, notes, "n", form("Cerita pribadi", "2027-02-09"))), 201)
	w.refused(w.call(w.post(counsellor, notes, "n", form("Cerita lain", "2027-02-09"))), 422, "idempotency-key-reused")
	w.must(w.call(w.post(counsellor, notes, "m", form("Cerita lanjutan", "2027-02-11"))), 201)
	if all := rows(w.must(w.call(counsellor, "GET", list, ""), 200), "items"); len(all) != 1 || all[0]["notes"] != float64(2) || all[0]["heldOn"] != "2027-02-11" {
		t.Errorf("counselled = %v", all)
	}
	for _, who := range []string{w.maths, w.home, w.operator, w.head} {
		if rec := w.call(who, "GET", notes+"/"+note, ""); rec.Code != 403 {
			t.Errorf("%s opens a note: %d", who, rec.Code)
		}
	}
	text := `{"heldOn":"2027-02-09","field":"learning","note":"Diperbaiki","followUp":"Bertemu lagi","followUpOn":"2027-02-16"}`
	w.must(w.call(w.put(counsellor, notes+"/"+note, 1, text)), 200)
	w.refused(w.call(w.put(counsellor, notes+"/"+note, 1, text)), 412, "version-conflict")
	w.must(w.call(w.post(counsellor, notes, "n", form("Cerita pribadi", "2027-02-09"))), 201)
	w.refused(w.call(w.post(counsellor, notes, "n", form("Diperbaiki", "2027-02-09"))), 422, "idempotency-key-reused")

	// Another counsellor reads it and changes nothing.
	second := w.member("bk2", "teacher")
	w.exec(`UPDATE people.staff_assignment SET position='counselor' WHERE staff_id=$1`, w.staff["bk2"])
	if got := rows(w.must(w.call(second, "GET", notes+"/"+note, ""), 200), "notes"); len(got) != 2 || got[0]["mine"] != false {
		t.Errorf("a colleague reads %v", got)
	}
	w.refused(w.call(w.put(second, notes+"/"+note, 2, text)), 404, "not-found")

	// The read log names notes and never the pupil.
	if n := w.count(`SELECT count(*) FROM audit.read_entry WHERE operation IN ('listCounselled','getCounselling') AND target_type='affairs.counselling_note'`); n == 0 {
		t.Error("reads left no trace")
	}
	if n := w.count(`SELECT count(*) FROM audit.read_entry WHERE operation IN ('listCounselled','getCounselling') AND $1=ANY(target_ids)`, w.students["a1"]); n != 0 {
		t.Errorf("%d reads name the pupil", n)
	}
	if strings.Contains(w.logs.String(), w.students["a1"].String()) {
		t.Error("the pupil reached the request log")
	}
	w.tellsNothing("Cerita|Diperbaiki|Bertemu")

	// The table is closed to a transaction that did not pass the check, also in the same unit.
	visible := func(settings map[string]string) int {
		tx, err := w.app().Begin(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback(t.Context()) }()
		return countAs(t, tx, settings, `SELECT count(*) FROM affairs.counselling_note`)
	}
	ours, theirs := w.unit.String(), value.NewID().String()
	if n := visible(map[string]string{"app.unit_id": ours}); n != 0 {
		t.Errorf("%d notes without the counsellor's setting", n)
	}
	if n := visible(map[string]string{"app.unit_id": ours, "affairs.counsellor": "on"}); n != 2 {
		t.Errorf("%d notes for a counsellor, want 2", n)
	}
	if n := visible(map[string]string{"app.unit_id": theirs, "app.readable_units": "{" + ours + "}", "affairs.counsellor": "on"}); n != 0 {
		t.Errorf("%d notes from another unit", n)
	}
}

func countAs(t *testing.T, tx pgx.Tx, settings map[string]string, query string) int {
	t.Helper()
	for key, v := range settings {
		if _, err := tx.Exec(t.Context(), `SELECT set_config($1,$2,true)`, key, v); err != nil {
			t.Fatal(err)
		}
	}
	var n int
	if err := tx.QueryRow(t.Context(), query).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// Each flag opens its own part, and another unit's rows stay out of reach: AC-007.
func TestAffairsStayOffAndApart(t *testing.T) {
	t.Parallel()
	w := newReportWorld(t, "affairs")
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('affairs.counselling',$1,true)`, w.unit)
	w.must(w.call(w.maths, "GET", "/affairs/pupils", ""), 200)
	w.refused(w.call(w.maths, "GET", "/affairs/clubs", ""), 403, "affairs-off")

	other := value.NewID()
	add := `INSERT INTO affairs.achievement(id,unit_id,title,level,field,achieved_on,recorded_by,submission_key,request_hash,created_at) VALUES ($1,$2,'x','school','art','2027-02-01',$1,'k',sha256('test'),now())`
	w.exec(add, value.NewID(), other)
	tx, err := w.app().Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(t.Context()) }()
	if n := countAs(t, tx, map[string]string{"app.unit_id": w.unit.String()}, `SELECT count(*) FROM affairs.achievement`); n != 0 {
		t.Errorf("%d achievements of another unit", n)
	}
	if _, err := tx.Exec(t.Context(), add, value.NewID(), other); err == nil {
		t.Error("an achievement was written into another unit")
	}
}
