//go:build integration

package integration

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/modules/admission"
)

const testAndReading = `"steps":[{"kind":"written_test","weight":60},{"kind":"quran","weight":40},{"kind":"health"}]`

func (w admissionWorld) level(level string) {
	w.exec(`UPDATE org.unit SET level=$2 WHERE id=$1`, w.unit, level)
}

func (w admissionWorld) stepWave() string {
	return w.open(strings.TrimSuffix(w.plan(w.first, 2, "score", "2027-02-01", "2027-02-28", ""), "}") + "," + testAndReading + "}")
}

func session(step, day string, room int, more string) string {
	return fmt.Sprintf(`{"step":"%s","day":"%s","startsAt":"08:00","endsAt":"09:30","place":"Ruang 1","room":%d%s}`, step, day, room, more)
}

func (w admissionWorld) planSession(wave, body string) string {
	w.t.Helper()
	return "/sessions/" + w.id(w.must(w.call(w.operator, "POST", "/admission"+wave+"/sessions", body), 201)).String()
}

// sessionAt reads one session of a wave.
func (w admissionWorld) sessionAt(wave, session string) map[string]any {
	w.t.Helper()
	for _, x := range rows(w.read(wave+"/sessions"), "items") {
		if x["id"] == strings.TrimPrefix(session, "/sessions/") {
			return x
		}
	}
	w.t.Fatalf("no session %s", session)
	return nil
}

func bare(paths ...string) string {
	out := make([]string, len(paths))
	for n, p := range paths {
		out[n] = `"` + p[strings.LastIndex(p, "/")+1:] + `"`
	}
	return strings.Join(out, ",")
}

// AC-007: an SD cannot test or mark its first grade, an SMP can.
func TestFirstGradeOfAPrimarySchoolTakesNoTest(t *testing.T) {
	t.Parallel()
	w := newAdmissionWorld(t)
	w.on()
	send := func(order, steps string) (int, string) {
		rec := w.call(w.operator, "POST", "/admission/intakes", strings.TrimSuffix(w.plan(w.first, 2, order, "2027-02-01", "2027-02-28", ""), "}")+`,"steps":[`+steps+`]}`)
		return rec.Code, rec.Body.String()
	}
	for _, c := range []struct {
		level, untested, order, steps string
		want                          int
		problem                       string
	}{
		{"sd", "first", "registered", `{"kind":"observation"},{"kind":"parent_interview"}`, 201, ""},
		{"sd", "first", "registered", `{"kind":"written_test"}`, 422, "step-forbidden"},
		{"sd", "first", "score", ``, 422, "intake-score-forbidden"},
		{"tk", "all", "registered", `{"kind":"written_test"}`, 422, "step-forbidden"},
		{"smp", "none", "score", `{"kind":"written_test","weight":100}`, 201, ""},
		{"smp", "none", "registered", `{"kind":"written_test","weight":100}`, 422, "validation-failed"},
	} {
		w.level(c.level)
		if got := w.read("/form-catalogue")["untested"]; got != c.untested {
			t.Errorf("%s: untested %v", c.level, got)
		}
		if code, body := send(c.order, c.steps); code != c.want || !strings.Contains(body, c.problem) {
			t.Errorf("%s %s [%s]: %d %s", c.level, c.order, c.steps, code, body)
		}
	}
}

// AC-008: planning, results by the examiner, the weighted score, and who may see what.
func TestStepsFromPlanToScore(t *testing.T) {
	t.Parallel()
	w := newAdmissionWorld(t)
	w.on()
	w.level("smp")
	wave := w.stepWave()
	a, b := w.register(wave, "Ani", "2014-01-01", ""), w.register(wave, "Beni", "2014-02-01", "")
	teacher, other := w.subjects["homeroom_a"], w.subjects["homeroom_b"]
	holds := `,"examinerId":"` + w.staff["homeroom_a"].String() + `"`

	w.refused(w.call(w.operator, "POST", "/admission"+wave+"/sessions", session("placement", "2027-02-15", 2, "")), 422, "validation-failed")
	test := w.planSession(wave, session("written_test", "2027-02-15", 1, holds))
	w.refused(w.call(w.operator, "PUT", "/admission"+test+"/applicants", `{"applicationIds":[`+bare(a, b)+`]}`, "If-Match", `"1"`), 409, "session-full")
	got := w.must(w.call(w.operator, "PUT", "/admission"+test+"/applicants", `{"applicationIds":[`+bare(a)+`]}`, "If-Match", match(w.sessionAt(wave, test))), 200)
	if len(got["children"].([]any)) != 1 || got["examinerName"] != "Staf homeroom_a" || got["marked"] != true {
		t.Errorf("the session: %v", got)
	}
	left := rows(w.read(wave+"/sessions"), "unplaced")
	if len(left) != 3 || len(left[0]["children"].([]any)) != 1 || len(left[1]["children"].([]any)) != 2 {
		t.Errorf("without a session: %v", left)
	}
	w.refused(w.call(w.operator, "DELETE", "/admission"+test, "", "If-Match", match(got)), 409, "session-used")
	empty := w.planSession(wave, session("quran", "2027-02-16", 5, ""))
	w.must(w.call(w.operator, "PUT", "/admission"+empty, `{"day":"2027-02-17","startsAt":"10:00","endsAt":"11:00","place":"Masjid","room":3}`, "If-Match", `"1"`), 200)
	w.must(w.call(w.operator, "DELETE", "/admission"+empty, "", "If-Match", `"2"`), 204)

	// The teacher sees the sessions they hold and nothing else of the intake.
	mine := rows(w.must(w.call(teacher, "GET", "/admission/my-sessions", ""), 200), "items")
	if len(mine) != 1 || !strings.Contains(mustJSON(t, mine), "Ani") || strings.Contains(mustJSON(t, mine), "Beni") {
		t.Errorf("the teacher's sessions: %v", mine)
	}
	if n := len(rows(w.must(w.call(other, "GET", "/admission/my-sessions", ""), 200), "items")); n != 0 {
		t.Errorf("another teacher sees %d sessions", n)
	}
	for _, path := range []string{wave + "/sessions", a, wave + "/applications"} {
		if rec := w.call(teacher, "GET", "/admission"+path, ""); rec.Code != 403 {
			t.Errorf("a teacher reads %s: %d", path, rec.Code)
		}
	}
	check := func(who, child, step, body string, status int, kind string) string {
		t.Helper()
		rec := w.call(who, "PUT", "/admission"+child+"/results/"+step, body)
		if status != 200 {
			w.refused(rec, status, kind)
			return ""
		}
		return w.id(w.must(rec, 200)).String()
	}
	check(other, a, "written_test", `{"outcome":"done","mark":80}`, 404, "not-found")
	check(teacher, b, "written_test", `{"outcome":"done","mark":80}`, 404, "not-found")
	check(teacher, a, "written_test", `{"outcome":"done"}`, 422, "validation-failed")
	first := check(teacher, a, "written_test", `{"outcome":"done","mark":80,"note":"Teliti sekali"}`, 200, "")
	check(teacher, a, "written_test", `{"outcome":"done","mark":90}`, 409, "step-has-result")
	check(teacher, a, "written_test", `{"outcome":"done","mark":85,"replaces":"`+first+`"}`, 200, "")
	check(w.operator, a, "quran", `{"outcome":"done","mark":90.5}`, 200, "")

	if got := w.read(a); got["ready"] != false || got["score"] != 87.2 {
		t.Errorf("before the health check: ready %v, score %v", got["ready"], got["score"])
	}
	w.refused(w.post(w.operator, a, "/results/health/waive", `{"reason":" "}`), 422, "validation-failed")
	got = w.must(w.post(w.operator, a, "/results/health/waive", `{"reason":"Sudah membawa surat dokter"}`), 200)
	if got["ready"] != true || len(got["steps"].([]any)) != 3 {
		t.Errorf("after the last step: %v", got)
	}
	w.refused(w.post(w.operator, a, "/results/health/waive", `{"reason":"Lagi"}`), 409, "step-has-result")
	w.refused(w.call(w.operator, "PUT", "/admission"+test+"/applicants", `{"applicationIds":[]}`, "If-Match", match(w.sessionAt(wave, test))), 409, "step-has-result")
	w.must(w.call(w.operator, "DELETE", "/admission"+a+"/results/health", "", "If-Match", match(w.read(a))), 200)
	if got := w.read(a); got["ready"] != false {
		t.Error("a voided result still counts")
	}

	// A child who did not come moves to another day, and the old outcome goes.
	again := w.planSession(wave, session("written_test", "2027-02-18", 2, ""))
	w.must(w.call(w.operator, "PUT", "/admission"+again+"/applicants", `{"applicationIds":[`+bare(b)+`]}`, "If-Match", match(w.sessionAt(wave, again))), 200)
	check(w.operator, b, "written_test", `{"outcome":"absent"}`, 200, "")
	if left := rows(w.read(wave+"/sessions"), "unplaced")[0]["children"].([]any); len(left) != 1 {
		t.Errorf("a child who did not come needs another day: %v", left)
	}
	later := w.planSession(wave, session("written_test", "2027-02-19", 2, ""))
	w.must(w.call(w.operator, "PUT", "/admission"+later+"/applicants", `{"applicationIds":[`+bare(b)+`]}`, "If-Match", match(w.sessionAt(wave, later))), 200)
	if n := len(w.sessionAt(wave, again)["children"].([]any)); n != 0 {
		t.Errorf("%d children stay behind", n)
	}
	if n := w.count(`SELECT count(*) FROM admission.step_result WHERE unit_id=$1 AND outcome='absent' AND voided_at IS NOT NULL`, w.unit); n != 1 {
		t.Errorf("%d voided absences", n)
	}

	// Notes are sealed, and neither the log nor the audit trail holds one.
	if n := w.count(`SELECT count(*) FROM admission.step_result WHERE unit_id=$1 AND position('Teliti'::bytea IN note_ciphertext)>0`, w.unit); n != 0 {
		t.Error("a note stands open in the table")
	}
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE unit_id=$1 AND changes::text LIKE '%Teliti%'`, w.unit); n != 0 || strings.Contains(w.logs.String(), "Teliti") {
		t.Error("a note reached the audit trail or the log")
	}
	if n := w.count(`SELECT count(*) FROM audit.read_entry WHERE unit_id=$1 AND operation='listMySessions'`, w.unit); n == 0 {
		t.Error("the read of a teacher is not audited")
	}

	// FR-023: places and results go with the details.
	w.must(w.post(w.head, wave, "/close", ""), 200)
	w.exec(`UPDATE admission.intake SET closed_at=now()-interval '181 days' WHERE unit_id=$1`, w.unit)
	if err := admission.EraseApplications(t.Context(), w.db.ReconcileURL, w.files); err != nil {
		t.Fatal(err)
	}
	if n := w.count(`SELECT (SELECT count(*) FROM admission.step_result)+(SELECT count(*) FROM admission.session_seat)`); n != 0 {
		t.Errorf("%d results and places after erasing", n)
	}
}

// FR-016, NFR-002, NFR-003: families race for the last place, and never see a result.
func TestFamiliesChooseASession(t *testing.T) {
	t.Parallel()
	w := newAdmissionWorld(t)
	w.on()
	w.level("smp")
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('admission.online',$1,true)`, w.unit)
	wave := w.stepWave()
	w.must(w.call(w.operator, "PUT", "/admission/portal", `{"address":"`+pageAddress+`","published":true}`), 200)
	codes, taken := make([]string, 0, 3), make([]string, 0, 3)
	for _, name := range []string{"Ani", "Beni", "Cici"} {
		codes = append(codes, w.apply(wave, name, "2014-01-01"))
		taken = append(taken, "/applications/"+w.must(w.post(w.operator, w.form(wave, name), "/take", `{"documentsSeen":[]}`), 200)["applicationId"].(string))
	}
	last := w.planSession(wave, session("written_test", "2027-02-15", 1, `,"familyPicks":true`))
	office := w.planSession(wave, session("written_test", "2027-02-16", 5, ""))
	today := w.planSession(wave, session("written_test", "2027-02-12", 5, `,"familyPicks":true`))
	choose := func(code, session string) (int, string) {
		rec := w.anyone("PUT", "/own-application/sessions/written_test", `{"sessionId":`+bare(session)+`}`, "X-Application-Code", code)
		return rec.Code, rec.Body.String()
	}
	if page := rows(w.must(w.anyone("GET", "/pages/"+pageAddress, ""), 200), "waves")[0]; mustJSON(t, page["steps"]) != `["written_test","quran","health"]` {
		t.Errorf("a visitor reads the steps %v", page["steps"])
	}
	steps := rows(w.follow(codes[0]), "steps")
	if len(steps) != 3 || len(steps[0]["choices"].([]any)) != 1 || steps[0]["session"] != nil {
		t.Errorf("what a family may choose: %v", steps)
	}
	for _, s := range []string{office, today} {
		if code, _ := choose(codes[0], s); code != 409 && code != 404 {
			t.Errorf("a session that is not theirs to choose: %d", code)
		}
	}
	var wg sync.WaitGroup
	got := make([]int, len(codes))
	for n, code := range codes {
		wg.Go(func() { got[n], _ = choose(code, last) })
	}
	wg.Wait()
	won := -1
	for n, status := range got {
		if status == 200 {
			if won >= 0 {
				t.Errorf("two families have the last place: %v", got)
			}
			won = n
		} else if status != 409 {
			t.Errorf("a full session: %v", got)
		}
	}
	if won < 0 {
		t.Fatalf("nobody got the place: %v", got)
	}
	w.must(w.call(w.operator, "PUT", "/admission"+taken[won]+"/results/written_test", `{"outcome":"done","mark":37.25,"note":"Rahasia"}`), 200)
	own := w.follow(codes[won])
	text := mustJSON(t, own)
	if s := rows(own, "steps")[0]; s["settled"] != true || s["session"] == nil || own["number"] == nil || strings.Contains(text, "37.25") || strings.Contains(text, "Rahasia") || strings.Contains(text, "mark") {
		t.Errorf("the family reads %v", own)
	}

	pool, err := pgxpool.New(t.Context(), w.db.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	var digest string
	if err := w.db.Owner.QueryRow(t.Context(), `SELECT encode(code_digest,'hex') FROM admission.submission WHERE application_id=$1`, strings.TrimPrefix(taken[won], "/applications/")).Scan(&digest); err != nil {
		t.Fatal(err)
	}
	for sql, want := range map[string]int{
		"SELECT count(*) FROM admission.session_seat":                                          1, // only its own
		"SELECT count(id) FROM admission.session":                                              2, // those families choose
		"SELECT count(*) FROM admission.step_result":                                           -1,
		"SELECT count(examiner_staff) FROM admission.session":                                  -1,
		"WITH x AS (DELETE FROM admission.session_seat RETURNING step) SELECT count(*) FROM x": -1,
	} {
		n := 0
		err := pgx.BeginFunc(t.Context(), pool, func(tx pgx.Tx) error {
			if _, err := tx.Exec(t.Context(), `SELECT set_config('app.applicant_code',$1,true),set_config('role','cendekia_applicant',true)`, digest); err != nil {
				return err
			}
			return tx.QueryRow(t.Context(), sql).Scan(&n)
		})
		var pg *pgconn.PgError
		if denied := errors.As(err, &pg) && pg.Code == "42501"; denied != (want < 0) || (!denied && (err != nil || n != want)) {
			t.Errorf("%s: %d rows (%v), want %d", sql, n, err, want)
		}
	}
}
