//go:build integration

package integration

import (
	"errors"
	"fmt"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// reviewWorld is the report card school keeping the daily register, its calendar confirmed from Monday 8 February 2027.
type reviewWorld struct {
	attendanceWorld
	cards reportWorld
}

func newReviewWorld(t *testing.T) reviewWorld {
	t.Helper()
	cards := newReportWorld(t)
	w := reviewWorld{attendanceWorld{cards.savingsWorld}, cards}
	w.subjects["principal"], w.subjects["second"] = cards.head, w.principal("wakil")
	w.exec(`UPDATE roster.homeroom_assignment SET effective_from='2027-01-04' WHERE unit_id=$1`, w.unit)
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('attendance.daily_register',$1,true)`, w.unit)
	w.policy("calendar_confirmed", `{"boolean":true}`, "2027-02-08")
	return w
}

// enter submits a class day with the given status of each pupil, present unless named.
func (w reviewWorld) enter(who, class, day string, pupils []string, away map[string]string) map[string]any {
	w.t.Helper()
	p := w.preview(who, class, day)
	body := w.body(class, day, p["basis"], "", w.marks(pupils, away)...)
	return w.must(w.call(w.subjects[who], "POST", "/attendance/registers", body), 201)
}

func (w reviewWorld) marks(pupils []string, away map[string]string) []string {
	marks := make([]string, len(pupils))
	for i, p := range pupils {
		status := away[p]
		if status == "" {
			status = "hadir"
		}
		marks[i] = w.mark(p, status, false)
	}
	return marks
}

// propose asks for a change of the register the class has on a day now.
func (w reviewWorld) propose(who, class, day, kind, reason string, marks []string, key ...string) *httptest.ResponseRecorder {
	w.t.Helper()
	p := w.preview(who, class, day)
	current, ok := p["accepted"].(map[string]any)
	if !ok {
		current, _ = p["setAside"].(map[string]any)
	}
	body := w.body(class, day, p["basis"], `,"kind":"`+kind+`","reason":"`+reason+`"`, marks...)
	headers := []string{"If-Match", match(current)}
	if len(key) > 0 {
		headers = append(headers, "Idempotency-Key", key[0])
	}
	return w.call(w.subjects[who], "POST", "/attendance/registers/"+fmt.Sprint(current["id"])+"/correction-requests", body, headers...)
}

func (w reviewWorld) decide(who string, request map[string]any, decision string, headers ...string) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.call(w.subjects[who], "POST", "/attendance/correction-requests/"+fmt.Sprint(request["id"])+"/decide",
		`{"decision":"`+decision+`","reason":"reviewed_evidence"}`, append([]string{"If-Match", match(request)}, headers...)...)
}

func (w reviewWorld) recap(who, class, purpose string) map[string]map[string]any {
	w.t.Helper()
	out := w.must(w.call(w.subjects[who], "GET", "/attendance/semester-recaps?semesterId="+w.cards.semester+"&classGroupId="+w.classes[class].String()+"&purpose="+purpose, ""), 200)
	pupils := map[string]map[string]any{}
	for name, id := range w.students {
		for _, row := range rows(out, "items") {
			if row["studentId"] == id.String() {
				pupils[name] = row
			}
		}
	}
	return pupils
}

func (w reviewWorld) held(who string) []map[string]any {
	w.t.Helper()
	return rows(w.must(w.call(w.subjects[who], "GET", "/attendance/held-registers?semesterId="+w.cards.semester, ""), 200), "items")
}

func totals(t *testing.T, name string, row map[string]any, want map[string]any) {
	t.Helper()
	for key, v := range want {
		if n, ok := v.(int); ok {
			v = float64(n)
		}
		if row[key] != v {
			t.Errorf("%s: %s = %v, want %v (%v)", name, key, row[key], v, row)
		}
	}
}

// TestSemesterRecapAndReview walks a week of one class into the recap, a late correction and two held registers
// (FR-003, FR-004, FR-006, FR-012, FR-013).
func TestSemesterRecapAndReview(t *testing.T) {
	t.Parallel()
	w := newReviewWorld(t)
	seven := []string{"a1", "a2", "desk"}
	w.enter("principal", "homeroom_a", "2027-02-08", seven, map[string]string{"a1": "sakit"})
	w.enter("principal", "homeroom_a", "2027-02-09", seven, map[string]string{"a2": "alpa"})
	w.enter("homeroom_a", "homeroom_a", "2027-02-10", seven, map[string]string{"a1": "izin"})
	w.enter("homeroom_a", "homeroom_a", "2027-02-11", seven, nil)
	w.enter("homeroom_a", "homeroom_a", "2027-02-12", seven, nil)

	// The recap and the report card count the same days.
	recap := w.recap("homeroom_a", "homeroom_a", "view")
	totals(t, "a1", recap["a1"], map[string]any{"expected": 5, "recorded": 5, "hadir": 3, "sakit": 1, "izin": 1, "alpa": 0, "missing": 0, "held": 0, "complete": true})
	totals(t, "a2", recap["a2"], map[string]any{"alpa": 1, "complete": true})
	sheet := w.must(w.call(w.subjects["homeroom_a"], "GET", w.cards.report(), ""), 200)
	for _, pupil := range rows(sheet, "pupils") {
		for name, id := range w.students {
			if pupil["studentId"] != id.String() {
				continue
			}
			register, _ := pupil["register"].(map[string]any)
			totals(t, "report card of "+name, register, map[string]any{"sick": recap[name]["sakit"], "excused": recap[name]["izin"], "unexcused": recap[name]["alpa"]})
		}
	}
	const recapPath = "/attendance/semester-recaps?semesterId="
	w.refused(w.call(w.subjects["homeroom_b"], "GET", recapPath+w.cards.semester+"&classGroupId="+w.classes["homeroom_a"].String(), ""), 404, "attendance-class-unknown")
	w.refused(w.call(w.subjects["operator"], "GET", recapPath+w.cards.semester+"&classGroupId="+w.classes["homeroom_a"].String(), ""), 404, "attendance-class-unknown")
	w.recap("principal", "homeroom_a", "export")
	if n := w.count(`SELECT count(*) FROM audit.read_entry WHERE unit_id=$1 AND operation='listAttendanceSemesterRecaps' AND purpose='export'`, w.unit); n != 1 {
		t.Errorf("an export is read as an export: %d", n)
	}

	// Within the window the register is corrected directly, so there is nothing to ask for.
	amended := w.marks(seven, map[string]string{"a1": "izin"})
	w.refused(w.propose("homeroom_a", "homeroom_a", "2027-02-12", "amend", "guardian_confirmation", amended), 409, "attendance-window-open")

	w.cards.clock.now = time.Date(2027, 2, 22, 3, 0, 0, 0, time.UTC)
	first := w.propose("homeroom_a", "homeroom_a", "2027-02-12", "amend", "guardian_confirmation", amended, "ask")
	request := w.must(first, 201)
	totals(t, "request", request, map[string]any{"status": "pending", "version": 1, "mine": true, "kind": "amend"})
	if again := w.propose("homeroom_a", "homeroom_a", "2027-02-12", "amend", "guardian_confirmation", amended, "ask"); again.Header().Get("Idempotent-Replayed") != "true" || w.must(again, 201)["id"] != request["id"] {
		t.Errorf("a retry must return the same request: %d %s", again.Code, again.Body)
	}
	w.refused(w.propose("homeroom_a", "homeroom_a", "2027-02-12", "amend", "entry_error", amended), 409, "attendance-request-pending")
	if rec := w.decide("homeroom_a", request, "approve"); rec.Code != 403 {
		t.Errorf("a homeroom teacher decided: %d", rec.Code)
	}
	if p := w.preview("principal", "homeroom_a", "2027-02-12"); p["pending"] == nil || p["editable"] != false {
		t.Errorf("preview with a waiting request: %v", p)
	}
	totals(t, "before approval", w.recap("principal", "homeroom_a", "view")["a1"], map[string]any{"izin": 1})

	approved := w.decide("principal", request, "approve", "Idempotency-Key", "yes")
	totals(t, "approved", w.must(approved, 200), map[string]any{"status": "approved", "version": 2, "mine": false})
	if again := w.decide("principal", request, "approve", "Idempotency-Key", "yes"); again.Code != 200 || again.Header().Get("Idempotent-Replayed") != "true" {
		t.Errorf("a repeated decision: %d %s", again.Code, again.Body)
	}
	totals(t, "after approval", w.recap("principal", "homeroom_a", "view")["a1"], map[string]any{"izin": 2, "hadir": 2})
	if n := w.count(`SELECT count(*) FROM attendance.register_revision WHERE unit_id=$1 AND school_day='2027-02-12' AND (revision=1 AND marks::text !~ 'izin' OR revision=2 AND marks::text ~ 'izin')`, w.unit); n != 2 {
		t.Errorf("revisions kept: %d", n)
	}

	// Whoever asked never decides.
	own := w.must(w.propose("principal", "homeroom_a", "2027-02-11", "amend", "entry_error", amended), 201)
	w.refused(w.decide("principal", own, "approve"), 409, "attendance-maker-checker")
	totals(t, "rejected", w.must(w.decide("second", own, "reject"), 200), map[string]any{"status": "rejected"})
	w.refused(w.decide("second", own, "approve"), 409, "attendance-request-decided")

	// A pupil who changed class keeps the days of both, and the registers that still name them are held.
	enrolment := ""
	if err := w.db.Owner.QueryRow(t.Context(), `SELECT id::text FROM roster.enrolment WHERE unit_id=$1 AND student_id=$2`, w.unit, w.students["a1"]).Scan(&enrolment); err != nil {
		t.Fatal(err)
	}
	w.must(w.call(w.subjects["operator"], "POST", "/roster/enrolments/"+enrolment+"/move",
		fmt.Sprintf(`{"classGroupId":"%s","effectiveFrom":"2027-02-11"}`, w.classes["homeroom_b"]), "If-Match", `"1"`), 200)
	w.enter("principal", "homeroom_b", "2027-02-12", []string{"a1", "b1"}, map[string]string{"a1": "alpa"})

	if got := w.held("principal"); len(got) != 2 || got[0]["day"] != "2027-02-12" || got[0]["state"] != "held" {
		t.Fatalf("held days: %v", got)
	}
	if got := w.held("homeroom_b"); len(got) != 0 {
		t.Errorf("another class's teacher sees %v", got)
	}
	moved := w.recap("principal", "homeroom_b", "view")["a1"]
	totals(t, "moved pupil", moved, map[string]any{"sakit": 1, "izin": 1, "alpa": 1, "complete": false})
	stayed := w.recap("principal", "homeroom_a", "view")
	if stayed["a1"] != nil {
		t.Error("the moved pupil is still in the old class")
	}
	totals(t, "held is not an absence", stayed["a2"], map[string]any{"alpa": 1, "held": 2, "sakit": 0, "izin": 0, "complete": false})

	remaining := []string{"a2", "desk"}
	w.refused(w.propose("homeroom_a", "homeroom_a", "2027-02-10", "rebase", "roster_change", w.marks(seven, nil)), 409, "attendance-not-held")
	rebase := w.must(w.propose("homeroom_a", "homeroom_a", "2027-02-12", "rebase", "roster_change", w.marks(remaining, map[string]string{"desk": "sakit"})), 201)
	totals(t, "rebase", w.must(w.decide("principal", rebase, "approve"), 200), map[string]any{"status": "approved"})
	void := w.must(w.propose("principal", "homeroom_a", "2027-02-11", "void", "roster_change", nil), 201)
	totals(t, "void", w.must(w.decide("second", void, "approve"), 200), map[string]any{"status": "approved"})
	if got := w.held("principal"); len(got) != 1 || got[0]["state"] != "voided" {
		t.Fatalf("after review: %v", got)
	}
	p := w.preview("homeroom_a", "homeroom_a", "2027-02-11")
	if p["voided"] != true || p["editable"] != false || p["accepted"] != nil || p["setAside"] == nil {
		t.Errorf("voided preview: %v", p)
	}
	stayed = w.recap("principal", "homeroom_a", "view")
	totals(t, "voided is missing", stayed["desk"], map[string]any{"sakit": 1, "held": 0, "alpa": 0})

	// A request the facts have overtaken applies nothing.
	late := w.must(w.propose("principal", "homeroom_a", "2027-02-08", "amend", "entry_error", w.marks(seven, nil)), 201)
	w.policy("holidays", `{"dates":["2027-02-08"]}`, "2027-02-08")
	totals(t, "overtaken", w.must(w.decide("second", late, "approve"), 200), map[string]any{"status": "stale"})
	if n := w.count(`SELECT count(*) FROM attendance.register_revision WHERE unit_id=$1 AND school_day='2027-02-08'`, w.unit); n != 1 {
		t.Errorf("a stale request added a revision: %d", n)
	}

	// Each write and each read of a recap is in the audit log, without marks.
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE unit_id=$1 AND action LIKE 'attendance.correction_request.%'`, w.unit); n != 10 {
		t.Errorf("audit entries of requests: %d", n)
	}
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE unit_id=$1 AND action LIKE 'attendance.%' AND (changes::text ~ 'hadir|sakit|izin|alpa' OR note ~ 'hadir|sakit|izin|alpa')`, w.unit); n != 0 {
		t.Errorf("marks in the audit log: %d", n)
	}
}

// TestFoundationAttendanceCoverage shows the board how complete a month is, and nothing about a pupil (FR-007, BR-007).
func TestFoundationAttendanceCoverage(t *testing.T) {
	t.Parallel()
	w := newAttendanceWorld(t)
	w.policy("calendar_confirmed", `{"boolean":true}`, "2027-01-04")
	board, read := coverageBoard(t, w)
	only := func(month string) map[string]any {
		t.Helper()
		out := w.must(read(board.String(), month), 200)
		items := rows(out, "items")
		if len(items) != 1 {
			t.Fatalf("%s: %v", month, out)
		}
		return items[0]
	}

	// Four pupils are too few to describe.
	totals(t, "four pupils", only("2027-01"), map[string]any{"coverage": "suppressed", "expected": nil})
	// February shows from 7 March.
	totals(t, "February", only("2027-02"), map[string]any{"coverage": "pending", "missing": nil})
	w.refused(read(board.String(), "2027-03"), 422, "attendance-month-closed")
	for _, who := range []string{"principal", "operator", "homeroom_a"} {
		if rec := read(w.subjects[who], "2027-01"); rec.Code != 403 {
			t.Errorf("%s read the foundation's coverage: %d", who, rec.Code)
		}
	}

	var semester string
	if err := w.db.Owner.QueryRow(t.Context(), `SELECT id::text FROM roster.semester WHERE unit_id=$1 AND number=2`, w.unit).Scan(&semester); err != nil {
		t.Fatal(err)
	}
	student := w.id(w.must(w.call(w.subjects["operator"], "POST", "/people/students", `{"fullName":"Siswa b2","nis":"1b2","gender":"male","birthDate":"2012-03-04","admission":{"kind":"new"}}`), 201))
	w.must(w.call(w.subjects["operator"], "POST", "/roster/enrolments",
		fmt.Sprintf(`{"studentId":"%s","semesterId":"%s","classGroupId":"%s","effectiveFrom":"2027-01-04"}`, student, semester, w.classes["homeroom_b"])), 201)
	// 4 to 31 January holds 24 school days of five pupils.
	got := only("2027-01")
	totals(t, "five pupils", got, map[string]any{"coverage": "released", "expected": 120, "recorded": 0, "missing": 120, "held": 0})
	for _, key := range []string{"hadir", "sakit", "izin", "alpa", "items", "pupils"} {
		if _, ok := got[key]; ok {
			t.Errorf("the board sees %q", key)
		}
	}

	// Another school, because a flag already read is cached for a minute.
	off := newAttendanceWorld(t)
	off.exec(`UPDATE flag.feature_flags SET enabled=false WHERE key='attendance.daily_register' AND unit_id=$1`, off.unit)
	other, readOff := coverageBoard(t, off)
	items := rows(off.must(readOff(other.String(), "2027-01"), 200), "items")
	if len(items) != 1 {
		t.Fatalf("switched off: %v", items)
	}
	totals(t, "switched off", items[0], map[string]any{"coverage": "off", "expected": nil})
}

// coverageBoard adds a board member of the unit's foundation and returns how they read a month.
func coverageBoard(t *testing.T, w attendanceWorld) (value.ID, func(who, month string) *httptest.ResponseRecorder) {
	t.Helper()
	var foundation string
	if err := w.db.Owner.QueryRow(t.Context(), `SELECT foundation_id::text FROM auth.account WHERE id=$1`, w.subjects["treasurer"]).Scan(&foundation); err != nil {
		t.Fatal(err)
	}
	board := value.NewID()
	w.exec(`INSERT INTO auth.account(id,clerk_user_id,kind,foundation_id) VALUES ($1,$2,'board',$3)`, board, board.String(), foundation)
	w.exec(`INSERT INTO access.membership(unit_id,account_id,foundation_id,read_only) VALUES ($1,$2,$3,true)`, w.unit, board, foundation)
	w.exec(`INSERT INTO access.membership_role(unit_id,account_id,role) VALUES ($1,$2,'foundation_board')`, w.unit, board)
	return board, func(who, month string) *httptest.ResponseRecorder {
		return w.call(who, "GET", "/attendance/foundation/monthly-reports?month="+month, "", tenancy.FoundationHeader, foundation)
	}
}

// TestOnePersonNeverDecidesTheirOwnRequest: two accounts of one person count as one (spec 0022).
func TestOnePersonNeverDecidesTheirOwnRequest(t *testing.T) {
	t.Parallel()
	w := newReviewWorld(t)
	seven := []string{"a1", "a2", "desk"}
	w.enter("principal", "homeroom_a", "2027-02-08", seven, nil)
	w.cards.clock.now = time.Date(2027, 2, 22, 3, 0, 0, 0, time.UTC)
	request := w.must(w.propose("principal", "homeroom_a", "2027-02-08", "amend", "entry_error", w.marks(seven, map[string]string{"a1": "izin"})), 201)

	// The platform refuses a second account for one staff record, whatever its status.
	_, err := w.db.Owner.Exec(t.Context(), `INSERT INTO auth.account(id,clerk_user_id,kind,staff_id,foundation_id)
 SELECT $1,$2,'staff',staff_id,foundation_id FROM auth.account WHERE id=$3`, value.NewID(), value.NewID().String(), w.subjects["principal"])
	var refused *pgconn.PgError
	if !errors.As(err, &refused) || refused.ConstraintName != "account_staff" {
		t.Fatalf("a second account for one staff record: %v", err)
	}

	// Should a staff record ever move to another account, its request still is that person's own.
	w.exec(`UPDATE attendance.correction_request SET maker_staff_id=(SELECT staff_id FROM auth.account WHERE id=$1) WHERE id=$2`, w.subjects["second"], request["id"])
	listed := rows(w.must(w.call(w.subjects["second"], "GET", "/attendance/correction-requests?status=pending", ""), 200), "items")
	if len(listed) != 1 || listed[0]["mine"] != true {
		t.Errorf("the person's own request: %v", listed)
	}
	w.refused(w.decide("second", request, "approve"), 409, "attendance-maker-checker")
}
