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

const childRubrics = "/grading/family/rubric-results"

// rubric is two criteria of two levels each; most is the sum of the second levels.
func rubric(title string, first, second int) string {
	level := func(name string, points int) string {
		return fmt.Sprintf(`{"name":"%s","description":"","points":%d}`, name, points)
	}
	return fmt.Sprintf(`{"title":"%s","criteria":[{"name":"Isi","levels":[%s,%s]},{"name":"Kerapian","levels":[%s,%s]}]}`,
		title, level("Cukup", first/2), level("Baik", first), level("Cukup", second/2), level("Baik", second))
}

// AC-001 to AC-006 of spec 0096: one rubric through the grade book, an assignment and an essay, and what a family reads.
func TestScoreRubrics(t *testing.T) {
	t.Parallel()
	w := newScreenWorld(t)
	must := w.must
	unit := []string{tenancy.Header, w.unit.String()}
	// call is a request of a staff member at a version.
	call := func(who, method, path, body string, version any) map[string]any {
		t.Helper()
		status := 200
		if method == "POST" && path == "/grading/rubrics" {
			status = 201
		}
		return must(w.as(who, method, path, body, append(unit, "If-Match", fmt.Sprintf(`"%v"`, version), "Idempotency-Key", value.NewID().String())...), status)
	}
	try := func(who, method, path, body string, version any, status int, kind string) {
		t.Helper()
		wantProblem(t, w.as(who, method, path, body, append(unit, "If-Match", fmt.Sprintf(`"%v"`, version), "Idempotency-Key", value.NewID().String())...), status, kind)
	}
	teacher, colleague := w.maths, w.subjects["homeroom_a"]
	pupil := func(out map[string]any, name string) map[string]any {
		for _, p := range rows(out, "items") {
			if p["studentId"] == w.students[name].String() {
				return p
			}
		}
		t.Fatalf("no pupil %s in %v", name, out)
		return nil
	}

	// A rubric is written once; a colleague reads and copies it but cannot change it.
	try(teacher, "POST", "/grading/rubrics", rubric("Terlalu tinggi", 80, 30), 0, 422, "validation-failed")
	try(teacher, "POST", "/grading/rubrics", `{"title":"Satu tingkat","criteria":[{"name":"Isi","levels":[{"name":"Baik","description":"","points":100}]}]}`, 0, 422, "validation-failed")
	project := call(teacher, "POST", "/grading/rubrics", rubric("Proyek", 60, 40), 0)
	if project["most"] != float64(100) || project["mine"] != true {
		t.Errorf("written %v", project)
	}
	projectAt := "/grading/rubrics/" + project["id"].(string)
	if seen := rows(call(colleague, "GET", "/grading/rubrics", "", 0), "items"); len(seen) != 1 || seen[0]["mine"] != false {
		t.Errorf("a colleague reads %v", seen)
	}
	edit := func(title string, retired bool) string {
		return strings.TrimSuffix(rubric(title, 60, 40), "}") + fmt.Sprintf(`,"retired":%t}`, retired)
	}
	try(colleague, "PATCH", projectAt, edit("Milik saya", false), 1, 404, "not-found")
	copied := call(colleague, "POST", "/grading/rubrics", rubric("Salinan Proyek", 60, 40), 0)["id"].(string)
	short := call(teacher, "POST", "/grading/rubrics", rubric("Esai", 1, 1), 0)["id"].(string)
	on := func(id string) string { return fmt.Sprintf(`{"rubricId":"%s"}`, id) }

	// The same key gives the first answer again, also after a change, and never takes another rubric.
	keyed := func(body string) *httptest.ResponseRecorder {
		return w.as(teacher, "POST", "/grading/rubrics", body, append(unit, "Idempotency-Key", "tulis-sekali")...)
	}
	first := must(keyed(rubric("Sekali", 60, 40)), 201)
	call(teacher, "PATCH", "/grading/rubrics/"+first["id"].(string), edit("Sudah diubah", true), 1)
	if again := must(keyed(rubric("Sekali", 60, 40)), 201); fmt.Sprint(again) != fmt.Sprint(first) {
		t.Errorf("a retry answers %v, first %v", again, first)
	}
	wantProblem(t, keyed(rubric("Lain", 60, 40)), 422, "idempotency-key-reused")

	// A column of the grade book: the score is the sum of the levels and no other number.
	book := "/grading/gradebooks/" + w.teaching + "/" + w.semester
	planned := call(teacher, "PUT", book+"/plan", `{"method":"average","passing":75,"assessments":[{"title":"Proyek taman","topic":"mengukur luas","kind":"topic","weight":1}]}`, 0)
	column := rows(planned, "plan")[0]["id"].(string)
	columnAt := book + "/assessments/" + column + "/rubric"
	try(teacher, "PUT", columnAt, on(short), 1, 422, "rubric-points")
	try(colleague, "PUT", columnAt, on(copied), 1, 404, "not-found")
	attached := call(teacher, "PUT", columnAt, on(project["id"].(string)), 1)
	if rows(attached, "plan")[0]["rubric"] == nil {
		t.Fatalf("no rubric on the column: %v", attached)
	}
	score := func(name, rest string) string {
		return fmt.Sprintf(`{"studentId":"%s","assessmentId":"%s"%s}`, w.students[name], column, rest)
	}
	scores := func(items ...string) string { return `{"scores":[` + strings.Join(items, ",") + `],"descriptions":[]}` }
	try(teacher, "PATCH", book+"/scores", scores(score("a1", `,"score":90`)), 2, 422, "validation-failed")
	try(teacher, "PATCH", book+"/scores", scores(score("a1", `,"levels":[1,2]`)), 2, 422, "validation-failed")
	try(teacher, "PATCH", book+"/scores", scores(score("a1", `,"levels":[1,1],"score":99`)), 2, 422, "validation-failed")
	marked := call(teacher, "PATCH", book+"/scores", scores(score("a1", `,"levels":[1,1]`), score("a2", `,"levels":[1,0]`), score("desk", `,"excused":true`)), 2)
	if pupil(marked, "a1")["finalScore"] != float64(100) || pupil(marked, "a2")["finalScore"] != float64(80) {
		t.Errorf("by hand 60+40 and 60+20; the book shows %v and %v", pupil(marked, "a1")["finalScore"], pupil(marked, "a2")["finalScore"])
	}
	again := call(teacher, "PATCH", book+"/scores", scores(score("a2", `,"score":80,"remedial":90`)), 3)
	if got := rows(pupil(again, "a2"), "scores")[0]; fmt.Sprint(got["levels"]) != "[1 0]" || got["score"] != float64(80) || got["remedial"] != float64(90) {
		t.Errorf("beside a remedial score the levels stay: %v", got)
	}

	// Changing and retiring the rubric leaves the column as it was scored.
	call(teacher, "PATCH", projectAt, strings.ReplaceAll(edit("Proyek baru", true), "Kerapian", "Kebersihan"), 1)
	read := call(teacher, "GET", book, "", 0)
	if wording := fmt.Sprint(rows(read, "plan")[0]["rubric"]); strings.Contains(wording, "Kebersihan") || !strings.Contains(wording, "Kerapian") {
		t.Errorf("the wording of given scores changed: %s", wording)
	}
	try(teacher, "PUT", columnAt, `{}`, 4, 409, "rubric-scored")
	try(teacher, "PUT", columnAt, on(copied), 4, 409, "rubric-scored")

	// The family reads the levels only once the report cards are published, and only its own child's.
	levels := func(user, name string) []map[string]any {
		t.Helper()
		return rows(must(w.child(user, name, "GET", childRubrics, ""), 200), "items")
	}
	if got := levels("ibu", "a1"); len(got) != 0 {
		t.Errorf("before publication the guardian reads %v", got)
	}
	call(teacher, "POST", book+"/submit", "", 4)
	report := "/grading/class-reports/" + w.classes["homeroom_a"].String() + "/" + w.semester
	head := w.principal("kepala")
	entries := make([]string, 0, 3)
	for _, name := range []string{"a1", "a2", "desk"} {
		entries = append(entries, fmt.Sprintf(`{"studentId":"%s","sick":0,"excused":0,"unexcused":0,"note":"","cocurricular":"","activities":[]}`, w.students[name]))
	}
	call(colleague, "PATCH", report, `{"items":[`+strings.Join(entries, ",")+`]}`, 0)
	call(colleague, "POST", report+"/submit", "", 1)
	if got := levels("ibu", "a1"); len(got) != 0 {
		t.Errorf("while the principal checks, the guardian reads %v", got)
	}
	call(head, "POST", report+"/publish", "", 2)
	for _, user := range []string{"ibu", "murid"} {
		got := levels(user, "a1")
		if len(got) != 1 || got[0]["title"] != "Proyek taman" || got[0]["subject"] != "Matematika" || rows(got[0], "criteria")[0]["level"] != "Baik" || rows(got[0], "criteria")[1]["criterion"] != "Kerapian" {
			t.Errorf("%s reads %v", user, got)
		}
	}
	if got := levels("teman", "a2"); len(got) != 1 || rows(got[0], "criteria")[1]["points"] != float64(20) {
		t.Errorf("the classmate reads %v", got)
	}
	if got := levels("lain", "b1"); len(got) != 0 {
		t.Errorf("another family reads %v", got)
	}

	// An assignment: levels become the score, the family reads them at once, and the grade book shows that number.
	given := must(w.sends("POST", "/learning/assignments", fmt.Sprintf(`{"title":"Poster","topic":"pecahan","instructions":"","givenOn":"2027-02-10","dueOn":"2027-02-12","scored":true,"semesterId":"%s","teachingIds":["%s"]}`, w.semester, w.teaching), 0), 201)
	work := "/learning/assignments/" + rows(given, "items")[0]["id"].(string)
	// The book was handed in above; a return opens it for the sent scores.
	call(head, "POST", report+"/return", `{"reason":"Tambah tugas poster"}`, 3)
	call(head, "POST", book+"/return", `{"reason":"Tambah tugas poster"}`, 5)
	try(teacher, "PUT", work+"/rubric", on(project["id"].(string)), 1, 409, "rubric-retired")
	call(teacher, "PUT", work+"/rubric", on(copied), 1)
	record := func(rest string) string {
		return fmt.Sprintf(`{"items":[{"studentId":"%s","state":"handed_in"%s},{"studentId":"%s","state":"missing"},{"studentId":"%s","state":"excused"}]}`, w.students["a1"], rest, w.students["a2"], w.students["desk"])
	}
	try(teacher, "PATCH", work+"/work", record(`,"score":75`), 2, 422, "validation-failed")
	saved := call(teacher, "PATCH", work+"/work", record(`,"levels":[1,0]`), 2)
	if pupil(saved, "a1")["score"] != float64(80) || saved["rubric"] == nil {
		t.Errorf("saved %v", saved)
	}
	try(teacher, "PUT", work+"/rubric", `{}`, 3, 409, "rubric-scored")
	for _, user := range []string{"ibu", "murid"} {
		task := rows(must(w.child(user, "a1", "GET", childTasks, ""), 200), "items")[0]
		if task["score"] != float64(80) || len(rows(task, "rubric")) != 2 || rows(task, "rubric")[1]["level"] != "Cukup" {
			t.Errorf("%s reads %v", user, task)
		}
	}
	call(teacher, "POST", work+"/send", `{"kind":"topic","weight":1}`, 3)
	read = call(teacher, "GET", book, "", 0)
	sent := rows(read, "plan")[1]
	if sent["sourced"] != true || pupil(read, "a1")["finalScore"] != float64(90) {
		t.Errorf("sent column %v, final %v, want 90 from 100 and 80", sent, pupil(read, "a1")["finalScore"])
	}
	try(teacher, "PUT", book+"/assessments/"+sent["id"].(string)+"/rubric", on(copied), read["version"], 409, "rubric-sourced")

	// An essay answer of an exam: the rubric is worth the points of the question.
	at, code := w.screenExam()
	mine, here := ownExam(at), newTab(t)
	room, _ := here.sheet(t, at, must(w.child("murid", "a1", "POST", mine+"/start", here.start(at, code, "")), 200))
	for _, q := range rows(room, "questions") {
		if q["kind"] == "essay" {
			item := q["id"].(string)
			must(w.child("murid", "a1", "PUT", mine+"/answers/"+item, here.answer(at, item, "Dua bagian sama besar")), 204)
		}
	}
	must(w.child("murid", "a1", "POST", mine+"/finish", here.finish(at)), 200)
	try(teacher, "PUT", at+"/items/3/rubric", on(copied), 1, 422, "rubric-points")
	try(teacher, "PUT", at+"/items/1/rubric", on(short), 1, 422, "validation-failed")
	sheet := call(teacher, "PUT", at+"/items/3/rubric", on(short), 1)
	if rows(sheet["paper"].(map[string]any), "items")[2]["rubric"] == nil {
		t.Fatalf("no rubric on the essay: %v", sheet["paper"])
	}
	essay := func(rest string) string {
		return fmt.Sprintf(`{"items":[{"studentId":"%s","absent":false,"answers":[{"number":3%s}]},{"studentId":"%s","absent":true,"answers":[]},{"studentId":"%s","absent":true,"answers":[]}]}`, w.students["a1"], rest, w.students["a2"], w.students["desk"])
	}
	try(teacher, "PATCH", at+"/answers", essay(`,"points":2`), 2, 422, "validation-failed")
	// Levels sent for a pupil who was away are not kept, so the rubric can still come off.
	call(teacher, "PATCH", at+"/answers", fmt.Sprintf(`{"items":[{"studentId":"%s","absent":true,"answers":[{"number":3,"levels":[1,0]}]}]}`, w.students["a2"]), 2)
	call(teacher, "PUT", at+"/items/3/rubric", `{}`, 3)
	call(teacher, "PUT", at+"/items/3/rubric", on(short), 4)
	done := call(teacher, "PATCH", at+"/answers", essay(`,"levels":[1,0]`), 5)
	var earned map[string]any
	for _, a := range rows(pupil(done, "a1"), "answers") {
		if a["number"] == float64(3) {
			earned = a
		}
	}
	// Half of 1 is 0 points, so levels [1,0] are 1 point by hand.
	if earned["points"] != float64(1) || fmt.Sprint(earned["levels"]) != "[1 0]" {
		t.Errorf("essay %v", earned)
	}
	try(teacher, "PUT", at+"/items/3/rubric", `{}`, 6, 409, "rubric-scored")
	exam := func() map[string]any {
		t.Helper()
		return rows(must(w.child("murid", "a1", "GET", studentExams, ""), 200), "items")[0]
	}
	if got := exam(); got["rubrics"] != nil || got["mark"] != nil {
		t.Errorf("before the marks are sent the pupil reads %v", got)
	}
	call(teacher, "POST", at+"/send", `{"title":"Ulangan 1","topic":"pecahan","kind":"topic","weight":1}`, 6)
	published := func() {
		t.Helper()
		got := rows(exam(), "rubrics")
		if len(got) != 1 || got[0]["label"] != "Soal 3" || rows(got[0], "criteria")[0]["level"] != "Baik" || rows(got[0], "criteria")[1]["level"] != "Cukup" {
			t.Errorf("the pupil reads %v", got)
		}
	}
	published()
	// A later change waits for the next sending.
	call(teacher, "PATCH", at+"/answers", essay(`,"levels":[1,1]`), 7)
	published()

	if n := w.count(`SELECT count(*) FROM audit.entry WHERE action IN ('grading.rubric.create','grading.rubric.update','grading.gradebook.rubric','learning.assignment.rubric','exam.sitting.rubric')`); n != 11 {
		t.Errorf("%d audit entries for rubrics, want 11", n)
	}
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE changes::text ~ 'Proyek|Kerapian|Baik'`); n != 0 {
		t.Errorf("the trail holds %d texts", n)
	}
}

// A pupil who left the class keeps the score that was given: the work cannot change how it is scored, and the class
// they left publishes nothing about them.
func TestRubricsOfAPupilWhoMoved(t *testing.T) {
	t.Parallel()
	w := newScreenWorld(t)
	unit := []string{tenancy.Header, w.unit.String()}
	ask := func(who, method, path, body string, version any) *httptest.ResponseRecorder {
		return w.as(who, method, path, body, append(unit, "If-Match", fmt.Sprintf(`"%v"`, version), "Idempotency-Key", value.NewID().String())...)
	}
	call := func(who, method, path, body string, version any) map[string]any {
		t.Helper()
		return w.must(ask(who, method, path, body, version), 200)
	}
	teacher, homeroom := w.maths, w.subjects["homeroom_a"]
	id := w.must(ask(teacher, "POST", "/grading/rubrics", rubric("Proyek", 60, 40), 0), 201)["id"].(string)
	on := fmt.Sprintf(`{"rubricId":"%s"}`, id)

	book := "/grading/gradebooks/" + w.teaching + "/" + w.semester
	column := func(title string) string {
		return fmt.Sprintf(`{"title":"%s","topic":"pecahan","kind":"topic","weight":1}`, title)
	}
	plan := rows(call(teacher, "PUT", book+"/plan", `{"method":"average","passing":75,"assessments":[`+column("Satu")+","+column("Dua")+","+column("Angka")+`]}`, 0), "plan")
	at := func(n int) string { return book + "/assessments/" + plan[n]["id"].(string) + "/rubric" }
	call(teacher, "PUT", at(0), on, 1)
	call(teacher, "PUT", at(1), on, 2)
	score := func(name string, n int, rest string) string {
		return fmt.Sprintf(`{"studentId":"%s","assessmentId":"%s",%s}`, w.students[name], plan[n]["id"], rest)
	}
	call(teacher, "PATCH", book+"/scores", `{"scores":[`+strings.Join([]string{
		score("a1", 0, `"levels":[1,1]`), score("a1", 1, `"levels":[1,1]`), score("a1", 2, `"score":70`),
	}, ",")+`],"descriptions":[]}`, 3)
	task := "/learning/assignments/" + rows(w.must(w.sends("POST", "/learning/assignments",
		fmt.Sprintf(`{"title":"Poster","topic":"pecahan","instructions":"","givenOn":"2027-02-10","dueOn":"2027-02-12","scored":true,"semesterId":"%s","teachingIds":["%s"]}`, w.semester, w.teaching), 0), 201), "items")[0]["id"].(string)
	call(teacher, "PATCH", task+"/work", fmt.Sprintf(`{"items":[{"studentId":"%s","state":"handed_in","score":80}]}`, w.students["a1"]), 1)

	enrolment := ""
	if err := w.db.Owner.QueryRow(t.Context(), `SELECT id::text FROM roster.enrolment WHERE unit_id=$1 AND student_id=$2`, w.unit, w.students["a1"]).Scan(&enrolment); err != nil {
		t.Fatal(err)
	}
	w.must(w.as(w.subjects["operator"], "POST", "/roster/enrolments/"+enrolment+"/move",
		fmt.Sprintf(`{"classGroupId":"%s","effectiveFrom":"2027-02-11"}`, w.classes["homeroom_b"]), append(unit, "If-Match", `"1"`)...), 200)

	wantProblem(t, ask(teacher, "PUT", at(2), on, 4), 409, "rubric-scored")
	wantProblem(t, ask(teacher, "PUT", task+"/rubric", on, 2), 409, "rubric-scored")
	wantProblem(t, ask(teacher, "PUT", task, `{"title":"Poster","topic":"pecahan","instructions":"","givenOn":"2027-02-10","dueOn":"2027-02-12","scored":false}`, 2), 409, "learning-has-work")

	// The class goes on without them and gets its report cards.
	call(teacher, "PATCH", book+"/scores", `{"scores":[`+strings.Join([]string{
		score("a2", 0, `"levels":[1,0]`), score("a2", 1, `"levels":[0,0]`), score("a2", 2, `"score":80`),
		score("desk", 0, `"excused":true`), score("desk", 1, `"excused":true`), score("desk", 2, `"score":80`),
	}, ",")+`],"descriptions":[]}`, 4)
	call(teacher, "POST", book+"/submit", "", 5)
	report := "/grading/class-reports/" + w.classes["homeroom_a"].String() + "/" + w.semester
	entry := func(name string) string {
		return fmt.Sprintf(`{"studentId":"%s","sick":0,"excused":0,"unexcused":0,"note":"","cocurricular":"","activities":[]}`, w.students[name])
	}
	call(homeroom, "PATCH", report, `{"items":[`+entry("a2")+","+entry("desk")+`]}`, 0)
	call(homeroom, "POST", report+"/submit", "", 1)
	call(w.principal("kepala"), "POST", report+"/publish", "", 2)
	if got := rows(w.must(w.child("ibu", "a1", "GET", childRubrics, ""), 200), "items"); len(got) != 0 {
		t.Errorf("the class a1 left publishes %v", got)
	}

	// The classmate reads both columns, a page at a time.
	page := w.must(w.child("teman", "a2", "GET", childRubrics+"?limit=1", ""), 200)
	next, _ := page["nextCursor"].(string)
	if len(rows(page, "items")) != 1 || next == "" {
		t.Fatalf("first page %v", page)
	}
	last := w.must(w.child("teman", "a2", "GET", childRubrics+"?limit=1&cursor="+next, ""), 200)
	if got := rows(last, "items"); len(got) != 1 || last["nextCursor"] != nil || got[0]["assessmentId"] == rows(page, "items")[0]["assessmentId"] {
		t.Errorf("last page %v", last)
	}
}
