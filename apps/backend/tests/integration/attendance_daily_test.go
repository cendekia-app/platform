//go:build integration

package integration

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// attendanceWorld is the savings school with a principal, the daily register on and its calendar confirmed.
// Its clock stands at Friday 12 February 2027.
type attendanceWorld struct{ *savingsWorld }

func newAttendanceWorld(t *testing.T) attendanceWorld {
	t.Helper()
	w := attendanceWorld{savingsWorldOn(t, nil, "attendance")}
	account, staff := value.NewID(), value.NewID()
	w.exec(`INSERT INTO auth.account(id,clerk_user_id,kind,staff_id,foundation_id) SELECT $1,$2,'staff',$3,foundation_id FROM auth.account LIMIT 1`, account, account.String(), staff)
	w.exec(`INSERT INTO access.membership(unit_id,account_id,foundation_id,read_only) SELECT $1,$2,foundation_id,false FROM auth.account WHERE id=$2`, w.unit, account)
	w.exec(`INSERT INTO access.membership_role(unit_id,account_id,role) VALUES ($1,$2,'principal')`, w.unit, account)
	w.subjects["principal"] = account.String()
	w.exec(`UPDATE roster.homeroom_assignment SET effective_from='2027-01-04' WHERE unit_id=$1`, w.unit) // teachers held the class all semester
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('attendance.daily_register',$1,true)`, w.unit)
	return w
}

func (w attendanceWorld) policy(key, val, from string) {
	w.t.Helper()
	w.exec(`INSERT INTO setting.policy_change(id,unit_id,key,value,effective_from,status,reason,proposed_by,decided_by,decided_at)
 VALUES ($1,$2,$3,$4,$5,'approved','synthetic','operator','principal',now())`, value.NewID(), w.unit, "attendance."+key, val, from)
}

func (w attendanceWorld) preview(who, class, day string) map[string]any {
	w.t.Helper()
	return w.must(w.call(w.subjects[who], "GET", "/attendance/class-groups/"+w.classes[class].String()+"/register-preview?day="+day, ""), 200)
}

func (w attendanceWorld) body(class, day string, basis any, extra string, marks ...string) string {
	return fmt.Sprintf(`{"classGroupId":"%s","day":"%s","basis":"%s","marks":[%s]%s}`, w.classes[class], day, basis, strings.Join(marks, ","), extra)
}

func (w attendanceWorld) mark(student, status string, late bool) string {
	return fmt.Sprintf(`{"studentId":"%s","status":"%s","late":%t}`, w.students[student], status, late)
}

func (w attendanceWorld) refused(rec *httptest.ResponseRecorder, status int, kind string) {
	w.t.Helper()
	if rec.Code != status || !strings.Contains(rec.Body.String(), "/problems/"+kind+`"`) {
		w.t.Errorf("%s: %d %s, want %d %s", w.last, rec.Code, rec.Body, status, kind)
	}
}

// TestDailyAttendance walks one class day from an empty preview to the principal's month (AC-001, 002, 003, 005, 007).
func TestDailyAttendance(t *testing.T) {
	t.Parallel()
	w := newAttendanceWorld(t)
	const day = "2027-02-12"
	teacher, other, principal := w.subjects["homeroom_a"], w.subjects["homeroom_b"], w.subjects["principal"]
	classPath := "/attendance/class-groups/" + w.classes["homeroom_a"].String() + "/register-preview?day=" + day

	if got := w.must(w.call(teacher, "GET", "/attendance/classes", ""), 200); got["calendar"] != "unconfirmed" || got["today"] != day {
		t.Fatalf("before confirmation: %v", got)
	}
	w.refused(w.call(teacher, "GET", classPath, ""), 409, "attendance-calendar-unconfirmed")
	w.policy("calendar_confirmed", `{"boolean":true}`, "2027-01-04")

	seen := w.must(w.call(teacher, "GET", "/attendance/classes", ""), 200)
	if items := seen["items"].([]any); len(items) != 1 || items[0].(map[string]any)["name"] != "7A" || seen["calendar"] != "open" {
		t.Fatalf("a homeroom teacher sees %v, want only 7A on a school day", seen)
	}
	w.refused(w.call(other, "GET", classPath, ""), 404, "attendance-class-unknown")
	if rec := w.call(w.subjects["treasurer"], "GET", classPath, ""); rec.Code != 403 {
		t.Errorf("a treasurer read pupil marks: %d", rec.Code)
	}

	p := w.preview("homeroom_a", "homeroom_a", day)
	if len(p["pupils"].([]any)) != 3 || p["accepted"] != nil || p["editable"] != true || p["routineThrough"] != "2027-02-16" {
		t.Fatalf("empty preview: %v", p)
	}
	full := []string{w.mark("a1", "hadir", false), w.mark("a2", "hadir", true), w.mark("desk", "sakit", false)}
	submit := func(who, body, key string) *httptest.ResponseRecorder {
		return w.call(who, "POST", "/attendance/registers", body, "Idempotency-Key", key)
	}
	body := w.body("homeroom_a", day, p["basis"], "", full...)
	w.refused(submit(teacher, w.body("homeroom_a", day, p["basis"], "", full[:2]...), "short"), 422, "attendance-roster-mismatch")
	w.refused(submit(teacher, w.body("homeroom_a", day, p["basis"], "", full[0], full[1], w.mark("desk", "izin", true)), "late"), 422, "attendance-roster-mismatch")
	w.refused(submit(teacher, w.body("homeroom_a", day, strings.Repeat("0", 64), "", full...), "basis"), 409, "attendance-basis-conflict")
	w.refused(submit(other, body, "other"), 404, "attendance-class-unknown")

	first := submit(teacher, body, "one")
	register := w.must(first, 201)
	again := submit(teacher, body, "one")
	if again.Code != 201 || again.Header().Get("Idempotent-Replayed") != "true" || w.must(again, 201)["id"] != register["id"] {
		t.Errorf("a retry must return the accepted register: %d %s", again.Code, again.Body)
	}
	if first.Header().Get("Cache-Control") != "private, no-store" {
		t.Errorf("Cache-Control = %q", first.Header().Get("Cache-Control"))
	}
	w.refused(submit(teacher, w.body("homeroom_a", day, p["basis"], "", full[0], full[1], w.mark("desk", "alpa", false)), "one"), 422, "idempotency-key-reused")
	w.refused(submit(principal, body, "two"), 409, "attendance-register-exists")

	correct := func(who, version, reason, key string) *httptest.ResponseRecorder {
		return w.call(who, "POST", "/attendance/registers/"+fmt.Sprint(register["id"])+"/corrections",
			w.body("homeroom_a", day, p["basis"], `,"reason":"`+reason+`"`, full[0], full[1], w.mark("desk", "izin", false)), "Idempotency-Key", key, "If-Match", version)
	}
	if rec := correct(teacher, `"1"`, "guardian_confirmation", "fix"); w.must(rec, 201)["version"] != float64(2) {
		t.Errorf("correction: %s", rec.Body)
	}
	w.refused(correct(principal, `"1"`, "entry_error", "fix-2"), 412, "attendance-version-conflict")
	if rec := correct(teacher, "", "entry_error", "fix-3"); rec.Code != 428 {
		t.Errorf("a correction without a version: %d", rec.Code)
	}

	seen = w.must(w.call(principal, "GET", "/attendance/classes", ""), 200)
	classes, _ := json.Marshal(seen["items"])
	if len(seen["items"].([]any)) != 2 || !strings.Contains(string(classes), `"corrected":true,"hadir":2,"izin":1,"late":1,"sakit":0`) {
		t.Errorf("the principal's day: %s", classes)
	}
	month := "/attendance/monthly-reports?month=2027-02&classGroupId=" + w.classes["homeroom_a"].String()
	// 1 to 12 February holds eleven Monday-to-Saturday school days of three pupils.
	if got := w.must(w.call(principal, "GET", month, ""), 200); got["expected"] != float64(33) || got["recorded"] != float64(3) || got["missing"] != float64(30) || got["izin"] != float64(1) {
		t.Errorf("month: %v", got)
	}
	if rec := w.call(teacher, "GET", month, ""); rec.Code != 403 {
		t.Errorf("a homeroom teacher read the principal's month: %d", rec.Code)
	}

	var rows, entries, leaks int
	if err := w.db.Owner.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM attendance.register_revision WHERE unit_id=$1),
 (SELECT count(*) FROM audit.entry WHERE unit_id=$1 AND action LIKE 'attendance.%'),
 (SELECT count(*) FROM audit.entry WHERE unit_id=$1 AND action LIKE 'attendance.%' AND changes::text ~ 'hadir|sakit|izin|alpa')`, w.unit).Scan(&rows, &entries, &leaks); err != nil || rows != 2 || entries != 2 || leaks != 0 {
		t.Errorf("revisions %d, audit entries %d, marks in the audit log %d (%v); want 2, 2, 0", rows, entries, leaks, err)
	}
}

func TestAttendanceMonthAfterCalendarWithdrawal(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, from                       string
		expected, recorded, held, absent int
	}{
		{"mixed", "2027-02-12", 30, 3, 3, 1},
		{"no confirmed day", "2027-02-01", 0, 0, 6, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newAttendanceWorld(t)
			teacher, principal := w.subjects["homeroom_a"], w.subjects["principal"]
			month := "/attendance/monthly-reports?month=2027-02&classGroupId=" + w.classes["homeroom_a"].String()
			w.policy("calendar_confirmed", `{"boolean":true}`, "2027-01-04")
			for _, day := range []string{"2027-02-11", "2027-02-12"} {
				p := w.preview("homeroom_a", "homeroom_a", day)
				body := w.body("homeroom_a", day, p["basis"], "", w.mark("a1", "alpa", false), w.mark("a2", "hadir", false), w.mark("desk", "hadir", false))
				w.must(w.call(teacher, "POST", "/attendance/registers", body), 201)
			}
			w.policy("calendar_confirmed", `{"boolean":false}`, tc.from)
			if rec := w.call(teacher, "GET", month, ""); rec.Code != 403 {
				t.Errorf("teacher read the principal's report: %d", rec.Code)
			}
			got := w.must(w.call(principal, "GET", month, ""), 200)
			for key, want := range map[string]int{"expected": tc.expected, "recorded": tc.recorded, "held": tc.held, "missing": tc.expected - tc.recorded, "alpa": tc.absent} {
				if got[key] != float64(want) {
					t.Errorf("%s = %v, want %d", key, got[key], want)
				}
			}
			if tc.expected == 0 {
				empty := "/attendance/monthly-reports?month=2027-02&classGroupId=" + w.classes["homeroom_b"].String()
				w.refused(w.call(principal, "GET", empty, ""), 409, "attendance-calendar-unconfirmed")
			}
		})
	}
}

func TestAttendanceDeadlineFollowsEffectiveCalendar(t *testing.T) {
	t.Parallel()
	const day = "2027-02-10" // Wednesday. Today is Friday the 12th.
	for _, tc := range []struct {
		key, policy, correction string
	}{
		{"holidays", `{"dates":["2027-02-11"]}`, "2027-02-13"},
		{"school_week", `{"weekdays":[1,2,3,5]}`, "2027-02-15"},
	} {
		t.Run(tc.key, func(t *testing.T) {
			w := newAttendanceWorld(t)
			w.policy("calendar_confirmed", `{"boolean":true}`, "2027-01-04")
			w.policy("correction_school_days", `{"integer":1}`, "2027-01-04")
			w.policy(tc.key, tc.policy, "2027-02-11")
			teacher := w.subjects["homeroom_a"]
			p := w.preview("homeroom_a", "homeroom_a", day)
			if p["routineThrough"] != "2027-02-12" || p["editable"] != true {
				t.Errorf("Thursday was closed, got deadline %v and editable %v", p["routineThrough"], p["editable"])
			}
			marks := []string{w.mark("a1", "hadir", false), w.mark("a2", "hadir", false), w.mark("desk", "hadir", false)}
			body := w.body("homeroom_a", day, p["basis"], "", marks...)
			r := w.must(w.call(teacher, "POST", "/attendance/registers", body), 201)
			if r["correctThrough"] != tc.correction {
				t.Fatalf("initial correction deadline %v, want %s", r["correctThrough"], tc.correction)
			}
			w.policy("holidays", `{"dates":["2027-02-13","2027-02-15"]}`, "2027-02-13")
			if got := w.preview("homeroom_a", "homeroom_a", day)["routineThrough"]; got != tc.correction {
				t.Errorf("accepted preview changed its deadline to %v", got)
			}
			marks[0] = w.mark("a1", "izin", false)
			body = w.body("homeroom_a", day, p["basis"], `,"reason":"entry_error"`, marks...)
			path := "/attendance/registers/" + fmt.Sprint(r["id"]) + "/corrections"
			if got := w.must(w.call(teacher, "POST", path, body, "If-Match", `"1"`), 201)["correctThrough"]; got != tc.correction {
				t.Errorf("correction changed its deadline to %v", got)
			}
		})
	}
}

// TestAttendanceSchoolDays proves closed days, late entries and changed facts (AC-006, 014).
func TestAttendanceSchoolDays(t *testing.T) {
	t.Parallel()
	w := newAttendanceWorld(t)
	w.policy("calendar_confirmed", `{"boolean":true}`, "2027-01-04")
	w.policy("holidays", `{"dates":["2027-02-10"]}`, "2027-01-04")
	marks := []string{w.mark("a1", "hadir", false), w.mark("a2", "alpa", false), w.mark("desk", "hadir", false)}
	submit := func(who, day string) *httptest.ResponseRecorder {
		return w.call(w.subjects[who], "POST", "/attendance/registers", w.body("homeroom_a", day, w.preview(who, "homeroom_a", day)["basis"], "", marks...))
	}
	for _, day := range []string{"2027-02-07", "2027-02-10"} { // a Sunday and a holiday
		w.refused(submit("homeroom_a", day), 422, "attendance-day-closed")
	}
	w.refused(w.call(w.subjects["homeroom_a"], "GET", "/attendance/classes?day=2027-02-13", ""), 422, "attendance-day-closed")
	w.refused(w.call(w.subjects["homeroom_a"], "GET", "/attendance/classes?day=2026-12-28", ""), 422, "attendance-semester-missing")

	// 2 February closed for the teacher on the 5th; the principal may still enter it, with evidence.
	if p := w.preview("homeroom_a", "homeroom_a", "2027-02-02"); p["editable"] != false || p["routineThrough"] != "2027-02-05" {
		t.Errorf("late preview: %v", p)
	}
	w.refused(submit("homeroom_a", "2027-02-02"), 409, "attendance-correction-window")
	w.must(submit("principal", "2027-02-02"), 201)
	var note string
	if err := w.db.Owner.QueryRow(t.Context(), `SELECT note FROM audit.entry WHERE unit_id=$1 AND action='attendance.register.create'`, w.unit).Scan(&note); err != nil || note != "late_entry" {
		t.Errorf("late entry note = %q (%v)", note, err)
	}

	// A holiday declared after the register was accepted holds it, and never turns it into absences.
	w.must(submit("homeroom_a", "2027-02-11"), 201)
	w.policy("holidays", `{"dates":["2027-02-10","2027-02-11"]}`, "2027-02-11")
	if p := w.preview("homeroom_a", "homeroom_a", "2027-02-11"); p["stale"] != true || p["editable"] != false || p["accepted"] != nil {
		t.Errorf("held preview: %v", p)
	}
	month := w.must(w.call(w.subjects["principal"], "GET", "/attendance/monthly-reports?month=2027-02&classGroupId="+w.classes["homeroom_a"].String(), ""), 200)
	if month["held"] != float64(3) || month["recorded"] != float64(3) || month["alpa"] != float64(1) || month["expected"] != float64(27) {
		t.Errorf("month with a held day: %v", month)
	}
}
