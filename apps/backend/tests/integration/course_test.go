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
	courseProgrammes = "/course/programmes"
	courseCohorts    = "/course/cohorts"
	courseSessions   = "/course/sessions"
	childCourses     = "/course/family/courses"
)

// courseWorld is a school with a portal and courses. homeroom_a and homeroom_b are tutors. It is Friday 12 February 2027, 10:00.
func courseWorld(t *testing.T) *studentWorld {
	t.Helper()
	w := newStudentWorld(t)
	w.exec(`INSERT INTO entitlement.activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by)
 SELECT $1,agreement_id,unit_id,'course',starts_on,ends_on,created_by FROM entitlement.activation WHERE unit_id=$2 AND module='finance'`, value.NewID(), w.unit)
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('course.programmes',$1,true)`, w.unit)
	w.openDoor()
	w.subjects["principal"] = w.principal("kepala")
	return w
}

// office sends a write of the office and returns the ID it made.
func (w *familyWorld) office(path, body string) string {
	w.t.Helper()
	return fmt.Sprint(w.must(w.teacher("operator", "POST", path, body), 201)["id"])
}

func (w *familyWorld) programme(name, kind string) string {
	w.t.Helper()
	credits := ""
	if strings.HasPrefix(kind, "paket_") {
		credits = `"credits":115,`
	}
	return w.office(courseProgrammes, fmt.Sprintf(`{"name":"%s","kind":"%s",%s"pass":70,"share":50,"archived":false,"materials":[{"name":"Pola"},{"name":"Jahit"}]}`, name, kind, credits))
}

func (w *familyWorld) cohort(programme, name, more string) string {
	w.t.Helper()
	return w.office(courseCohorts, fmt.Sprintf(`{"programmeId":"%s","name":"%s","starts":"2027-02-01"%s}`, programme, name, more))
}

func (w *familyWorld) learns(cohort, child, day string) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.teacher("operator", "POST", courseCohorts+"/"+cohort+"/learners", fmt.Sprintf(`{"studentId":"%s","joined":"%s"}`, w.students[child], day))
}

func (w *familyWorld) plan(cohort, tutor, day, begins string, weeks int) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.teacher("operator", "POST", courseCohorts+"/"+cohort+"/sessions",
		fmt.Sprintf(`{"day":"%s","begins":"%s","minutes":80,"mode":"face_to_face","tutorId":"%s","topic":"Pola dasar","place":"Ruang 1","weeks":%d}`, day, begins, w.staff[tutor], weeks))
}

func (w *familyWorld) group(role, cohort string) map[string]any {
	w.t.Helper()
	return w.must(w.teacher(role, "GET", courseCohorts+"/"+cohort, ""), 200)
}

func (w *familyWorld) learner(cohort, child string) map[string]any {
	w.t.Helper()
	for _, l := range rows(w.group("operator", cohort), "learners") {
		if l["studentId"] == w.students[child].String() {
			return l
		}
	}
	w.t.Fatalf("%s is not in the group", child)
	return nil
}

func (w *familyWorld) sessionOn(cohort, day string) string {
	w.t.Helper()
	for _, s := range rows(w.group("operator", cohort), "sessions") {
		if s["day"] == day && s["cancelReason"] == nil {
			return fmt.Sprint(s["id"])
		}
	}
	w.t.Fatalf("no session on %s", day)
	return ""
}

// came records statuses by child in the order of the arguments: child, status, child, status.
func (w *familyWorld) came(role, cohort, session string, version int, marks ...string) *httptest.ResponseRecorder {
	w.t.Helper()
	items := make([]string, 0, len(marks)/2)
	for i := 0; i+1 < len(marks); i += 2 {
		items = append(items, fmt.Sprintf(`{"learnerId":"%v","status":"%s"}`, w.learner(cohort, marks[i])["id"], marks[i+1]))
	}
	return w.as(w.subjects[role], "PUT", courseSessions+"/"+session+"/attendance", `{"items":[`+strings.Join(items, ",")+`]}`, tenancy.Header, w.unit.String(), "If-Match", fmt.Sprintf(`"%d"`, version))
}

func (w *familyWorld) grade(role, cohort, child string, scores ...int) *httptest.ResponseRecorder {
	w.t.Helper()
	l := w.learner(cohort, child)
	materials := w.group("operator", cohort)["programme"].(map[string]any)["materials"].([]any)
	items := make([]string, len(scores))
	for i, s := range scores {
		items[i] = fmt.Sprintf(`{"materialId":"%v","score":%d}`, materials[i].(map[string]any)["id"], s)
	}
	return w.as(w.subjects[role], "PUT", fmt.Sprintf("/course/learners/%v/scores", l["id"]), `{"items":[`+strings.Join(items, ",")+`]}`, tenancy.Header, w.unit.String(), "If-Match", fmt.Sprintf(`"%v"`, l["version"]))
}

func (w *familyWorld) certify(cohort, child string) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.teacher("operator", "POST", fmt.Sprintf("/course/learners/%v/certificate", w.learner(cohort, child)["id"]), "")
}

// finished is a group in which a1 attended everything and passed.
func (w *familyWorld) finished(kind string) (programme, cohort string) {
	w.t.Helper()
	programme = w.programme("Menjahit "+kind, kind)
	cohort = w.cohort(programme, "Angkatan 1", "")
	w.must(w.learns(cohort, "a1", "2027-02-01"), 201)
	begins := map[string]string{"skill": "13:00", "life_skill": "15:00"}[kind] // one tutor teaches both
	w.must(w.plan(cohort, "homeroom_a", "2027-02-05", begins, 1), 204)
	w.must(w.came("homeroom_a", cohort, w.sessionOn(cohort, "2027-02-05"), 0, "a1", "present"), 204)
	w.must(w.grade("homeroom_a", cohort, "a1", 70, 88), 204)
	return programme, cohort
}

func TestCoursesAreOffByDefault(t *testing.T) {
	t.Parallel()
	w := courseWorld(t)
	w.exec(`UPDATE flag.feature_flags SET enabled=false WHERE key='course.programmes' AND unit_id=$1`, w.unit)
	w.openDoor()
	wantProblem(t, w.teacher("operator", "GET", courseProgrammes, ""), 403, "course-off")
	wantProblem(t, w.teacher("homeroom_a", "GET", courseSessions, ""), 403, "course-off")
	wantProblem(t, w.about("ibu", "a1", childCourses), 403, "course-off")
}

// AC-001: rolling intake, one group per programme and the last place.
func TestLearnersJoinOnAnyDay(t *testing.T) {
	t.Parallel()
	w := courseWorld(t)
	programme := w.programme("Bahasa Inggris", "tutoring")
	wantProblem(t, w.teacher("operator", "POST", courseProgrammes, `{"name":"bahasa inggris","kind":"tutoring","pass":70,"share":50,"archived":false,"materials":[{"name":"X"}]}`), 409, "course-name-taken")
	small := w.cohort(programme, "Sore", `,"ends":"2027-06-30","places":1`)
	other := w.cohort(programme, "Pagi", "")
	wantProblem(t, w.learns(small, "a1", "2027-01-31"), 409, "cohort-closed")
	wantProblem(t, w.learns(small, "a1", "2027-07-01"), 409, "cohort-closed")

	codes := make([]int, 2)
	var wait sync.WaitGroup
	wait.Go(func() { codes[0] = w.learns(small, "a1", "2027-02-03").Code })
	wait.Go(func() { codes[1] = w.learns(small, "a2", "2027-02-10").Code })
	wait.Wait()
	if codes[0]+codes[1] != 201+409 {
		t.Errorf("two learners for the last place gave %v", codes)
	}
	in, out := "a1", "a2"
	if codes[1] == 201 {
		in, out = out, in
	}
	wantProblem(t, w.learns(small, out, "2027-02-11"), 409, "cohort-full")
	wantProblem(t, w.learns(other, in, "2027-02-11"), 409, "already-learning")
	w.must(w.learns(other, out, "2027-02-11"), 201)

	learner := w.learner(small, in)["id"]
	leave := func(day string) *httptest.ResponseRecorder {
		return w.teacher("operator", "POST", fmt.Sprintf("/course/learners/%v/end", learner), `{"left":"`+day+`","reason":"Pindah rumah"}`)
	}
	wantProblem(t, leave("2027-02-13"), 422, "validation-failed")
	w.must(leave("2027-02-12"), 204)
	// A place that is free today was still occupied yesterday.
	wantProblem(t, w.learns(small, "b1", "2027-02-11"), 409, "cohort-full")
	w.must(w.learns(small, "b1", "2027-02-12"), 201)
	wantProblem(t, leave("2027-02-12"), 409, "learner-left")
	wantProblem(t, w.learns(other, in, "2027-02-11"), 409, "already-learning")
	w.must(w.learns(other, in, "2027-02-12"), 201)
	if n := len(rows(w.group("operator", other), "learners")); n != 2 {
		t.Errorf("%d learners in the morning group", n)
	}
	wantProblem(t, w.teacher("operator", "POST", courseCohorts+"/"+other+"/learners", `{"studentId":"`+value.NewID().String()+`","joined":"2027-02-12"}`), 404, "not-found")
}

// AC-002: a repeated session is planned as a whole or not at all.
func TestATutorTeachesOneGroupAtATime(t *testing.T) {
	t.Parallel()
	w := courseWorld(t)
	programme := w.programme("Menjahit", "skill")
	first, second := w.cohort(programme, "A", ""), w.cohort(programme, "B", `,"ends":"2027-03-31"`)
	w.must(w.plan(first, "homeroom_a", "2027-02-15", "13:00", 4), 204)
	if n := len(rows(w.group("operator", first), "sessions")); n != 4 {
		t.Fatalf("%d sessions for 4 weeks", n)
	}
	busy := w.plan(second, "homeroom_a", "2027-02-01", "14:00", 4)
	wantProblem(t, busy, 409, "tutor-busy")
	if !strings.Contains(busy.Body.String(), "15-02-2027") {
		t.Errorf("the refusal does not name the day: %s", busy.Body)
	}
	if n := len(rows(w.group("operator", second), "sessions")); n != 0 {
		t.Errorf("a refused plan left %d sessions", n)
	}
	w.must(w.plan(second, "homeroom_a", "2027-02-15", "14:20", 1), 204)
	w.must(w.plan(second, "homeroom_b", "2027-02-15", "13:00", 1), 204)
	wantProblem(t, w.plan(second, "homeroom_b", "2027-03-29", "13:00", 2), 422, "validation-failed")
	wantProblem(t, w.plan(second, "homeroom_b", "2027-02-20", "23:30", 1), 422, "validation-failed")

	codes := make([]int, 2)
	var wait sync.WaitGroup
	wait.Go(func() { codes[0] = w.plan(first, "homeroom_b", "2027-02-23", "09:00", 1).Code })
	wait.Go(func() { codes[1] = w.plan(second, "homeroom_b", "2027-02-23", "09:30", 1).Code })
	wait.Wait()
	if codes[0]+codes[1] != 204+409 {
		t.Errorf("two plans for one tutor gave %v", codes)
	}
	late := w.sessionOn(first, "2027-03-08")
	cancel := func() *httptest.ResponseRecorder {
		return w.teacher("operator", "POST", courseSessions+"/"+late+"/cancel", `{"reason":"Tutor sakit"}`)
	}
	w.must(cancel(), 204)
	wantProblem(t, cancel(), 409, "session-cancelled")
	w.must(w.plan(second, "homeroom_a", "2027-03-08", "13:00", 1), 204)
}

// AC-003 and the counting of AC-004 on real rows.
func TestAttendanceNamesTheLearnersOfTheDay(t *testing.T) {
	t.Parallel()
	w := courseWorld(t)
	cohort := w.cohort(w.programme("Paket B setara SMP", "paket_b"), "Malam", "")
	w.must(w.learns(cohort, "a1", "2027-02-01"), 201)
	w.must(w.learns(cohort, "a2", "2027-02-10"), 201)
	for _, day := range []string{"2027-02-05", "2027-02-11", "2027-02-12"} {
		w.must(w.plan(cohort, "homeroom_a", day, "13:00", 1), 204)
	}
	early, both := w.sessionOn(cohort, "2027-02-05"), w.sessionOn(cohort, "2027-02-11")
	agenda := func() (lacking int) {
		for _, x := range rows(w.must(w.teacher("homeroom_a", "GET", courseSessions, ""), 200), "items") {
			if x["needsAttendance"] == true {
				lacking++
			}
		}
		return lacking
	}
	if n := agenda(); n != 2 {
		t.Errorf("%d sessions lack attendance, want the two that began", n)
	}
	wantProblem(t, w.came("homeroom_a", cohort, early, 0, "a1", "present", "a2", "present"), 409, "learners-changed")
	wantProblem(t, w.came("homeroom_a", cohort, both, 0, "a1", "present"), 409, "learners-changed")
	wantProblem(t, w.came("homeroom_a", cohort, w.sessionOn(cohort, "2027-02-12"), 0, "a1", "present", "a2", "present"), 409, "session-not-begun")
	w.must(w.came("homeroom_a", cohort, early, 0, "a1", "present"), 204)
	w.must(w.came("homeroom_a", cohort, both, 0, "a1", "present", "a2", "excused"), 204)
	wantProblem(t, w.came("homeroom_a", cohort, both, 0, "a1", "absent", "a2", "absent"), 412, "version-conflict")
	w.must(w.came("operator", cohort, both, 1, "a1", "present", "a2", "present"), 204)
	if n := agenda(); n != 0 {
		t.Errorf("%d sessions lack attendance", n)
	}
	for child, want := range map[string]string{"a1": "map[attended:2 held:2 load:map[creditTenths:1 credits:115 hourTenths:40]]", "a2": "map[attended:1 held:1 load:map[creditTenths:0 credits:115 hourTenths:20]]"} {
		if got := fmt.Sprint(w.learner(cohort, child)["progress"]); got != want {
			t.Errorf("%s: %s, want %s", child, got, want)
		}
	}
	w.must(w.teacher("operator", "POST", courseSessions+"/"+both+"/cancel", `{"reason":"Salah catat"}`), 204)
	wantProblem(t, w.came("homeroom_a", cohort, both, 2, "a1", "present", "a2", "present"), 409, "session-cancelled")
	if got := fmt.Sprint(w.learner(cohort, "a2")["progress"]); got != "map[attended:0 held:0 load:map[creditTenths:0 credits:115 hourTenths:0]]" {
		t.Errorf("a cancelled session counts: %s", got)
	}
	w.must(w.grade("homeroom_a", cohort, "a1", 90, 90), 204)
	wantProblem(t, w.certify(cohort, "a1"), 409, "no-certificate")
}

// AC-005 and AC-006: what a certificate needs, what it says for good, and one at a time.
func TestCertificatesStayAsIssued(t *testing.T) {
	t.Parallel()
	w := courseWorld(t)
	programme, cohort := w.finished("skill")
	accredit := func(role, version, until string) *httptest.ResponseRecorder {
		return w.as(w.subjects[role], "PUT", "/course/accreditation", `{"number":"BAN-PNF-77","until":"`+until+`"}`, tenancy.Header, w.unit.String(), "If-Match", version)
	}
	w.must(accredit("principal", `"0"`, "2027-02-11"), 204)
	wantProblem(t, accredit("principal", `"0"`, "2027-02-11"), 412, "version-conflict")
	if rec := accredit("operator", `"1"`, "2030-01-01"); rec.Code != 403 {
		t.Errorf("the office records the accreditation: %d", rec.Code)
	}
	w.must(w.grade("homeroom_a", cohort, "a1", 69), 204)
	wantProblem(t, w.certify(cohort, "a1"), 409, "learner-not-ready")
	w.must(w.grade("homeroom_a", cohort, "a1", 70), 204)

	codes := make([]int, 2)
	var wait sync.WaitGroup
	for i := range codes {
		wait.Go(func() { codes[i] = w.certify(cohort, "a1").Code })
	}
	wait.Wait()
	if codes[0]+codes[1] != 201+409 {
		t.Errorf("two requests for one certificate gave %v", codes)
	}
	held := func() map[string]any { return rows(w.learner(cohort, "a1"), "certificates")[0] }
	first := held()
	if first["kind"] != "completion" || first["accreditation"] != "" {
		t.Errorf("the accreditation ended yesterday: %v", first)
	}
	w.must(w.as(w.subjects["operator"], "PUT", courseProgrammes+"/"+programme, `{"name":"Tata Busana","kind":"skill","pass":10,"share":0,"archived":false,"materials":[{"name":"Lain"}]}`,
		tenancy.Header, w.unit.String(), "If-Match", `"1"`), 200)
	if got := held(); fmt.Sprint(got) != fmt.Sprint(first) || got["programme"] != "Menjahit skill" {
		t.Errorf("a changed programme changed the certificate: %v", got)
	}
	cancel := fmt.Sprintf("/course/certificates/%v/cancel", first["id"])
	if rec := w.teacher("operator", "POST", cancel, `{"reason":"Nama salah"}`); rec.Code != 403 {
		t.Errorf("the office cancels a certificate: %d", rec.Code)
	}
	w.must(w.teacher("principal", "POST", cancel, `{"reason":"Nama salah"}`), 204)
	wantProblem(t, w.teacher("principal", "POST", cancel, `{"reason":"Nama salah"}`), 409, "certificate-cancelled")
	wantProblem(t, w.certify(cohort, "a1"), 409, "learner-not-ready") // the new material has no score

	_, again := w.finished("life_skill")
	w.must(accredit("principal", `"1"`, "2027-02-12"), 204)
	w.must(w.certify(again, "a1"), 201)
	if got := rows(w.learner(again, "a1"), "certificates")[0]; got["kind"] != "completion" || got["number"] == first["number"] {
		t.Errorf("a life skills programme got %v", got)
	}
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE action LIKE 'course.%' AND (entry::text ILIKE '%nama salah%' OR entry::text ILIKE '%menjahit%')`); n != 0 {
		t.Errorf("%d audit entries hold text", n)
	}
}

// AC-007: who reaches which group.
func TestTutorsReachTheirOwnGroups(t *testing.T) {
	t.Parallel()
	w := courseWorld(t)
	_, cohort := w.finished("skill")
	session := w.sessionOn(cohort, "2027-02-05")
	for _, path := range []string{courseCohorts + "/" + cohort, courseSessions + "/" + session} {
		for _, role := range []string{"operator", "principal", "homeroom_a"} {
			w.must(w.teacher(role, "GET", path, ""), 200)
		}
		wantProblem(t, w.teacher("homeroom_b", "GET", path, ""), 404, "not-found")
		for _, role := range []string{"treasurer", "teller"} {
			if rec := w.teacher(role, "GET", path, ""); rec.Code != 403 {
				t.Errorf("%s reads %s: %d", role, path, rec.Code)
			}
		}
	}
	if n := len(rows(w.must(w.teacher("homeroom_b", "GET", courseCohorts, ""), 200), "items")); n != 0 {
		t.Errorf("another tutor lists %d groups", n)
	}
	wantProblem(t, w.came("homeroom_b", cohort, session, 1, "a1", "absent"), 404, "not-found")
	wantProblem(t, w.grade("homeroom_b", cohort, "a1", 100), 404, "not-found")
	for name, rec := range map[string]*httptest.ResponseRecorder{
		"the principal records attendance": w.came("principal", cohort, session, 1, "a1", "absent"),
		"the principal scores":             w.grade("principal", cohort, "a1", 100),
		"a tutor plans":                    w.teacher("homeroom_a", "POST", courseCohorts+"/"+cohort+"/sessions", `{}`),
		"a tutor certifies":                w.teacher("homeroom_a", "POST", fmt.Sprintf("/course/learners/%v/certificate", w.learner(cohort, "a1")["id"]), ""),
	} {
		if rec.Code != 403 {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body)
		}
	}
	other := tenancy.Scope{Subject: "x", Unit: value.NewID(), Foundation: w.foundation, Write: true}
	for _, table := range []string{"programme", "cohort", "learner", "session", "attendance", "score", "certificate", "accreditation"} {
		if n, err := w.scopedCount(other, `SELECT count(*) FROM course.`+table); err != nil || n != 0 {
			t.Errorf("another unit reads %d of %s: %v", n, table, err)
		}
	}
}

// AC-008: a guardian and a learner read their own courses, and the database gives them nobody else's.
func TestFamilyReadsItsOwnCourses(t *testing.T) {
	t.Parallel()
	w := courseWorld(t)
	_, cohort := w.finished("skill")
	w.must(w.learns(cohort, "b1", "2027-02-06"), 201)
	w.must(w.plan(cohort, "homeroom_a", "2027-02-19", "13:00", 1), 204)
	certificate := w.must(w.certify(cohort, "a1"), 201)
	w.enrol("murid", "a1")
	for _, who := range []string{"ibu", "murid"} {
		items := rows(w.must(w.about(who, "a1", childCourses), 200), "items")
		if len(items) != 1 {
			t.Fatalf("%s reads %d courses", who, len(items))
		}
		c := items[0]
		sessions := rows(c, "sessions")
		if len(sessions) != 2 || sessions[0]["status"] != "present" || sessions[1]["status"] != nil {
			t.Errorf("%s reads sessions %v", who, sessions)
		}
		if fmt.Sprint(c["progress"]) != "map[attended:1 held:1]" || c["certificate"].(map[string]any)["number"] != certificate["number"] {
			t.Errorf("%s reads %v", who, c)
		}
	}
	other := rows(w.must(w.about("lain", "b1", childCourses), 200), "items")
	if len(other) != 1 || len(rows(other[0], "sessions")) != 1 || other[0]["certificate"] != nil {
		t.Errorf("the other child reads %v", other)
	}
	wantProblem(t, w.about("ibu", "b1", childCourses), 404, "child-not-found")

	for function, want := range map[string]int{"family_courses": 1, "family_sessions": 2, "family_scores": 2, "family_certificates": 1} {
		if n, err := w.familyCount("a1", w.guardians["a1"], `SELECT count(*) FROM course.`+function+`()`); err != nil || n != want {
			t.Errorf("%s answers %d, want %d: %v", function, n, want, err)
		}
	}
	for _, table := range []string{"learner", "score", "certificate", "session"} {
		if _, err := w.familyCount("a1", w.guardians["a1"], `SELECT count(*) FROM course.`+table); err == nil {
			t.Errorf("a family reads the table %s", table)
		}
	}
	w.must(w.teacher("principal", "POST", fmt.Sprintf("/course/certificates/%v/cancel", certificate["id"]), `{"reason":"Nama salah"}`), 204)
	if got := rows(w.must(w.about("ibu", "a1", childCourses), 200), "items")[0]["certificate"]; got != nil {
		t.Errorf("a cancelled certificate reaches the family: %v", got)
	}
}
