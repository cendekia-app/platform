//go:build integration

package integration

import (
	"fmt"
	"testing"
)

const sendWork = `{"kind":"topic","weight":2}`

// scoredWork gives 7A one assignment. Two pupils have a score and the third did not hand it in.
func scoredWork(t *testing.T) (w reportWorld, one string, patch func(version, items string) int) {
	t.Helper()
	w = newClassWorkWorld(t)
	taught := w.teach(0, [2]string{w.subject("MTK", "Matematika", "score", 1), "maths"})
	form := fmt.Sprintf(`{"title":"PR 1","topic":"Pecahan","instructions":"","givenOn":"2027-02-08","dueOn":"2027-02-10","scored":true,"semesterId":"%s","teachingIds":["%s"]}`, w.semester, taught[0])
	one = "/learning/assignments/" + rows(w.must(w.call(w.maths, "POST", "/learning/assignments", form, "Idempotency-Key", "a"), 201), "items")[0]["id"].(string)
	patch = func(version, items string) int {
		return w.call(w.maths, "PATCH", one+"/work", `{"items":[`+items+`]}`, "If-Match", version).Code
	}
	if code := patch(`"1"`, fmt.Sprintf(`{"studentId":"%s","state":"handed_in","score":60},{"studentId":"%s","state":"late","score":0},{"studentId":"%s","state":"missing"}`,
		w.students["a1"], w.students["a2"], w.students["desk"])); code != 200 {
		t.Fatalf("recording work returned %d", code)
	}
	return w, one, patch
}

// A concurrent correction is still uncommitted when the sender opens the assignment.
func TestAssignmentSendAtLockedVersion(t *testing.T) {
	t.Parallel()
	w, one, _ := scoredWork(t)
	w.refused(sendWhileChanging(t, w, `UPDATE learning.assignment SET version=version+1`, one+"/send", sendWork), 412, "version-conflict")
	if n := w.count(`SELECT count(*) FROM grading.assessment`); n != 0 {
		t.Errorf("a refused send left %d assessments", n)
	}
}

// A missing score is different from a zero.
func TestAssignmentResendAfterExcuse(t *testing.T) {
	t.Parallel()
	w, one, patch := scoredWork(t)
	w.must(w.call(w.maths, "POST", one+"/send", sendWork, "If-Match", `"2"`), 200)
	if code := patch(`"3"`, fmt.Sprintf(`{"studentId":"%s","state":"excused"}`, w.students["a1"])); code != 200 {
		t.Fatalf("excusing returned %d", code)
	}
	sent := w.must(w.call(w.maths, "POST", one+"/send", sendWork, "If-Match", `"4"`), 200)
	if sent["taken"] != float64(1) || w.count(`SELECT count(*) FROM grading.score WHERE student_id=$1`, w.students["a1"]) != 0 ||
		w.count(`SELECT count(*) FROM grading.score WHERE student_id=$1 AND score=0`, w.students["a2"]) != 1 {
		t.Error("resending should clear the excused score and keep the other pupil's zero")
	}
}

// Clearing every record does not bring the discard action back.
func TestAssignmentStaysAfterClearing(t *testing.T) {
	t.Parallel()
	w, one, patch := scoredWork(t)
	if code := patch(`"2"`, fmt.Sprintf(`{"studentId":"%s"},{"studentId":"%s"},{"studentId":"%s"}`, w.students["a1"], w.students["a2"], w.students["desk"])); code != 200 {
		t.Fatalf("clearing returned %d", code)
	}
	if got := w.must(w.call(w.maths, "GET", one, ""), 200); got["recorded"] != true || got["handedIn"] != float64(0) {
		t.Errorf("recorded = %v, handed in = %v", got["recorded"], got["handedIn"])
	}
	w.refused(w.call(w.maths, "POST", one+"/discard", "", "If-Match", `"3"`), 409, "learning-has-work")
}
