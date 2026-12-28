//go:build integration

package integration

import (
	"fmt"
	"strings"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func newExamWorld(t *testing.T) reportWorld {
	t.Helper()
	w := newReportWorld(t, "exam")
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('exam.paper_exams',$1,true)`, w.unit)
	return w
}

func asked(subject, kind, text, options string, shared bool) string {
	return fmt.Sprintf(`{"subjectId":"%s","grade":"Seven","topic":"Pecahan","indicator":"","kind":"%s","passage":"","text":"%s","options":[%s],"guide":"","shared":%t}`, subject, kind, text, options, shared)
}

const twoOptions = `{"text":"satu","correct":true},{"text":"dua","correct":false}`

// From a question to a mark in the grade book, with everything that is refused on the way.
func TestPaperExam(t *testing.T) {
	t.Parallel()
	w := newExamWorld(t)
	maths, art := w.subject("MTK", "Matematika", "score", 1), w.subject("SBD", "Seni Budaya", "score", 2)
	taught := w.teach(0, [2]string{maths, "maths"}, [2]string{art, "homeroom_a"})
	classB := w.classes["homeroom_b"].String()
	out := w.must(w.call(w.operator, "PUT", "/academic/classes/"+classB+"/teaching", fmt.Sprintf(`{"schoolYearId":"%s","items":[{"subjectId":"%s","staffId":"%s"}]}`, w.year, maths, w.staff["homeroom_a"]), "If-Match", `"0"`), 200)
	inB := rows(out, "items")[0]["id"].(string)
	add := func(who, key string, items ...string) map[string]any {
		return w.must(w.call(who, "POST", "/exam/questions", `{"items":[`+strings.Join(items, ",")+`]}`, "Idempotency-Key", key), 201)
	}

	// A batch is saved whole or not at all, and only for a subject the teacher teaches.
	w.refused(w.call(w.maths, "POST", "/exam/questions", `{"items":[`+asked(maths, "choice", "Baik", twoOptions, false)+`,`+asked(maths, "choice", "Tanpa kunci", `{"text":"a","correct":false},{"text":"b","correct":false}`, false)+`]}`, "Idempotency-Key", "bad"), 422, "validation-failed")
	if n := w.count(`SELECT count(*) FROM exam.question`); n != 0 {
		t.Errorf("a refused batch left %d questions", n)
	}
	w.refused(w.call(w.maths, "POST", "/exam/questions", `{"items":[`+asked(art, "essay", "Seni", "", false)+`]}`, "Idempotency-Key", "art"), 422, "exam-subject-invalid")
	batch := []string{asked(maths, "choice", "Setengah tambah setengah", twoOptions, false), asked(maths, "statement", "Benar atau salah", twoOptions, false), asked(maths, "essay", "Jelaskan", "", false)}
	first := rows(add(w.maths, "first", batch...), "items")
	if again := rows(add(w.maths, "first", batch...), "items"); len(again) != 3 || again[0]["id"] != first[0]["id"] {
		t.Errorf("a retry added questions: %v", again)
	}
	w.refused(w.call(w.maths, "POST", "/exam/questions", `{"items":[`+batch[2]+`]}`, "Idempotency-Key", "first"), 422, "idempotency-key-reused")

	// A colleague of the subject sees a question once it is shared; the office never does.
	seen := func(who string) int {
		return len(rows(w.must(w.call(who, "GET", "/exam/questions", ""), 200), "items"))
	}
	if n := seen(w.home); n != 0 {
		t.Errorf("a colleague reads %d private questions", n)
	}
	one := "/exam/questions/" + first[0]["id"].(string)
	share := strings.TrimSuffix(asked(maths, "choice", "Setengah tambah setengah", twoOptions, true), "}") + `,"archived":false}`
	w.refused(w.call(w.home, "PUT", one, share, "If-Match", `"1"`), 404, "not-found")
	w.must(w.call(w.maths, "PUT", one, share, "If-Match", `"1"`), 200)
	w.refused(w.call(w.maths, "PUT", one, share, "If-Match", `"1"`), 412, "version-conflict")
	if a, b := seen(w.home), seen(w.head); a != 1 || b != 3 {
		t.Errorf("a colleague reads %d and the principal %d questions", a, b)
	}
	if rec := w.call(w.operator, "GET", "/exam/questions", ""); rec.Code != 403 {
		t.Errorf("the office reads the bank: %d", rec.Code)
	}

	// The paper: a draft follows the bank, a final one does not.
	form := fmt.Sprintf(`{"subjectId":"%s","grade":"Seven","title":"Ulangan 1","minutes":60,"instructions":"","shared":true`, maths)
	paper := w.id(w.must(w.call(w.maths, "POST", "/exam/papers", form+"}", "Idempotency-Key", "paper"), 201)).String()
	at := "/exam/papers/" + paper
	w.refused(w.call(w.maths, "POST", at+"/finalize", "", "If-Match", `"1"`), 422, "exam-empty")
	picks := make([]string, 3)
	for i, points := range []int{4, 1, 4} {
		picks[i] = fmt.Sprintf(`{"questionId":"%s","points":%d}`, first[i]["id"], points)
	}
	w.must(w.call(w.maths, "PUT", at, form+`,"items":[`+strings.Join(picks, ",")+`]}`, "If-Match", `"1"`), 200)
	w.refused(w.call(w.home, "GET", at, ""), 404, "not-found") // still a draft
	day := fmt.Sprintf(`{"teachingId":"%s","semesterId":"%s","heldOn":"2027-02-12"}`, taught[0], w.semester)
	w.refused(w.call(w.maths, "POST", at+"/sittings", day, "Idempotency-Key", "sit"), 409, "exam-state")
	final := w.must(w.call(w.maths, "POST", at+"/finalize", "", "If-Match", `"2"`), 200)
	if final["maxPoints"] != float64(10) {
		t.Errorf("max points = %v, want 4 + 2 lines + 4", final["maxPoints"])
	}
	w.must(w.call(w.maths, "PUT", one, strings.Replace(share, "Setengah tambah", "Seperempat tambah", 1), "If-Match", `"2"`), 200)
	question := rows(w.must(w.call(w.maths, "GET", at, ""), 200), "items")[0]["question"].(map[string]any)
	if question["text"] != "Setengah tambah setengah" || question["key"] != "A" {
		t.Errorf("a final paper changed with the bank: %v", question)
	}

	// Each teacher plans it for their own class only.
	w.refused(w.call(w.maths, "POST", at+"/sittings", strings.Replace(day, taught[0], inB, 1), "Idempotency-Key", "sit"), 422, "exam-class-invalid")
	w.refused(w.call(w.home, "POST", at+"/sittings", strings.Replace(day, taught[0], taught[1], 1), "Idempotency-Key", "sit"), 422, "exam-class-invalid")
	w.must(w.call(w.home, "POST", at+"/sittings", strings.Replace(day, taught[0], inB, 1), "Idempotency-Key", "sit"), 201)
	sitting := w.must(w.call(w.maths, "POST", at+"/sittings", day, "Idempotency-Key", "sit"), 201)
	sat := "/exam/sittings/" + w.id(sitting).String()
	if repeat := w.must(w.call(w.maths, "POST", at+"/sittings", day, "Idempotency-Key", "sit2"), 201); repeat["id"] != sitting["id"] {
		t.Error("a class got the same exam twice")
	}
	w.refused(w.call(w.home, "GET", sat, ""), 404, "not-found")
	if n := len(rows(w.must(w.call(w.maths, "GET", at, ""), 200), "sittings")); n != 1 {
		t.Errorf("a teacher sees %d classes, also a colleague's", n)
	}

	// Answers are marked by their rule. The essay is the teacher's.
	pupil := func(name, answers string) string {
		return fmt.Sprintf(`{"studentId":"%s","absent":false,"answers":[%s]}`, w.students[name], answers)
	}
	save := func(who, version string, items ...string) (string, string, string, string, string, string) {
		return who, "PATCH", sat + "/answers", `{"items":[` + strings.Join(items, ",") + `]}`, "If-Match", version
	}
	w.refused(w.call(save(w.maths, `"1"`, pupil("a1", `{"number":1,"answer":"D"}`))), 422, "validation-failed")
	w.refused(w.call(save(w.maths, `"1"`, pupil("a1", `{"number":3,"points":5}`))), 422, "validation-failed")
	w.refused(w.call(save(w.maths, `"1"`, pupil("a1", `{"number":1,"points":4}`))), 422, "validation-failed")
	w.refused(w.call(save(w.home, `"1"`, pupil("a1", `{"number":1,"answer":"A"}`))), 404, "not-found")
	w.must(w.call(save(w.maths, `"1"`, pupil("a1", `{"number":1,"answer":"a"},{"number":2,"answer":"BB"},{"number":3,"points":3}`), pupil("a2", `{"number":1,"answer":"-"},{"number":2,"answer":"BS"}`))), 200)
	w.refused(w.call(save(w.maths, `"1"`, pupil("a1", `{"number":1,"answer":"B"}`))), 412, "version-conflict")
	w.refused(w.call(w.maths, "POST", at+"/reopen", "", "If-Match", `"3"`), 409, "exam-has-answers")
	send := `{"title":"Ulangan 1","topic":"menjumlahkan pecahan","kind":"topic","weight":50}`
	w.refused(w.call(w.maths, "POST", sat+"/send", send, "If-Match", `"2"`), 422, "exam-incomplete")
	done := w.must(w.call(save(w.maths, `"2"`, pupil("a2", `{"number":3,"points":4}`), fmt.Sprintf(`{"studentId":"%s","absent":true,"answers":[]}`, w.students["desk"]))), 200)
	marks := map[any]any{}
	for _, p := range rows(done, "items") {
		marks[p["studentId"]] = p["mark"]
	}
	if marks[w.students["a1"].String()] != float64(80) || marks[w.students["a2"].String()] != float64(60) || marks[w.students["desk"].String()] != nil {
		t.Errorf("marks = %v, want 80 (4+1+3), 60 (0+2+4) and none", marks)
	}
	facts := w.must(w.call(w.maths, "GET", at+"/analysis", ""), 200)
	if facts["pupils"] != float64(2) || facts["classes"] != float64(1) || rows(facts, "items")[0]["earned"] != float64(50) {
		t.Errorf("analysis = %v", facts)
	}
	if all := w.must(w.call(w.head, "GET", at+"/analysis", ""), 200); all["classes"] != float64(2) {
		t.Errorf("the principal sees %v classes", all["classes"])
	}

	// The grade book takes the marks once, however often they are sent, and keeps a remedial score.
	sent := w.must(w.call(w.maths, "POST", sat+"/send", send, "If-Match", `"3"`), 200)
	if s := sent["sitting"].(map[string]any); sent["taken"] != float64(2) || s["sentCurrent"] != true {
		t.Errorf("sent = %v", sent["taken"])
	}
	book := w.must(w.call(w.maths, "GET", w.book(taught[0]), ""), 200)
	assessment := rows(book, "plan")[0]["id"].(string)
	w.must(w.write(w.maths, "PATCH", w.book(taught[0]), "/scores", fmt.Sprintf(`{"scores":[{"studentId":"%s","assessmentId":"%s","score":60,"remedial":75}],"descriptions":[]}`, w.students["a2"], assessment)), 200)
	w.must(w.call(save(w.maths, `"4"`, pupil("a2", `{"number":1,"answer":"A"}`))), 200)
	// What the teacher set in the grade book stays; only the scores follow.
	w.must(w.call(w.maths, "POST", sat+"/send", strings.Replace(send, "Ulangan 1", "Ulangan pecahan", 1), "If-Match", `"5"`), 200)
	book = w.must(w.call(w.maths, "GET", w.book(taught[0]), ""), 200)
	if plan := rows(book, "plan"); len(plan) != 1 || plan[0]["title"] != "Ulangan 1" || plan[0]["id"] != assessment {
		t.Errorf("sending twice left %v", plan)
	}
	for _, p := range rows(book, "items") {
		if s := rows(p, "scores"); p["studentId"] == w.students["a2"].String() && (len(s) != 1 || s[0]["score"] != float64(100) || s[0]["remedial"] != float64(75)) {
			t.Errorf("after sending again a2 has %v", s)
		}
	}
	w.exec(`UPDATE grading.gradebook SET status='submitted',submitted_at=now()`)
	w.refused(w.call(w.maths, "POST", sat+"/send", send, "If-Match", `"6"`), 409, "gradebook-locked")

	// Nothing a pupil wrote or a teacher asked is in the trail or the log.
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE changes::text ~ 'etengah|Jelaskan|pecahan'`); n != 0 {
		t.Errorf("the audit log keeps %d texts", n)
	}
	if strings.Contains(w.logs.String(), "etengah") {
		t.Error("a question reached the log")
	}
}

func TestPaperExamsStayOffAndApart(t *testing.T) {
	t.Parallel()
	w := newReportWorld(t, "exam")
	w.refused(w.call(w.maths, "GET", "/exam/papers", ""), 403, "exam-off")

	// A row of another unit is neither read nor written, whatever the query says.
	other := value.NewID()
	w.exec(`INSERT INTO exam.question(id,unit_id,author_id,subject_id,grade,topic,kind,content,submission_key,ordinal,created_at,request_hash) VALUES ($1,$2,$1,$1,'7','x','essay','{}','k',0,now(),sha256('test'))`, value.NewID(), other)
	tx, err := w.app().Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(t.Context()) }()
	if _, err := tx.Exec(t.Context(), `SELECT set_config('app.unit_id',$1,true)`, w.unit.String()); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := tx.QueryRow(t.Context(), `SELECT count(*) FROM exam.question`).Scan(&n); err != nil || n != 0 {
		t.Errorf("another unit's questions: %d, %v", n, err)
	}
	if _, err := tx.Exec(t.Context(), `INSERT INTO exam.question(id,unit_id,author_id,subject_id,grade,topic,kind,content,submission_key,ordinal,created_at) VALUES ($1,$2,$1,$1,'7','x','essay','{}','k',1,now())`, value.NewID(), other); err == nil {
		t.Error("a question was written into another unit")
	}
}
