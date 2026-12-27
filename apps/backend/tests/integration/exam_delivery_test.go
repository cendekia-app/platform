//go:build integration

package integration

import (
	"fmt"
	"net/http/httptest"
	"testing"
	"time"
)

const sendExam = `{"title":"Ulangan 1","topic":"Pecahan","kind":"topic","weight":50}`

// markedSitting gives 7A one question. Two pupils answered and the third was absent.
func markedSitting(t *testing.T) (reportWorld, string) {
	t.Helper()
	w := newExamWorld(t)
	maths := w.subject("MTK", "Matematika", "score", 1)
	teaching := w.teach(0, [2]string{maths, "maths"})[0]
	q := asked(maths, "choice", "Setengah tambah setengah", twoOptions, false)
	batch := w.must(w.call(w.maths, "POST", "/exam/questions", `{"items":[`+q+`]}`, "Idempotency-Key", "q"), 201)
	form := fmt.Sprintf(`{"subjectId":"%s","grade":"Seven","title":"Ulangan 1","minutes":60,"instructions":"","shared":false`, maths)
	paper := "/exam/papers/" + w.id(w.must(w.call(w.maths, "POST", "/exam/papers", form+"}", "Idempotency-Key", "paper"), 201)).String()
	items := fmt.Sprintf(`,"items":[{"questionId":"%s","points":1}]}`, rows(batch, "items")[0]["id"])
	w.must(w.call(w.maths, "PUT", paper, form+items, "If-Match", `"1"`), 200)
	w.must(w.call(w.maths, "POST", paper+"/finalize", "", "If-Match", `"2"`), 200)
	day := fmt.Sprintf(`{"teachingId":"%s","semesterId":"%s","heldOn":"2027-02-12"}`, teaching, w.semester)
	sat := "/exam/sittings/" + w.id(w.must(w.call(w.maths, "POST", paper+"/sittings", day, "Idempotency-Key", "sitting"), 201)).String()
	answers := fmt.Sprintf(`{"items":[{"studentId":"%s","absent":false,"answers":[{"number":1,"answer":"A"}]},
	{"studentId":"%s","absent":false,"answers":[{"number":1,"answer":"B"}]},
	{"studentId":"%s","absent":true,"answers":[]}]}`, w.students["a1"], w.students["a2"], w.students["desk"])
	w.must(w.call(w.maths, "PATCH", sat+"/answers", answers, "If-Match", `"1"`), 200)
	return w, sat
}

// A concurrent correction is still uncommitted when the sender opens the sheet.
func TestExamSendAtLockedVersion(t *testing.T) {
	w, sat := markedSitting(t)
	w.refused(sendWhileChanging(t, w, `UPDATE exam.sitting SET version=version+1`, sat+"/send", sendExam), 412, "version-conflict")
	if got := w.count(`SELECT count(*) FROM grading.assessment`); got != 0 {
		t.Fatalf("a refused send left %d assessments", got)
	}
}

func sendWhileChanging(t *testing.T, w reportWorld, change, endpoint, form string) *httptest.ResponseRecorder {
	t.Helper()
	ctx := t.Context()
	tx, err := w.db.Owner.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err = tx.Exec(ctx, change); err != nil {
		t.Fatal(err)
	}
	result := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		result <- w.call(w.maths, "POST", endpoint, form, "If-Match", `"2"`)
	}()
	deadline := time.Now().Add(10 * time.Second)
	for w.count(`SELECT count(*) FROM pg_stat_activity WHERE datname=current_database() AND $1=ANY(pg_blocking_pids(pid))`, tx.Conn().PgConn().PID()) == 0 {
		select {
		case rec := <-result:
			t.Fatalf("send returned %d before locking the source", rec.Code)
		default:
			if time.Now().After(deadline) {
				t.Fatal("send never waited on the source")
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
	if err = tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	return <-result
}

// A missing mark is different from a zero.
func TestExamResendAfterAbsence(t *testing.T) {
	w, sat := markedSitting(t)
	w.must(w.call(w.maths, "POST", sat+"/send", sendExam, "If-Match", `"2"`), 200)
	absent := fmt.Sprintf(`{"items":[{"studentId":"%s","absent":true,"answers":[]}]}`, w.students["a1"])
	w.must(w.call(w.maths, "PATCH", sat+"/answers", absent, "If-Match", `"3"`), 200)
	sent := w.must(w.call(w.maths, "POST", sat+"/send", sendExam, "If-Match", `"4"`), 200)
	if sent["taken"] != float64(1) || w.count(`SELECT count(*) FROM grading.score WHERE student_id=$1`, w.students["a1"]) != 0 ||
		w.count(`SELECT count(*) FROM grading.score WHERE student_id=$1 AND score=0`, w.students["a2"]) != 1 {
		t.Error("resending should clear the absent mark and keep the other pupil's zero")
	}
}
