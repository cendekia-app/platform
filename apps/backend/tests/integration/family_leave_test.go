//go:build integration

package integration

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

const (
	familyLeave = "/attendance/family/leave-notices"
	classLeave  = "/attendance/leave-notices"
)

// leaveWorld is portalWorld with leave notices on and the school calendar confirmed. Today is Friday 12 February 2027.
func leaveWorld(t *testing.T) *familyWorld {
	t.Helper()
	w := portalWorld(t)
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('attendance.leave_notices',$1,true)`, w.unit)
	w.exec(`UPDATE roster.homeroom_assignment SET effective_from='2027-01-04' WHERE unit_id=$1`, w.unit)
	w.exec(`INSERT INTO setting.policy_change(id,unit_id,key,value,effective_from,status,reason,proposed_by,decided_by,decided_at)
 VALUES ($1,$2,'attendance.calendar_confirmed','{"boolean":true}','2027-01-04','approved','synthetic','operator','principal',now())`, value.NewID(), w.unit)
	w.openDoor()
	return w
}

// away sends user's notice about child.
func (w *familyWorld) away(user, child, kind, first, last string, headers ...string) *httptest.ResponseRecorder {
	w.t.Helper()
	body := fmt.Sprintf(`{"kind":"%s","firstDay":"%s","lastDay":"%s","reason":"Demam tinggi"}`, kind, first, last)
	return w.as(user, "POST", familyLeave, body, append(headers, tenancy.ChildHeader, w.students[child].String())...)
}

func (w *familyWorld) cancelAway(user, child string, id any) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.as(user, "POST", fmt.Sprintf("%s/%v/cancel", familyLeave, id), "", tenancy.ChildHeader, w.students[child].String())
}

func (w *familyWorld) registerOf(role, day string) map[string]any {
	w.t.Helper()
	return w.must(w.teacher(role, "GET", "/attendance/class-groups/"+w.classes["homeroom_a"].String()+"/register-preview?day="+day, ""), 200)
}

// suggested is the mark the register proposes for child.
func (w *familyWorld) suggested(register map[string]any, child string) any {
	for _, p := range rows(register, "pupils") {
		if leave, ok := p["leave"].(map[string]any); ok && p["id"] == w.students[child].String() {
			return leave["kind"]
		}
	}
	return nil
}

// send records the whole class; marks name the pupils who are not present.
func (w *familyWorld) send(register map[string]any, day, path, extra string, away map[string]string, headers ...string) map[string]any {
	w.t.Helper()
	pupils := rows(register, "pupils")
	marks := make([]string, 0, len(pupils))
	for _, p := range pupils {
		status := "hadir"
		for child, mark := range away {
			if p["id"] == w.students[child].String() {
				status = mark
			}
		}
		marks = append(marks, fmt.Sprintf(`{"studentId":"%s","status":"%s","late":false}`, p["id"], status))
	}
	body := fmt.Sprintf(`{"classGroupId":"%s","day":"%s","basis":"%s","marks":[%s]%s}`, w.classes["homeroom_a"], day, register["basis"], strings.Join(marks, ","), extra)
	return w.must(w.as(w.subjects["homeroom_a"], "POST", path, body, append(headers, tenancy.Header, w.unit.String())...), 201)
}

func (w *familyWorld) unexplained(user, child string) string {
	w.t.Helper()
	return fmt.Sprint(w.must(w.about(user, child, "/attendance/family/attendance"), 200)["unexplained"])
}

func TestLeaveNoticesAreOffByDefault(t *testing.T) {
	t.Parallel()
	w := portalWorld(t)
	wantProblem(t, w.about("ibu", "a1", familyLeave), 403, "leave-notices-off")
	wantProblem(t, w.away("ibu", "a1", "sakit", "2027-02-12", "2027-02-12"), 403, "leave-notices-off")
	wantProblem(t, w.teacher("homeroom_a", "GET", classLeave, ""), 403, "leave-notices-off")
}

// AC-009 of spec 0037: the register opens with what the guardian said.
func TestLeaveNoticeReachesTheRegister(t *testing.T) {
	t.Parallel()
	const today = "2027-02-12"
	w := leaveWorld(t)
	w.must(w.away("ibu", "a1", "sakit", today, "2027-02-13"), 201)

	register := w.registerOf("homeroom_a", today)
	if got := w.suggested(register, "a1"); got != "sakit" || w.suggested(register, "a2") != nil {
		t.Errorf("the register suggests %v", got)
	}
	if raw := fmt.Sprint(register); strings.Contains(raw, "Demam") {
		t.Errorf("the register shows the reason: %s", raw)
	}
	notice := rows(w.must(w.teacher("homeroom_a", "GET", classLeave, ""), 200), "items")[0]
	if notice["studentName"] != "Siswa a1" || notice["classGroupName"] != "7A" || notice["reason"] != "Demam tinggi" || len(notice["daysToCheck"].([]any)) != 0 {
		t.Errorf("the teacher's list %v", notice)
	}
	w.send(register, today, "/attendance/registers", "", map[string]string{"a1": "sakit"}, "Idempotency-Key", "hari-ini")
	if days := rows(w.must(w.about("ibu", "a1", "/attendance/family/attendance"), 200), "days"); len(days) != 1 || days[0]["status"] != "sakit" {
		t.Errorf("the guardian sees %v", days)
	}
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE unit_id=$1 AND action='attendance.leave_notice.create' AND actor_kind='guardian' AND changes::text !~ 'Demam|sakit'`, w.unit); n != 1 {
		t.Errorf("%d entries for the notice, want 1 without its text", n)
	}
	if n := w.count(`SELECT count(*) FROM audit.read_entry WHERE unit_id=$1 AND operation='listLeaveNotices' AND target_ids=ARRAY[$2::uuid]`, w.unit, w.students["a1"]); n != 1 {
		t.Errorf("%d readings of the reason logged, want 1", n)
	}
}

// AC-010: an unexplained absence reaches the guardian, and the explanation reaches the teacher.
func TestUnexplainedAbsence(t *testing.T) {
	t.Parallel()
	const today = "2027-02-12"
	w := leaveWorld(t)
	register := w.registerOf("homeroom_a", today)
	sent := w.send(register, today, "/attendance/registers", "", map[string]string{"a1": "alpa"}, "Idempotency-Key", "hari-ini")
	if got := w.unexplained("ibu", "a1"); got != "["+today+"]" {
		t.Errorf("unexplained %s, want today", got)
	}
	toCheck := func() string {
		t.Helper()
		items := rows(w.must(w.teacher("homeroom_a", "GET", classLeave, ""), 200), "items")
		if len(items) == 0 {
			return "no notice"
		}
		return fmt.Sprint(items[0]["daysToCheck"])
	}
	first := w.must(w.away("ibu", "a1", "izin", today, today), 201)
	if got := w.unexplained("ibu", "a1"); got != "[]" || toCheck() != "["+today+"]" {
		t.Errorf("after the notice: guardian %s, teacher %s", got, toCheck())
	}
	w.must(w.cancelAway("ibu", "a1", first["id"]), 200)
	if got := w.unexplained("ibu", "a1"); got != "["+today+"]" || toCheck() != "no notice" {
		t.Errorf("after cancelling: guardian %s, teacher %s", got, toCheck())
	}
	w.must(w.away("ibu", "a1", "sakit", today, today), 201)
	w.send(w.registerOf("homeroom_a", today), today, fmt.Sprintf("/attendance/registers/%v/corrections", sent["id"]), `,"reason":"guardian_confirmation"`,
		map[string]string{"a1": "sakit"}, "Idempotency-Key", "koreksi", "If-Match", `"1"`)
	if got := w.unexplained("ibu", "a1"); got != "[]" || toCheck() != "[]" {
		t.Errorf("after the correction: guardian %s, teacher %s", got, toCheck())
	}
}

// AC-011: who reads a notice, on the API and as the database role itself.
func TestLeaveNoticeIsPrivate(t *testing.T) {
	t.Parallel()
	const today = "2027-02-12"
	w := leaveWorld(t)
	notice := w.must(w.away("ibu", "a1", "sakit", today, today), 201)
	w.subjects["principal"] = w.principal("kepala")
	if got := rows(w.must(w.teacher("principal", "GET", classLeave, ""), 200), "items"); len(got) != 1 {
		t.Errorf("the principal reads %d notices, want 1", len(got))
	}
	if got := rows(w.must(w.teacher("homeroom_b", "GET", classLeave, ""), 200), "items"); len(got) != 0 {
		t.Errorf("another class's teacher reads %v", got)
	}
	for _, role := range []string{"operator", "treasurer", "teller"} {
		if rec := w.teacher(role, "GET", classLeave, ""); rec.Code != 403 {
			t.Errorf("%s gets %d", role, rec.Code)
		}
	}
	wantProblem(t, w.about("lain", "a1", familyLeave), 404, "child-not-found")
	wantProblem(t, w.away("lain", "a1", "sakit", today, today), 404, "child-not-found")
	wantProblem(t, w.cancelAway("lain", "b1", notice["id"]), 404, "leave-notice-unknown")

	mother := w.guardians["a1"]
	father := w.guardian("a1", w.unit)
	w.idp.email["ayah"] = "ayah@example.test"
	w.must(w.accept("ayah", w.invite(father, "ayah@example.test", w.unit), familyPIN), 200)
	if got := rows(w.must(w.about("ayah", "a1", familyLeave), 200), "items"); len(got) != 0 {
		t.Errorf("the father reads %v", got)
	}
	wantProblem(t, w.cancelAway("ayah", "a1", notice["id"]), 404, "leave-notice-unknown")
	const all = `SELECT count(*) FROM attendance.leave_notice`
	if n, err := w.familyCount("a1", father, all); err != nil || n != 0 {
		t.Errorf("the database gives the father %d notices, %v", n, err)
	}
	if n, err := w.familyCount("b1", mother, all); err != nil || n != 0 {
		t.Errorf("the database gives %d notices about another child, %v", n, err)
	}
	if n, err := w.familyCount("a1", mother, all); err != nil || n != 1 {
		t.Errorf("the database gives the mother %d notices, %v", n, err)
	}
	for _, sql := range []string{
		`WITH x AS (UPDATE attendance.leave_notice SET reason='lain' RETURNING 1) SELECT count(*) FROM x`,
		`WITH x AS (DELETE FROM attendance.leave_notice RETURNING 1) SELECT count(*) FROM x`,
	} {
		if _, err := w.familyCount("a1", mother, sql); err == nil || !strings.Contains(err.Error(), "42501") {
			t.Errorf("%s: %v, want permission denied", sql, err)
		}
	}
	if n, err := w.scopedCount(tenancy.Scope{Subject: "x", Unit: value.NewID(), Foundation: w.foundation}, all); err != nil || n != 0 {
		t.Errorf("another unit reads %d notices, %v", n, err)
	}
}

// AC-012: one notice per key, days within reach, and the newest one counts.
func TestLeaveNoticeRules(t *testing.T) {
	t.Parallel()
	const today = "2027-02-12"
	w := leaveWorld(t)
	first := w.must(w.away("ibu", "a1", "sakit", today, today, "Idempotency-Key", "satu"), 201)
	again := w.away("ibu", "a1", "sakit", today, today, "Idempotency-Key", "satu")
	if out := w.must(again, 201); out["id"] != first["id"] || again.Header().Get("Idempotent-Replayed") != "true" {
		t.Errorf("a repeated send %v", out)
	}
	wantProblem(t, w.away("ibu", "a1", "izin", today, today, "Idempotency-Key", "satu"), 422, "idempotency-key-reused")
	wantProblem(t, w.away("ibu", "a1", "sakit", "2027-01-28", today), 422, "leave-days-out-of-range")
	wantProblem(t, w.away("ibu", "a1", "sakit", today, "2027-03-15"), 422, "leave-days-out-of-range")

	w.clock.now = w.clock.now.Add(time.Minute)
	second := w.must(w.away("ibu", "a1", "izin", today, "2027-02-13"), 201)
	if got := w.suggested(w.registerOf("homeroom_a", today), "a1"); got != "izin" {
		t.Errorf("the register suggests %v, want the newest notice", got)
	}
	w.must(w.cancelAway("ibu", "a1", second["id"]), 200)
	if out := w.must(w.cancelAway("ibu", "a1", second["id"]), 200); out["cancelled"] != true || out["canCancel"] != false {
		t.Errorf("cancelling twice %v", out)
	}
	if got := w.suggested(w.registerOf("homeroom_a", today), "a1"); got != "sakit" {
		t.Errorf("the register suggests %v, want the notice that is left", got)
	}
	w.clock.now = w.clock.now.Add(48 * time.Hour)
	wantProblem(t, w.cancelAway("ibu", "a1", first["id"]), 409, "leave-notice-over")
}

func TestLeaveNoticeOutsideDisplayPages(t *testing.T) {
	t.Parallel()
	const today = "2027-02-12"
	w := leaveWorld(t)
	w.register("homeroom_a", today, 1, "a1", "alpa")
	w.must(w.away("ibu", "a1", "sakit", today, today), 201)
	// Newer notices fill both display pages. None applies today.
	w.exec(`INSERT INTO attendance.leave_notice(id,unit_id,student_id,guardian_id,kind,first_day,last_day,reason,submission_key,sent_at,cancelled_at)
 SELECT uuidv7(),unit_id,student_id,guardian_id,'izin',first_day+1,last_day+1,reason,'new-'||n,sent_at+n*interval '1 second',
 CASE WHEN n>500 THEN sent_at+interval '10 minutes' END
 FROM attendance.leave_notice CROSS JOIN generate_series(1,550) n WHERE unit_id=$1`, w.unit)
	if got := w.suggested(w.registerOf("homeroom_a", today), "a1"); got != "sakit" {
		t.Errorf("the register suggests %v, want sakit", got)
	}
	if got := w.unexplained("ibu", "a1"); got != "[]" {
		t.Errorf("the guardian already explained %s", got)
	}
}
