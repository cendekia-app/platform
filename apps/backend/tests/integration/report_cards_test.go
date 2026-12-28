//go:build integration

package integration

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// reportWorld is the savings school with a principal and a subject teacher, on Friday 12 February 2027. 7A has three
// pupils and homeroom_a; 7B has one.
type reportWorld struct {
	*savingsWorld
	operator, head, home, maths string
	year, semester, classA      string
}

func newReportWorld(t *testing.T, also ...string) reportWorld {
	t.Helper()
	w := reportWorld{savingsWorld: savingsWorldOn(t, nil, append(also, "academic", "grading", "attendance")...)}
	w.operator, w.head, w.home, w.classA = w.subjects["operator"], w.principal("kepala"), w.subjects["homeroom_a"], w.classes["homeroom_a"].String()
	w.maths = w.member("maths", "teacher")
	if err := w.db.Owner.QueryRow(t.Context(), `SELECT s.id::text,s.school_year_id::text FROM roster.semester s WHERE unit_id=$1 AND number=2`, w.unit).Scan(&w.semester, &w.year); err != nil {
		t.Fatal(err)
	}
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('grading.report_cards',$1,true),('roster.rollover',$1,true)`, w.unit)
	return w
}

// member adds a teacher with a sign-in account and a role.
func (w reportWorld) member(name, role string) string {
	w.t.Helper()
	staff := w.id(w.must(w.call(w.subjects["operator"], "POST", "/people/staff", fmt.Sprintf(`{"fullName":"Guru %s","gender":"male","assignment":{"position":"teacher","startsOn":"2026-07-13"}}`, name)), 201))
	account := value.NewID()
	w.exec(`INSERT INTO auth.account(id,clerk_user_id,kind,staff_id,foundation_id) SELECT $1,$2,'staff',$3,foundation_id FROM auth.account WHERE id=$4`, account, account.String(), staff, w.subjects["treasurer"])
	w.exec(`INSERT INTO access.membership(unit_id,account_id,foundation_id,read_only) SELECT $1,$2,foundation_id,false FROM auth.account WHERE id=$2`, w.unit, account)
	w.exec(`INSERT INTO access.membership_role(unit_id,account_id,role) VALUES ($1,$2,$3)`, w.unit, account, role)
	w.staff[name] = staff
	return account.String()
}

func (w reportWorld) refused(rec *httptest.ResponseRecorder, status int, kind string) {
	w.t.Helper()
	if rec.Code != status || !strings.Contains(rec.Body.String(), "/problems/"+kind+`"`) {
		w.t.Errorf("%s: %d %s, want %d %s", w.last, rec.Code, rec.Body, status, kind)
	}
}

func (w reportWorld) app() *pgxpool.Pool {
	w.t.Helper()
	pool, err := pgxpool.New(w.t.Context(), w.db.AppURL)
	if err != nil {
		w.t.Fatal(err)
	}
	w.t.Cleanup(pool.Close)
	return pool
}

func rows(out map[string]any, key string) []map[string]any {
	list, _ := out[key].([]any)
	all := make([]map[string]any, len(list))
	for i, x := range list {
		all[i], _ = x.(map[string]any)
	}
	return all
}

// subject adds a subject and returns its ID.
func (w reportWorld) subject(code, name, reporting string, position int) string {
	w.t.Helper()
	return w.id(w.must(w.call(w.operator, "POST", "/academic/subjects", fmt.Sprintf(`{"code":"%s","name":"%s","category":"general","reporting":"%s","position":%d}`, code, name, reporting, position)), 201)).String()
}

// teach saves who teaches 7A and returns the teaching IDs in report order.
func (w reportWorld) teach(version int, posts ...[2]string) []string {
	w.t.Helper()
	items := make([]string, len(posts))
	for i, p := range posts {
		items[i] = fmt.Sprintf(`{"subjectId":"%s","staffId":"%s"}`, p[0], w.staff[p[1]])
	}
	out := w.must(w.call(w.operator, "PUT", "/academic/classes/"+w.classA+"/teaching", fmt.Sprintf(`{"schoolYearId":"%s","items":[%s]}`, w.year, strings.Join(items, ",")), "If-Match", fmt.Sprintf(`"%d"`, version)), 200)
	ids := make([]string, 0, len(posts))
	for _, r := range rows(out, "items") {
		ids = append(ids, r["id"].(string))
	}
	return ids
}

func (w reportWorld) book(teaching string) string {
	return "/grading/gradebooks/" + teaching + "/" + w.semester
}
func (w reportWorld) report() string { return "/grading/class-reports/" + w.classA + "/" + w.semester }

// write sends a change at the version the record has now.
func (w reportWorld) write(who, method, path, action, body string) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.call(who, method, path+action, body, "If-Match", match(w.must(w.call(who, "GET", path, ""), 200)))
}

const plan = `{"method":"average","passing":75,"assessments":[{"title":"Tugas 1","topic":"menghitung luas segitiga","kind":"topic","weight":40},{"title":"Tugas 2","topic":"menyusun persamaan","kind":"topic","weight":60}]}`

// scored gives a subject two assessments and every pupil of 7A both scores.
func (w reportWorld) scored(who, teaching string) []string {
	w.t.Helper()
	out := w.must(w.write(who, "PUT", w.book(teaching), "/plan", plan), 200)
	ids, scores := make([]string, 0, 2), make([]string, 0, 6)
	for _, a := range rows(out, "plan") {
		ids = append(ids, a["id"].(string))
	}
	for i, p := range []string{"a1", "a2", "desk"} {
		for n, id := range ids {
			scores = append(scores, fmt.Sprintf(`{"studentId":"%s","assessmentId":"%s","score":%d}`, w.students[p], id, 90-20*n-i))
		}
	}
	w.must(w.write(who, "PATCH", w.book(teaching), "/scores", `{"scores":[`+strings.Join(scores, ",")+`],"descriptions":[]}`), 200)
	return ids
}

func (w reportWorld) entries(note string) string {
	items := make([]string, 0, 3)
	for _, p := range []string{"a1", "a2", "desk"} {
		activities := `[{"name":"Pramuka","remark":"Aktif"}]`
		if p == "desk" {
			activities = "[]" // most pupils have none
		}
		items = append(items, fmt.Sprintf(`{"studentId":"%s","sick":1,"excused":0,"unexcused":0,"note":"%s","cocurricular":"","activities":%s,"height":152.5}`, w.students[p], note, activities))
	}
	return `{"items":[` + strings.Join(items, ",") + `]}`
}

func TestReportCardsAreOffByDefault(t *testing.T) {
	t.Parallel()
	w := reportWorld{savingsWorld: savingsWorldOn(t, nil, "academic", "grading")}
	w.refused(w.call(w.subjects["operator"], "GET", "/academic/subjects", ""), 403, "grading-off")
	w.refused(w.call(w.subjects["homeroom_a"], "GET", "/grading/gradebooks?semesterId="+value.NewID().String(), ""), 403, "grading-off")
}

// AC-001: the national list once, one teacher per subject, and scores that come back with a subject.
func TestSubjectsAndTeaching(t *testing.T) {
	t.Parallel()
	w := newReportWorld(t)
	first := rows(w.must(w.call(w.operator, "POST", "/academic/subjects/preset", ""), 200), "items")
	again := rows(w.must(w.call(w.operator, "POST", "/academic/subjects/preset", ""), 200), "items")
	if len(first) == 0 || len(again) != len(first) {
		t.Errorf("preset added %d and then %d", len(first), len(again))
	}
	w.refused(w.call(w.operator, "POST", "/academic/subjects", fmt.Sprintf(`{"code":"%s","name":"Kembar","category":"general","reporting":"score","position":1}`, first[0]["code"])), 409, "subject-taken")
	maths, art := w.subject("X-1", "Aljabar", "score", 1), w.subject("X-2", "Batik", "score", 2)
	ids := w.teach(0, [2]string{maths, "maths"}, [2]string{art, "homeroom_a"})
	w.scored(w.maths, ids[0])
	if got := w.teach(1, [2]string{art, "homeroom_a"}); len(got) != 1 || got[0] != ids[1] {
		t.Errorf("after leaving out a subject: %v", got)
	}
	w.refused(w.call(w.maths, "GET", w.book(ids[0]), ""), 404, "not-found")
	if back := w.teach(2, [2]string{maths, "maths"}, [2]string{art, "homeroom_a"}); back[0] != ids[0] {
		t.Errorf("the subject came back as %s, want %s", back[0], ids[0])
	}
	if b := w.must(w.call(w.maths, "GET", w.book(ids[0]), ""), 200); b["complete"] != float64(3) {
		t.Errorf("scores after coming back: %v", b["complete"])
	}
	w.refused(w.call(w.operator, "PUT", "/academic/classes/"+w.classA+"/teaching", fmt.Sprintf(`{"schoolYearId":"%s","items":[]}`, w.year), "If-Match", `"0"`), 412, "version-conflict")
}

// AC-002 to AC-004 and AC-007: who sees a subject, what counts and when it locks.
func TestScoresFollowTheTeacher(t *testing.T) {
	t.Parallel()
	w := newReportWorld(t)
	ids := w.teach(0, [2]string{w.subject("MTK", "Matematika", "score", 1), "maths"}, [2]string{w.subject("SENI", "Seni", "narrative", 2), "homeroom_a"})
	maths, art := w.book(ids[0]), w.book(ids[1])
	other := w.member("lain", "teacher")
	w.refused(w.call(other, "GET", maths, ""), 404, "not-found")
	w.refused(w.call(w.subjects["homeroom_b"], "GET", maths, ""), 404, "not-found")
	w.refused(w.call(w.maths, "GET", art, ""), 404, "not-found")
	w.refused(w.write(w.home, "PUT", maths, "/plan", plan), 404, "not-found")
	if own := rows(w.must(w.call(w.maths, "GET", "/grading/gradebooks?semesterId="+w.semester, ""), 200), "items"); len(own) != 1 || own[0]["teachingId"] != ids[0] {
		t.Errorf("a teacher lists %v", own)
	}
	class := "/grading/gradebooks?semesterId=" + w.semester + "&classGroupId=" + w.classA
	if n := len(rows(w.must(w.call(w.home, "GET", class, ""), 200), "items")); n != 2 {
		t.Errorf("a homeroom teacher lists %d subjects of the class", n)
	}
	if n := len(rows(w.must(w.call(w.maths, "GET", class, ""), 200), "items")); n != 1 {
		t.Errorf("a subject teacher lists %d subjects of the class", n)
	}
	if n := len(rows(w.must(w.call(other, "GET", class, ""), 200), "items")); n != 0 {
		t.Errorf("a teacher of nobody lists %d subjects", n)
	}

	assessed := w.scored(w.maths, ids[0])
	score := func(pupil, assessment, rest string) string {
		return fmt.Sprintf(`{"scores":[{"studentId":"%s","assessmentId":"%s"%s}],"descriptions":[]}`, w.students[pupil], assessment, rest)
	}
	pupil := func(out map[string]any, name string) map[string]any {
		for _, r := range rows(out, "items") {
			if r["studentId"] == w.students[name].String() {
				return r
			}
		}
		t.Fatalf("no %s", name)
		return nil
	}
	w.refused(w.write(w.maths, "PATCH", maths, "/scores", score("b1", assessed[0], `,"score":50`)), 404, "not-found")
	w.refused(w.write(w.maths, "PATCH", maths, "/scores", score("a1", value.NewID().String(), `,"score":50`)), 404, "not-found")
	w.refused(w.write(w.maths, "PATCH", maths, "/scores", score("a1", assessed[0], `,"score":50,"excused":true`)), 422, "validation-failed")
	// 90 and 70 average 80; remedial work never lowers a score, and an excused assessment does not count.
	got := pupil(w.must(w.write(w.maths, "PATCH", maths, "/scores", score("a1", assessed[1], `,"score":70,"remedial":60`)), 200), "a1")
	if got["finalScore"] != float64(80) || !strings.Contains(fmt.Sprint(got["composedDescription"]), "menghitung luas segitiga") {
		t.Errorf("after remedial work: %v", got)
	}
	if got = pupil(w.must(w.write(w.maths, "PATCH", maths, "/scores", score("a1", assessed[1], `,"excused":true`)), 200), "a1"); got["finalScore"] != float64(90) || got["complete"] != true {
		t.Errorf("after excusing: %v", got)
	}
	w.must(w.write(w.maths, "PATCH", maths, "/scores", score("a1", assessed[1], "")), 200)
	w.refused(w.write(w.maths, "POST", maths, "/submit", ""), 422, "gradebook-incomplete")
	w.refused(w.call(w.maths, "PATCH", maths+"/scores", score("a1", assessed[1], `,"score":70`), "If-Match", `"1"`), 412, "version-conflict")
	w.must(w.write(w.maths, "PATCH", maths, "/scores", score("a1", assessed[1], `,"score":70`)), 200)

	w.refused(w.write(w.home, "POST", maths, "/return", `{"reason":"Belum dikirim"}`), 409, "gradebook-not-handed-in")
	w.must(w.write(w.maths, "POST", maths, "/submit", ""), 200)
	w.refused(w.write(w.maths, "PATCH", maths, "/scores", score("a1", assessed[1], `,"score":71`)), 409, "gradebook-locked")
	if rec := w.write(w.maths, "POST", maths, "/return", `{"reason":"Saya buka sendiri"}`); rec.Code != 403 {
		t.Errorf("a teacher opened a submitted subject: %d", rec.Code)
	}
	if w.must(w.call(w.home, "GET", maths, ""), 200)["canReturn"] != true || w.must(w.call(w.maths, "GET", maths, ""), 200)["canReturn"] != false {
		t.Error("only the homeroom teacher may return the subject")
	}
	back := w.must(w.write(w.home, "POST", maths, "/return", `{"reason":"Nilai a1 tertukar"}`), 200)
	if back["status"] != "open" || back["returnReason"] != "Nilai a1 tertukar" {
		t.Errorf("after a return: %v", back["status"])
	}

	// A narrative has words and no scores.
	w.refused(w.write(w.home, "PUT", art, "/plan", plan), 422, "validation-failed")
	w.refused(w.write(w.home, "POST", art, "/submit", ""), 422, "gradebook-incomplete")
}

// Two saves from the same version: one wins and the other hears about it.
func TestScoresSavedTwiceAtOnce(t *testing.T) {
	t.Parallel()
	w := newReportWorld(t)
	ids := w.teach(0, [2]string{w.subject("MTK", "Matematika", "score", 1), "maths"})
	version := match(w.must(w.call(w.maths, "GET", w.book(ids[0]), ""), 200))
	codes := make([]int, 4)
	var wait sync.WaitGroup
	for i := range codes {
		wait.Go(func() {
			own := *w.savingsWorld
			codes[i] = own.call(w.maths, "PUT", w.book(ids[0])+"/plan", plan, "If-Match", version).Code
		})
	}
	wait.Wait()
	won := 0
	for _, c := range codes {
		if c == 200 {
			won++
		} else if c != 412 {
			t.Errorf("status %d", c)
		}
	}
	if won != 1 || w.count(`SELECT count(*) FROM grading.assessment WHERE unit_id=$1`, w.unit) != 2 {
		t.Errorf("%d saves won", won)
	}
}

// AC-005, AC-006 and AC-008: from handed-in subjects to issued cards that never change.
func TestReportCardsAreIssuedOnce(t *testing.T) {
	t.Parallel()
	w := newReportWorld(t)
	ids := w.teach(0, [2]string{w.subject("MTK", "Matematika", "score", 1), "maths"}, [2]string{w.subject("SENI", "Seni", "narrative", 2), "homeroom_a"})
	maths, art, report := w.book(ids[0]), w.book(ids[1]), w.report()
	assessed := w.scored(w.maths, ids[0])
	w.must(w.write(w.maths, "POST", maths, "/submit", ""), 200)
	w.refused(w.call(w.subjects["homeroom_b"], "GET", report, ""), 404, "not-found")
	if rec := w.call(w.maths, "GET", report, ""); rec.Code != 403 {
		t.Errorf("a subject teacher read the class report: %d", rec.Code)
	}
	w.must(w.write(w.home, "PATCH", report, "", w.entries("Rajin membaca")), 200)
	w.refused(w.write(w.home, "POST", report, "/submit", ""), 422, "report-incomplete")
	words := make([]string, 0, 3)
	for _, p := range []string{"a1", "a2", "desk"} {
		words = append(words, fmt.Sprintf(`{"studentId":"%s","description":"Berani mencoba warna baru."}`, w.students[p]))
	}
	w.must(w.write(w.home, "PATCH", art, "/scores", `{"scores":[],"descriptions":[`+strings.Join(words, ",")+`]}`), 200)
	w.must(w.write(w.home, "POST", art, "/submit", ""), 200)
	w.refused(w.write(w.head, "POST", report, "/publish", ""), 409, "report-state")
	drafts := rows(w.must(w.call(w.home, "GET", report+"/cards", ""), 200), "items")
	for _, c := range drafts {
		if _, list := c["content"].(map[string]any)["activities"].([]any); !list {
			t.Fatalf("a pupil without activities needs an empty list: %v", c["content"])
		}
	}
	if len(drafts) != 3 || drafts[0]["revision"] != float64(0) || drafts[0]["issuedOn"] != nil {
		t.Errorf("drafts: %v", drafts)
	}
	w.must(w.write(w.home, "POST", report, "/submit", ""), 200)
	w.refused(w.write(w.home, "PATCH", report, "", w.entries("Terlambat")), 409, "report-locked")
	w.refused(w.write(w.home, "POST", maths, "/return", `{"reason":"Sudah di kepala"}`), 409, "report-locked")
	if rec := w.write(w.home, "POST", report, "/publish", ""); rec.Code != 403 {
		t.Errorf("a homeroom teacher published: %d", rec.Code)
	}
	w.must(w.write(w.head, "POST", report, "/publish", ""), 200)
	cards := func() []map[string]any {
		return rows(w.must(w.call(w.home, "GET", report+"/cards", ""), 200), "items")
	}
	first := cards()
	content := first[0]["content"].(map[string]any)
	if len(first) != 3 || first[0]["revision"] != float64(1) || first[0]["issuedOn"] != "2027-02-12" || content["height"] != 152.5 || content["phase"] != "Fondasi" || len(rows(content, "subjects")) != 2 {
		t.Errorf("issued: %v", first[0])
	}

	// Reopening for one pupil issues one next revision.
	w.must(w.write(w.head, "POST", report, "/return", `{"reason":"Nilai a1 salah"}`), 200)
	w.must(w.write(w.home, "POST", maths, "/return", `{"reason":"Nilai a1 salah"}`), 200)
	w.must(w.write(w.maths, "PATCH", maths, "/scores", fmt.Sprintf(`{"scores":[{"studentId":"%s","assessmentId":"%s","score":100}],"descriptions":[]}`, w.students["a1"], assessed[0])), 200)
	w.must(w.write(w.maths, "POST", maths, "/submit", ""), 200)
	w.must(w.write(w.home, "POST", report, "/submit", ""), 200)
	w.must(w.write(w.head, "POST", report, "/publish", ""), 200)
	for _, c := range cards() {
		want := float64(1)
		if c["studentId"] == w.students["a1"].String() {
			want = 2
		}
		if c["revision"] != want {
			t.Errorf("revision %v, want %v", c["revision"], want)
		}
	}
	if n := w.count(`SELECT count(*) FROM grading.report_card WHERE unit_id=$1`, w.unit); n != 4 {
		t.Errorf("%d cards stored, want 4", n)
	}
	one := rows(w.must(w.call(w.home, "GET", "/grading/report-cards?studentId="+w.students["a1"].String(), ""), 200), "items")
	if len(one) != 1 || one[0]["revision"] != float64(2) {
		t.Errorf("cards of a pupil: %v", one)
	}
	all := rows(w.must(w.call(w.home, "GET", "/grading/report-cards?studentId="+w.students["a1"].String()+"&semesterId="+fmt.Sprint(one[0]["semesterId"]), ""), 200), "items")
	if len(all) != 2 || all[0]["revision"] != float64(2) || all[1]["revision"] != float64(1) || all[1]["issuedOn"] != "2027-02-12" {
		t.Errorf("the replaced card stays readable: %v", all)
	}
	w.refused(w.call(w.home, "GET", "/grading/report-cards?studentId="+w.students["b1"].String(), ""), 404, "not-found")

	app := w.app()
	for _, sql := range []string{`UPDATE grading.report_card SET revision=9`, `DELETE FROM grading.report_card`} {
		if _, err := app.Exec(t.Context(), sql); err == nil || !strings.Contains(err.Error(), "permission denied") {
			t.Errorf("%s: %v", sql, err)
		}
	}
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE unit_id=$1 AND action LIKE 'grading.%' AND (changes::text LIKE '%Rajin%' OR changes::text LIKE '%Siswa%' OR changes::text LIKE '%segitiga%' OR changes::text LIKE '%salah%' OR changes::text LIKE '%REDACTED%' OR changes::text LIKE '%redacted%')`, w.unit); n != 0 {
		t.Errorf("%d audit entries hold more than counts and states", n)
	}
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE unit_id=$1 AND action='grading.report_card.publish'`, w.unit); n != 2 {
		t.Errorf("%d publishings audited", n)
	}
	if strings.Contains(w.logs.String(), "Rajin") || strings.Contains(w.logs.String(), "Siswa a1") {
		t.Error("a name or note reached the logs")
	}
}

// FR-010: what changed in the class after it was handed in never reaches a family unseen.
func TestReportCardsWaitForWhatCameLater(t *testing.T) {
	t.Parallel()
	w := newReportWorld(t)
	one := [2]string{w.subject("MTK", "Matematika", "score", 1), "maths"}
	ids := w.teach(0, one)
	report := w.report()
	w.scored(w.maths, ids[0])
	w.must(w.write(w.maths, "POST", w.book(ids[0]), "/submit", ""), 200)
	w.must(w.write(w.home, "PATCH", report, "", w.entries("Rajin membaca")), 200)
	w.must(w.write(w.home, "POST", report, "/submit", ""), 200)
	w.teach(1, one, [2]string{w.subject("IPA", "Ilmu Pengetahuan Alam", "score", 2), "maths"})
	w.refused(w.write(w.head, "POST", report, "/publish", ""), 422, "report-incomplete")
	if n := w.count(`SELECT count(*) FROM grading.report_card WHERE unit_id=$1`, w.unit); n != 0 {
		t.Errorf("%d cards issued without a subject", n)
	}
	w.must(w.write(w.head, "POST", report, "/return", `{"reason":"Nilai IPA belum masuk"}`), 200)
}

// Another unit sees nothing, whatever the policy forgets to say in a query.
func TestReportCardIsolation(t *testing.T) {
	t.Parallel()
	w := newReportWorld(t)
	ids := w.teach(0, [2]string{w.subject("MTK", "Matematika", "score", 1), "maths"})
	w.scored(w.maths, ids[0])
	w.must(w.write(w.home, "PATCH", w.report(), "", w.entries("Rajin")), 200)
	app := w.app()
	for _, table := range []string{"academic.subject", "academic.class_plan", "academic.teaching", "grading.gradebook", "grading.assessment", "grading.score", "grading.class_report", "grading.pupil_report"} {
		if n := w.count(`SELECT count(*) FROM `+table+` WHERE unit_id=$1`, w.unit); n == 0 {
			t.Errorf("%s has no row to hide", table)
		}
		var seen int
		tx, err := app.Begin(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if _, err = tx.Exec(t.Context(), `SELECT set_config('app.unit_id',$1,true)`, value.NewID().String()); err == nil {
			err = tx.QueryRow(t.Context(), `SELECT count(*) FROM `+table).Scan(&seen)
		}
		_ = tx.Rollback(t.Context())
		if err != nil || seen != 0 {
			t.Errorf("%s: another unit sees %d rows, %v", table, seen, err)
		}
	}
}

// AC-008: closing the year warns about pupils who got no report card, and only in a unit that keeps scores.
func TestYearClosingWarnsAboutReports(t *testing.T) {
	t.Parallel()
	w := newReportWorld(t)
	plan := w.must(w.call(w.operator, "POST", "/roster/year-rollovers", fmt.Sprintf(`{"sourceYearId":"%s"}`, w.year)), 201)
	path := "/roster/year-rollovers/" + w.id(plan).String()
	w.must(w.write(w.operator, "POST", path, "/decisions", fmt.Sprintf(`{"sourceClassGroupId":"%s","outcome":"graduate","decisionReference":"SK-1","graduatesOn":"2027-02-12"}`, w.classA)), 200)
	missing := func() any {
		for _, c := range rows(w.must(w.call(w.operator, "GET", path, ""), 200), "checks") {
			if c["code"] == "reports_unpublished" {
				return c["count"]
			}
		}
		return nil
	}
	if n := missing(); n != nil {
		t.Errorf("a unit without scores is warned about %v pupils", n)
	}
	ids := w.teach(0, [2]string{w.subject("MTK", "Matematika", "score", 1), "maths"})
	w.scored(w.maths, ids[0])
	if n := missing(); n != float64(3) {
		t.Errorf("warned about %v pupils, want 3", n)
	}
	w.must(w.write(w.maths, "POST", w.book(ids[0]), "/submit", ""), 200)
	w.must(w.write(w.home, "PATCH", w.report(), "", w.entries("")), 200)
	w.must(w.write(w.home, "POST", w.report(), "/submit", ""), 200)
	w.must(w.write(w.head, "POST", w.report(), "/publish", ""), 200)
	if n := missing(); n != nil {
		t.Errorf("after publishing, warned about %v pupils", n)
	}
}
