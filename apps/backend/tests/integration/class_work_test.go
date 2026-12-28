//go:build integration

package integration

import (
	"fmt"
	"strings"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func newClassWorkWorld(t *testing.T) reportWorld {
	t.Helper()
	w := newReportWorld(t, "learning")
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('learning.class_work',$1,true)`, w.unit)
	return w
}

func planned(subject, title, goals string, shared bool, more string) string {
	return fmt.Sprintf(`{"subjectId":"%s","grade":"Seven","title":"%s","meetings":2,"goals":"%s","steps":"Diskusi","assessment":"Lembar kerja","materials":[{"title":"Ringkasan","text":"Setengah","link":""}],"shared":%t%s}`, subject, title, goals, shared, more)
}

// A plan reaches its meetings, a colleague of the subject and the principal, and nobody else.
func TestLessonPlan(t *testing.T) {
	t.Parallel()
	w := newClassWorkWorld(t)
	maths, art := w.subject("MTK", "Matematika", "score", 1), w.subject("SBD", "Seni Budaya", "score", 2)
	taught := w.teach(0, [2]string{maths, "maths"}, [2]string{art, "homeroom_a"})
	classB := w.classes["homeroom_b"].String()
	inB := rows(w.must(w.call(w.operator, "PUT", "/academic/classes/"+classB+"/teaching", fmt.Sprintf(`{"schoolYearId":"%s","items":[{"subjectId":"%s","staffId":"%s"}]}`, w.year, maths, w.staff["homeroom_a"]), "If-Match", `"0"`), 200), "items")[0]["id"].(string)

	w.refused(w.call(w.maths, "POST", "/learning/plans", planned(art, "Warna", "", false, ""), "Idempotency-Key", "art"), 422, "learning-subject-invalid")
	w.refused(w.call(w.maths, "POST", "/learning/plans", strings.Replace(planned(maths, "Pecahan", "", false, ""), `"link":""`, `"link":"javascript:x"`, 1), "Idempotency-Key", "bad"), 422, "validation-failed")
	draft := w.must(w.call(w.maths, "POST", "/learning/plans", planned(maths, "Pecahan", "", false, ""), "Idempotency-Key", "one"), 201)
	again := w.must(w.call(w.maths, "POST", "/learning/plans", planned(maths, "Pecahan", "", false, ""), "Idempotency-Key", "one"), 201)
	if draft["complete"] != false || again["id"] != draft["id"] {
		t.Errorf("draft = %v, retry = %v", draft, again["id"])
	}
	w.refused(w.call(w.maths, "POST", "/learning/plans", planned(maths, "Desimal", "", false, ""), "Idempotency-Key", "one"), 422, "idempotency-key-reused")

	one := "/learning/plans/" + w.id(draft).String()
	w.refused(w.call(w.home, "GET", one, ""), 404, "not-found")
	share := planned(maths, "Pecahan", "Menjumlahkan pecahan", true, `,"archived":false`)
	w.refused(w.call(w.home, "PUT", one, share, "If-Match", `"1"`), 404, "not-found")
	if full := w.must(w.call(w.maths, "PUT", one, share, "If-Match", `"1"`), 200); full["complete"] != true {
		t.Errorf("a plan with all three parts is not complete: %v", full)
	}
	w.refused(w.call(w.maths, "PUT", one, share, "If-Match", `"1"`), 412, "version-conflict")
	w.must(w.call(w.home, "GET", one, ""), 200)
	if rec := w.call(w.operator, "GET", one, ""); rec.Code != 403 {
		t.Errorf("the office reads a plan: %d", rec.Code)
	}

	// Each teacher plans their own meetings of the plan's subject.
	set := func(who, plan, key string, meetings ...string) (string, string, string, string, string, string) {
		return who, "POST", "/learning/schedule", `{` + plan + `"meetings":[` + strings.Join(meetings, ",") + `]}`, "Idempotency-Key", key
	}
	id := fmt.Sprintf(`"planId":"%s",`, w.id(draft))
	on := func(teaching, day string) string { return fmt.Sprintf(`{"teachingId":"%s","day":"%s"}`, teaching, day) }
	w.refused(w.call(set(w.maths, id, "m0", on(taught[0], "2027-02-08"), on(inB, "2027-02-08"))), 422, "learning-class-invalid")
	w.refused(w.call(set(w.home, id, "m1", on(taught[1], "2027-02-08"))), 422, "learning-class-invalid")
	for range 2 {
		w.must(w.call(set(w.maths, id, "m2", on(taught[0], "2027-02-08"), on(taught[0], "2027-02-10"))), 204)
	}
	w.must(w.call(set(w.home, id, "m3", on(inB, "2027-02-09"))), 204)
	seen := func(who string) int {
		return len(rows(w.must(w.call(who, "GET", "/learning/schedule?from=2027-02-08&to=2027-02-14", ""), 200), "items"))
	}
	if a, b, c := seen(w.maths), seen(w.home), seen(w.head); a != 2 || b != 1 || c != 3 {
		t.Errorf("planned meetings: teacher %d, colleague %d, principal %d, want 2, 1, 3", a, b, c)
	}
	w.must(w.call(set(w.maths, "", "m4", on(taught[0], "2027-02-10"))), 204)
	if n := seen(w.maths); n != 1 {
		t.Errorf("a cleared meeting leaves %d", n)
	}
	w.refused(w.call(w.maths, "GET", "/learning/schedule?from=2027-02-01&to=2027-03-20", ""), 422, "validation-failed")

	// An archived plan leaves the list, not the meetings that used it.
	w.must(w.call(w.maths, "PUT", one, strings.Replace(share, `"archived":false`, `"archived":true`, 1), "If-Match", `"2"`), 200)
	if n := len(rows(w.must(w.call(w.maths, "GET", "/learning/plans", ""), 200), "items")); n != 0 || seen(w.maths) != 1 {
		t.Errorf("after archiving: %d listed, %d meetings", n, seen(w.maths))
	}
}

// From an assignment for two classes to one assessment in the grade book.
func TestAssignment(t *testing.T) {
	t.Parallel()
	w := newClassWorkWorld(t)
	maths := w.subject("MTK", "Matematika", "score", 1)
	taught := w.teach(0, [2]string{maths, "maths"})
	form := func(title, due string, scored bool, classes string) string {
		text := fmt.Sprintf(`{"title":"%s","topic":"menjumlahkan pecahan","instructions":"Halaman 12","givenOn":"2027-02-08","dueOn":"%s","scored":%t`, title, due, scored)
		if classes == "" {
			return text + "}"
		}
		return text + fmt.Sprintf(`,"semesterId":"%s","teachingIds":[%s]}`, w.semester, classes)
	}
	mine := `"` + taught[0] + `"`
	w.refused(w.call(w.home, "POST", "/learning/assignments", form("PR 1", "2027-02-10", true, mine), "Idempotency-Key", "x"), 422, "learning-class-invalid")
	w.refused(w.call(w.maths, "POST", "/learning/assignments", form("PR 1", "2027-02-07", true, mine), "Idempotency-Key", "x"), 422, "validation-failed")
	given := rows(w.must(w.call(w.maths, "POST", "/learning/assignments", form("PR 1", "2027-02-10", true, mine), "Idempotency-Key", "a"), 201), "items")
	retry := rows(w.must(w.call(w.maths, "POST", "/learning/assignments", form("PR 1", "2027-02-10", true, mine), "Idempotency-Key", "a"), 201), "items")
	if len(given) != 1 || len(retry) != 1 || given[0]["id"] != retry[0]["id"] {
		t.Fatalf("given = %v, retry = %v", given, retry)
	}
	w.refused(w.call(w.maths, "POST", "/learning/assignments", form("PR 2", "2027-02-10", true, mine), "Idempotency-Key", "a"), 422, "idempotency-key-reused")

	one := "/learning/assignments/" + given[0]["id"].(string)
	w.refused(w.call(w.home, "GET", one, ""), 404, "not-found")
	if rec := w.call(w.operator, "GET", one, ""); rec.Code != 403 {
		t.Errorf("the office reads work: %d", rec.Code)
	}
	if n := len(rows(w.must(w.call(w.head, "GET", "/learning/assignments?semesterId="+w.semester, ""), 200), "items")); n != 1 {
		t.Errorf("the principal reads %d assignments", n)
	}

	pupil := func(name, rest string) string { return fmt.Sprintf(`{"studentId":"%s"%s}`, w.students[name], rest) }
	save := func(who, version string, items ...string) (string, string, string, string, string, string) {
		return who, "PATCH", one + "/work", `{"items":[` + strings.Join(items, ",") + `]}`, "If-Match", version
	}
	w.refused(w.call(save(w.maths, `"1"`, pupil("a1", `,"score":80`))), 422, "validation-failed")
	w.refused(w.call(save(w.maths, `"1"`, pupil("a1", `,"state":"excused","score":80`))), 422, "validation-failed")
	w.refused(w.call(save(w.head, `"1"`, pupil("a1", `,"state":"late"`))), 403, "forbidden")
	w.refused(w.call(save(w.home, `"1"`, pupil("a1", `,"state":"late"`))), 404, "not-found")
	out := w.must(w.call(save(w.maths, `"1"`, pupil("a1", `,"state":"handed_in"`), pupil("a2", `,"state":"late","score":70`))), 200)
	if out["handedIn"] != float64(2) || out["unscored"] != float64(1) {
		t.Errorf("counts = %v handed in, %v unscored", out["handedIn"], out["unscored"])
	}
	w.refused(w.call(save(w.maths, `"1"`, pupil("a1", ``))), 412, "version-conflict")
	w.refused(w.call(w.maths, "POST", one+"/discard", "", "If-Match", `"2"`), 409, "learning-has-work")
	w.refused(w.call(w.maths, "PUT", one, form("PR 1", "2027-02-10", false, ""), "If-Match", `"2"`), 409, "learning-has-work")
	send := `{"kind":"topic","weight":2}`
	w.refused(w.call(w.maths, "POST", one+"/send", send, "If-Match", `"2"`), 422, "learning-incomplete")
	w.must(w.call(save(w.maths, `"2"`, pupil("a1", `,"state":"handed_in","score":90`), pupil("desk", `,"state":"missing"`))), 200)

	// The grade book takes the scores once, however often they are sent; work that never came in stays without a score.
	sent := w.must(w.call(w.maths, "POST", one+"/send", send, "If-Match", `"3"`), 200)
	if a := sent["assignment"].(map[string]any); sent["taken"] != float64(2) || a["sentCurrent"] != true {
		t.Errorf("sent = %v, current = %v", sent["taken"], a["sentCurrent"])
	}
	changed := w.must(w.call(w.maths, "PUT", one, form("PR pecahan", "2027-02-11", true, ""), "If-Match", `"4"`), 200)
	if changed["sentCurrent"] != false {
		t.Error("a new title still counts as sent")
	}
	w.must(w.call(w.maths, "POST", one+"/send", `{"kind":"semester","weight":1}`, "If-Match", `"5"`), 200)
	book := w.must(w.call(w.maths, "GET", w.book(taught[0]), ""), 200)
	if plan := rows(book, "plan"); len(plan) != 1 || plan[0]["title"] != "PR pecahan" || plan[0]["kind"] != "topic" || plan[0]["weight"] != float64(2) {
		t.Errorf("sending twice left %v", plan)
	}
	for _, p := range rows(book, "items") {
		if p["studentId"] == w.students["desk"].String() && len(rows(p, "scores")) != 0 {
			t.Errorf("a pupil without work got %v", p["scores"])
		}
	}

	// Collected only: no score, nothing to send, and it can be taken back while nothing is recorded.
	only := rows(w.must(w.call(w.maths, "POST", "/learning/assignments", form("Proyek", "2027-02-12", false, mine), "Idempotency-Key", "b"), 201), "items")[0]["id"].(string)
	w.refused(w.call(w.maths, "PATCH", "/learning/assignments/"+only+"/work", `{"items":[`+pupil("a1", `,"state":"handed_in","score":80`)+`]}`, "If-Match", `"1"`), 422, "learning-unscored")
	w.refused(w.call(w.maths, "POST", "/learning/assignments/"+only+"/send", send, "If-Match", `"1"`), 422, "learning-unscored")
	w.must(w.call(w.maths, "POST", "/learning/assignments/"+only+"/discard", "", "If-Match", `"1"`), 204)

	if n := w.count(`SELECT count(*) FROM audit.entry WHERE changes::text ~ 'ecahan|Halaman'`); n != 0 {
		t.Errorf("the audit log keeps %d texts", n)
	}
	if strings.Contains(w.logs.String(), "ecahan") {
		t.Error("a text reached the log")
	}
}

func TestClassWorkStaysOffAndApart(t *testing.T) {
	t.Parallel()
	w := newReportWorld(t, "learning")
	w.refused(w.call(w.maths, "GET", "/learning/plans", ""), 403, "learning-off")

	// A row of another unit is neither read nor written, whatever the query says.
	other := value.NewID()
	add := `INSERT INTO learning.plan(id,unit_id,author_id,subject_id,grade,title,meetings,submission_key,created_at) VALUES ($1,$2,$1,$1,'7','x',1,'k',now())`
	w.exec(add, value.NewID(), other)
	tx, err := w.app().Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(t.Context()) }()
	if _, err := tx.Exec(t.Context(), `SELECT set_config('app.unit_id',$1,true)`, w.unit.String()); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := tx.QueryRow(t.Context(), `SELECT count(*) FROM learning.plan`).Scan(&n); err != nil || n != 0 {
		t.Errorf("another unit's plans: %d, %v", n, err)
	}
	if _, err := tx.Exec(t.Context(), add, value.NewID(), other); err == nil {
		t.Error("a plan was written into another unit")
	}
}
