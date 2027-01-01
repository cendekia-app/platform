//go:build integration

package integration

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/flag"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/auth"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

// reviewWorld is the report card school keeping the daily register, its calendar confirmed from Monday 8 February 2027.
type reviewWorld struct {
	attendanceWorld
	cards reportWorld
	pool  *pgxpool.Pool
}

func newReviewWorld(t *testing.T) reviewWorld {
	t.Helper()
	return reviewStarting(t, time.Date(2027, 2, 8, 3, 0, 0, 0, time.UTC))
}

func reviewStarting(t *testing.T, first time.Time) reviewWorld {
	t.Helper()
	start := time.Date(2027, 1, 4, 3, 0, 0, 0, time.UTC)
	return reviewSchool(savingsWorldAt(t, nil, start, "academic", "grading", "attendance"), first)
}

func reviewSchool(school *savingsWorld, first time.Time) reviewWorld {
	school.t.Helper()
	cards := reportWorldFor(school)
	w := reviewWorld{attendanceWorld{cards.savingsWorld}, cards, cards.app()}
	w.subjects["principal"], w.subjects["second"] = cards.head, w.principal("wakil")
	attendanceFlag(w.savingsWorld, "attendance.daily_register", true)
	now := w.clock.now
	w.clock.now = first
	w.confirmCalendar(first.Format(time.DateOnly), true)
	w.clock.now = now
	return w
}

func (w reviewWorld) readCount(query string) int {
	w.t.Helper()
	ctx := tenancy.With(w.t.Context(), tenancy.Scope{Unit: w.unit, Subject: w.cards.head})
	var n int
	if err := db.InTenantTx(ctx, w.pool, "count attendance evidence", func(tx db.TenantTx) error {
		return tx.QueryRow(ctx, query).Scan(&n)
	}); err != nil {
		w.t.Fatal(err)
	}
	return n
}

func attendanceConsole(w *savingsWorld, run func(context.Context, pgx.Tx) error) {
	w.t.Helper()
	ctx := tenancy.WithConsole(w.t.Context())
	console, err := db.OpenConsolePool(ctx, w.db.ConsoleURL, 1)
	if err != nil {
		w.t.Fatal(err)
	}
	defer console.Pool.Close()
	if err := db.InConsoleTx(ctx, console.Pool, func(tx pgx.Tx) error { return run(ctx, tx) }); err != nil {
		w.t.Fatal(err)
	}
}

func attendanceFlag(w *savingsWorld, key string, enabled bool) {
	w.t.Helper()
	admin := flag.NewAdmin()
	attendanceConsole(w, func(ctx context.Context, tx pgx.Tx) error {
		current, _, err := admin.ListValues(ctx, tx, flag.ValueFilter{Key: key, UnitID: &w.unit}, "", 1)
		if err != nil {
			return err
		}
		if len(current) == 0 {
			_, err = admin.Create(ctx, tx, key, &w.unit, enabled, "console", "Attendance test setup")
		} else {
			_, _, err = admin.Update(ctx, tx, current[0].ID, current[0].Version, enabled, "console", "Attendance test setup")
		}
		return err
	})
}

func (w reviewWorld) calendarProposal(date string, confirmed bool) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.call(w.subjects["operator"], "POST", "/setting/policy-changes", fmt.Sprintf(`{"key":"attendance.calendar_confirmed","value":{"boolean":%t},"effectiveFrom":%q,"reason":"Kalender sekolah"}`, confirmed, date))
}

func (w reviewWorld) confirmCalendar(date string, confirmed bool) {
	w.t.Helper()
	id := w.id(w.must(w.calendarProposal(date, confirmed), 201))
	w.must(w.call(w.cards.head, "POST", "/setting/policy-changes/"+id.String()+"/approve", `{}`), 200)
}

func (w reviewWorld) withdrawPupil(name, day string) {
	w.t.Helper()
	w.must(w.call(w.subjects["operator"], "POST", "/people/students/"+w.students[name].String()+"/withdraw",
		fmt.Sprintf(`{"effectiveOn":%q,"reason":"moved_away"}`, day), "If-Match", `"1"`), 200)
	pool, err := pgxpool.New(w.t.Context(), w.db.WorkerURL)
	if err != nil {
		w.t.Fatal(err)
	}
	defer pool.Close()
	relay := event.Relay{Pool: pool, Bus: w.bus, Schemas: []string{"people"}, Log: slog.New(slog.DiscardHandler)}
	if _, err := relay.RunOnce(w.t.Context()); err != nil {
		w.t.Fatal(err)
	}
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

// recapClasses names the classes a person may pick a recap of; each row holds a name and an ID, nothing more.
func (w reviewWorld) recapClasses(who string) []string {
	w.t.Helper()
	response := w.call(w.subjects[who], "GET", "/attendance/semester-recaps/classes?semesterId="+w.cards.semester, "")
	if response.Header().Get("Cache-Control") != "private, no-store" {
		w.t.Error("recap class list must not be cached")
	}
	items := rows(w.must(response, 200), "items")
	names := make([]string, 0, len(items))
	for _, row := range items {
		if len(row) != 2 || row["id"] == nil {
			w.t.Errorf("a class to pick shows %v", row)
		}
		names = append(names, fmt.Sprint(row["name"]))
	}
	return names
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
	report := rows(sheet, "items")
	want := []string{w.students["a1"].String(), w.students["a2"].String(), w.students["desk"].String()}
	got := make([]string, len(report))
	for i, pupil := range report {
		got[i] = fmt.Sprint(pupil["studentId"])
	}
	slices.Sort(want)
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Fatal("report card must include exactly the three pupils of the class")
	}
	for _, pupil := range report {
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
	// An operator reads the recap of every class (0005), and nothing of the registers behind it.
	totals(t, "operator, 7A", w.recap("operator", "homeroom_a", "view")["a1"], map[string]any{"sakit": 1, "izin": 1, "complete": true})
	if len(w.recap("operator", "homeroom_b", "view")) != 1 {
		t.Error("the operator lost the other class")
	}
	for _, path := range []string{"/attendance/held-registers?semesterId=" + w.cards.semester, "/attendance/correction-requests", "/attendance/classes",
		"/attendance/class-groups/" + w.cards.classA + "/register-preview?day=2027-02-08"} {
		if rec := w.call(w.subjects["operator"], "GET", path, ""); rec.Code != 403 {
			t.Errorf("the operator opened %s: %d", path, rec.Code)
		}
	}
	register := value.NewID().String()
	for path, body := range map[string]string{
		"/attendance/registers":                                      w.body("homeroom_a", "2027-02-12", strings.Repeat("0", 64), "", w.marks(seven, nil)...),
		"/attendance/registers/" + register + "/corrections":         w.body("homeroom_a", "2027-02-12", strings.Repeat("0", 64), `,"reason":"entry_error"`, w.marks(seven, nil)...),
		"/attendance/registers/" + register + "/correction-requests": w.body("homeroom_a", "2027-02-12", strings.Repeat("0", 64), `,"kind":"amend","reason":"entry_error"`, w.marks(seven, nil)...),
		"/attendance/correction-requests/" + register + "/decide":    `{"decision":"approve","reason":"reviewed_evidence"}`,
	} {
		if rec := w.call(w.subjects["operator"], "POST", path, body, "If-Match", `"1"`); rec.Code != 403 {
			t.Errorf("the operator wrote to %s: %d", path, rec.Code)
		}
	}
	for who, want := range map[string][]string{"principal": {"7A", "7B"}, "operator": {"7A", "7B"}, "homeroom_a": {"7A"}, "homeroom_b": {"7B"}} {
		if got := w.recapClasses(who); !slices.Equal(got, want) {
			t.Errorf("%s picks from %v, want %v", who, got, want)
		}
	}
	for _, who := range []string{"teller", "treasurer"} {
		if rec := w.call(w.subjects[who], "GET", "/attendance/semester-recaps/classes?semesterId="+w.cards.semester, ""); rec.Code != 403 {
			t.Errorf("%s listed the classes: %d", who, rec.Code)
		}
		if rec := w.call(w.subjects[who], "GET", recapPath+w.cards.semester+"&classGroupId="+w.cards.classA, ""); rec.Code != 403 {
			t.Errorf("%s read a recap: %d", who, rec.Code)
		}
	}
	w.recap("principal", "homeroom_a", "export")
	if n := w.readCount(`SELECT count(*) FROM audit.read_entry WHERE operation='listAttendanceSemesterRecaps' AND purpose='export'`); n != 1 {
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
	if n := w.readCount(`SELECT count(*) FROM attendance.register_revision WHERE school_day='2027-02-12' AND (revision=1 AND marks::text !~ 'izin' OR revision=2 AND marks::text ~ 'izin')`); n != 2 {
		t.Errorf("revisions kept: %d", n)
	}

	// Whoever asked never decides.
	own := w.must(w.propose("principal", "homeroom_a", "2027-02-11", "amend", "entry_error", amended), 201)
	w.refused(w.decide("principal", own, "approve"), 422, "same-person-refused")
	w.refused(w.decide("principal", own, "reject"), 422, "same-person-refused")
	totals(t, "rejected", w.must(w.decide("second", own, "reject"), 200), map[string]any{"status": "rejected"})
	w.refused(w.decide("second", own, "approve"), 409, "attendance-request-decided")

	// A pupil who changed class keeps the days of both, and the registers that still name them are held.
	enrolment := w.enrolments["a1"].String()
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
	// The principal reviewing the held register sees by name who is no longer in the class.
	if left := rows(w.preview("principal", "homeroom_a", "2027-02-12"), "departed"); len(left) != 1 || left[0]["id"] != w.students["a1"].String() || left[0]["name"] != "Siswa a1" {
		t.Errorf("departed pupils: %v", left)
	}
	if left := rows(w.preview("principal", "homeroom_a", "2027-02-10"), "departed"); len(left) != 0 {
		t.Errorf("nobody left before the move: %v", left)
	}
	if left := rows(w.preview("homeroom_a", "homeroom_a", "2027-02-12"), "departed"); len(left) != 0 {
		t.Error("the teacher sees a former pupil's name")
	}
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
	if n := w.readCount(`SELECT count(*) FROM attendance.register_revision WHERE school_day='2027-02-08'`); n != 1 {
		t.Errorf("a stale request added a revision: %d", n)
	}

	// Each write and each read of a recap is in the audit log, without marks.
	if n := w.readCount(`SELECT count(*) FROM audit.entry WHERE action LIKE 'attendance.correction_request.%'`); n != 10 {
		t.Errorf("audit entries of requests: %d", n)
	}
	if n := w.readCount(`SELECT count(*) FROM audit.entry WHERE action LIKE 'attendance.%' AND (changes::text ~ 'hadir|sakit|izin|alpa' OR note ~ 'hadir|sakit|izin|alpa')`); n != 0 {
		t.Errorf("marks in the audit log: %d", n)
	}
}

// TestFoundationAttendanceCoverage shows the board how complete a month is, and nothing about a pupil (FR-007, BR-007).
func TestFoundationAttendanceCoverage(t *testing.T) {
	t.Parallel()
	w := reviewStarting(t, time.Date(2027, 1, 4, 3, 0, 0, 0, time.UTC)).attendanceWorld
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

	semester := w.semesterID.String()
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
	attendanceFlag(off.savingsWorld, "attendance.daily_register", false)
	other, readOff := coverageBoard(t, off)
	items := rows(off.must(readOff(other.String(), "2027-01"), 200), "items")
	if len(items) != 1 {
		t.Fatalf("switched off: %v", items)
	}
	totals(t, "switched off", items[0], map[string]any{"coverage": "off", "expected": nil})

	openNextAttendanceYear(w)
	totals(t, "previous January", only("2027-01"), map[string]any{"coverage": "released", "expected": 120, "missing": 120})
}

func openNextAttendanceYear(w attendanceWorld) {
	w.t.Helper()
	office := w.subjects["operator"]
	cards := reportWorld{savingsWorld: w.savingsWorld}
	w.clock.now = time.Date(2027, 6, 30, 3, 0, 0, 0, time.UTC)
	plan := w.must(w.call(office, "POST", "/roster/year-rollovers", fmt.Sprintf(`{"sourceYearId":"%s"}`, w.yearID)), 201)
	path := "/roster/year-rollovers/" + w.id(plan).String()
	next := w.must(w.call(office, "GET", "/roster/class-groups?schoolYearId="+fmt.Sprint(plan["targetYearId"]), ""), 200)
	for _, group := range rows(plan, "classes") {
		if group["pupils"] == float64(0) {
			continue
		}
		target := ""
		for _, copy := range rows(next, "items") {
			if copy["name"] == group["name"] {
				target = w.id(copy).String()
			}
		}
		if target == "" {
			w.t.Fatal("missing next-year class")
		}
		body := fmt.Sprintf(`{"sourceClassGroupId":"%v","outcome":"repeat","targetClassGroupId":"%s","reason":"continued_learning","decisionReference":"SK-1"}`, group["classGroupId"], target)
		w.must(cards.write(office, "POST", path, "/decisions", body), 200)
	}
	w.must(cards.write(office, "POST", path, "/submit", ""), 200)
	w.clock.now = time.Date(2027, 7, 15, 3, 0, 0, 0, time.UTC)
	w.must(cards.write(w.subjects["principal"], "POST", path, "/lock", `{"approvalReference":"SK-9","acknowledgeWarnings":true}`), 200)
}

func TestRecapHoldsAnAcceptedDayUntilVoid(t *testing.T) {
	t.Parallel()
	w := newReviewWorld(t)
	seven := []string{"a1", "a2", "desk"}
	for _, day := range []string{"2027-02-08", "2027-02-09", "2027-02-10", "2027-02-11", "2027-02-12"} {
		w.enter("principal", "homeroom_a", day, seven, map[string]string{"a1": "sakit"})
	}
	const day = "2027-02-12"
	w.policy("holidays", `{"dates":["2027-02-12"]}`, day)
	if held := w.held("principal"); len(held) != 1 || held[0]["day"] != day {
		t.Fatal("closed register not under review")
	}
	totals(t, "awaiting review", w.recap("principal", "homeroom_a", "export")["a1"], map[string]any{"expected": 5, "recorded": 4, "held": 1, "missing": 0, "sakit": 4, "complete": false})
	totals(t, "other class", w.recap("principal", "homeroom_b", "view")["b1"], map[string]any{"expected": 4, "held": 0, "missing": 4})
	request := w.must(w.propose("principal", "homeroom_a", day, "void", "calendar_change", nil), 201)
	w.must(w.decide("second", request, "approve"), 200)
	totals(t, "voided holiday", w.recap("principal", "homeroom_a", "view")["a1"], map[string]any{"expected": 4, "recorded": 4, "held": 0, "missing": 0, "sakit": 4, "complete": true})
}

func TestAttendanceCalendarReconfirmation(t *testing.T) {
	t.Parallel()
	w := newReviewWorld(t)
	const day = "2027-02-12"
	group := "homeroom_a"
	seven := []string{"a1", "a2", "desk"}
	w.enter("principal", group, "2027-02-11", seven, map[string]string{"a1": "sakit"})
	register := w.enter("principal", group, day, seven, map[string]string{"a1": "alpa"})
	original := w.preview("principal", group, day)
	blocked := func() {
		t.Helper()
		w.refused(w.call(w.cards.head, "GET", "/attendance/class-groups/"+w.cards.classA+"/register-preview?day="+day, ""), 409, "attendance-calendar-unconfirmed")
		void := w.body(group, day, original["basis"], `,"kind":"void","reason":"calendar_change"`)
		w.refused(w.call(w.cards.head, "POST", "/attendance/registers/"+fmt.Sprint(register["id"])+"/correction-requests", void, "If-Match", `"1"`), 409, "attendance-calendar-unconfirmed")
		for _, who := range []string{"principal", "operator", group} {
			totals(t, who, w.recap(who, group, "view")["a1"], map[string]any{"held": 1, "complete": false})
		}
	}
	w.confirmCalendar(day, false)
	blocked()
	path := "/attendance/semester-recaps?semesterId=" + w.cards.semester + "&classGroupId=" + w.cards.classA
	history := func(who string) []map[string]any {
		return rows(w.must(w.call(w.subjects[who], "GET", path+"&purpose=view", ""), 200), "unconfirmedDays")
	}
	if len(history("operator")) != 0 {
		t.Fatal("same-day register exposed as history")
	}
	w.confirmCalendar(day, true)
	if w.preview("principal", group, day)["accepted"] == nil {
		t.Fatal("same-day reconfirmation did not restore the recorded day")
	}
	totals(t, "restored", w.recap("operator", group, "view")["a1"], map[string]any{"recorded": 2, "alpa": 1})
	w.confirmCalendar(day, false)
	w.clock.now = w.clock.now.AddDate(0, 0, 1)
	w.refused(w.calendarProposal(day, true), 422, "effective-date-passed")
	w.confirmCalendar("2027-02-13", true)
	blocked()
	for _, who := range []string{"operator", "principal", group} {
		days := history(who)
		if len(days) != 1 || days[0]["day"] != day || len(days[0]) != 2 {
			t.Fatalf("%s: missing read-only history: %v", who, days)
		}
		marks := rows(days[0], "marks")
		if len(marks) != 3 || !slices.ContainsFunc(marks, func(m map[string]any) bool {
			return m["studentId"] == w.students["a1"].String() && m["status"] == "alpa" && m["name"] != "" && len(m) == 4
		}) {
			t.Fatalf("%s: original marks missing", who)
		}
		totals(t, who, w.recap(who, group, "view")["a1"], map[string]any{"recorded": 1, "sakit": 1, "alpa": 0, "held": 1, "complete": false})
	}
	if len(rows(w.must(w.call(w.cards.head, "GET", path+"&purpose=export", ""), 200), "unconfirmedDays")) != 0 {
		t.Fatal("historical marks leaked into export")
	}
	w.refused(w.call(w.subjects["homeroom_b"], "GET", path, ""), 404, "attendance-class-unknown")
	if w.call(w.subjects["teller"], "GET", path, "").Code != 403 {
		t.Fatal("unauthorized historical read")
	}
	entry := w.body(group, day, original["basis"], "", w.marks(seven, nil)...)
	w.refused(w.call(w.cards.head, "POST", "/attendance/registers", entry), 409, "attendance-calendar-unconfirmed")
	body := w.body(group, day, original["basis"], `,"reason":"entry_error"`, w.marks(seven, nil)...)
	w.refused(w.call(w.cards.head, "POST", "/attendance/registers/"+fmt.Sprint(register["id"])+"/corrections", body, "If-Match", `"1"`), 409, "attendance-calendar-unconfirmed")
	sheet := w.must(w.call(w.cards.home, "GET", w.cards.report(), ""), 200)
	found := false
	for _, pupil := range rows(sheet, "items") {
		if pupil["studentId"] == w.students["a1"].String() {
			found = true
			if pupil["register"] != nil {
				t.Fatal("incomplete attendance supplied official report-card counts")
			}
		}
	}
	if !found {
		t.Fatal("pupil missing from report card")
	}
	w.subjects["replacement"] = w.cards.member("replacement", "homeroom_teacher")
	w.must(w.call(w.cards.operator, "POST", "/roster/class-groups/"+w.cards.classA+"/homeroom",
		fmt.Sprintf(`{"staffId":"%s","effectiveFrom":"2027-02-13"}`, w.staff["replacement"]), "If-Match", `"1"`), 200)
	w.refused(w.call(w.cards.home, "GET", path, ""), 404, "attendance-class-unknown")
	if len(history("replacement")) != 0 {
		t.Fatal("new teacher saw marks from before their assignment")
	}
	openNextAttendanceYear(w.attendanceWorld)
	w.refused(w.call(w.cards.home, "GET", path, ""), 404, "attendance-class-unknown")
	w.refused(w.call(w.subjects["replacement"], "GET", path, ""), 404, "attendance-class-unknown")
	if len(history("operator")) != 1 || len(history("principal")) != 1 {
		t.Fatal("closed-year history missing")
	}
}

func TestAttendanceWithdrawalBlocksPendingApproval(t *testing.T) {
	t.Parallel()
	w := newReviewWorld(t)
	const day = "2027-02-12"
	w.enter("principal", "homeroom_a", day, []string{"a1", "a2", "desk"}, nil)
	w.policy("holidays", `{"dates":["2027-02-12"]}`, day)
	request := w.must(w.propose("principal", "homeroom_a", day, "void", "calendar_change", nil), 201)
	w.policy("calendar_confirmed", `{"boolean":false}`, day)
	w.clock.now = w.clock.now.AddDate(0, 0, 1)
	w.refused(w.decide("second", request, "approve"), 409, "attendance-calendar-unconfirmed")
	w.refused(w.decide("principal", request, "reject"), 422, "same-person-refused")
	totals(t, "rejection", w.must(w.decide("second", request, "reject"), 200), map[string]any{"status": "rejected"})
	totals(t, "unchanged", w.recap("operator", "homeroom_a", "view")["a1"], map[string]any{"held": 1, "recorded": 0, "complete": false})
}

func TestVoidedRegisterStopsLeaveCorrection(t *testing.T) {
	t.Parallel()
	family := newFamilyWorld(t, "academic", "grading", "attendance")
	w := reviewSchool(family.savingsWorld, family.clock.now)
	const day = "2027-02-12"
	attendanceFlag(w.savingsWorld, "attendance.leave_notices", true)
	family.openDoor()
	family.join("ibu", "a1")
	w.enter("homeroom_a", "homeroom_a", day, []string{"a1", "a2", "desk"}, map[string]string{"a1": "alpa"})
	w.must(family.away("ibu", "a1", "sakit", day, day), 201)
	check := func(want string) {
		t.Helper()
		items := rows(w.must(w.call(w.cards.home, "GET", classLeave, ""), 200), "items")
		if len(items) != 1 {
			t.Fatalf("got %d leave notices, want one", len(items))
		}
		if got := fmt.Sprint(items[0]["daysToCheck"]); got != want {
			t.Errorf("teacher's leave correction days: got %s, want %s", got, want)
		}
	}
	check("[" + day + "]")
	w.withdrawPupil("desk", day)
	request := w.must(w.propose("principal", "homeroom_a", day, "void", "roster_change", nil), 201)
	totals(t, "void", w.must(w.decide("second", request, "approve"), 200), map[string]any{"status": "approved"})
	totals(t, "preview", w.preview("homeroom_a", "homeroom_a", day), map[string]any{"voided": true, "editable": false})
	check("[]")
}

func TestOlderClosedYearRequestBeyondFirstPage(t *testing.T) {
	t.Parallel()
	w := newReviewWorld(t)
	seven := []string{"a1", "a2", "desk"}
	w.enter("principal", "homeroom_a", "2027-02-10", seven, nil)
	w.cards.clock.now = time.Date(2027, 2, 22, 3, 0, 0, 0, time.UTC)
	old := w.must(w.propose("homeroom_a", "homeroom_a", "2027-02-10", "amend", "entry_error", w.marks(seven, map[string]string{"a1": "izin"})), 201)
	ctx := tenancy.With(t.Context(), tenancy.Scope{Unit: w.unit, Subject: w.cards.head, Write: true})
	if err := db.InTenantTx(ctx, w.pool, "seed newer pending requests", func(tx db.TenantTx) error {
		_, err := tx.Exec(ctx, `INSERT INTO attendance.correction_request
 (id,register_id,class_group_id,school_day,semester_id,base_revision,kind,reason,basis,marks,maker_id,request_key,fingerprint,created_at)
 SELECT gen_random_uuid(),gen_random_uuid(),class_group_id,school_day,semester_id,base_revision,kind,reason,basis,marks,$1,
 'more-' || n,fingerprint,created_at + n * interval '1 second'
 FROM attendance.correction_request CROSS JOIN generate_series(1,200) n WHERE id=$2`, w.cards.head, old["id"])
		return err
	}); err != nil {
		t.Fatal(err)
	}
	openNextAttendanceYear(w.attendanceWorld)
	const path = "/attendance/correction-requests?status=pending&limit=200"
	first := w.must(w.call(w.cards.head, "GET", path, ""), 200)
	cursor, _ := first["nextCursor"].(string)
	if cursor == "" || len(rows(first, "items")) != 200 {
		t.Fatal("missing first page or cursor")
	}
	for _, item := range rows(first, "items") {
		totals(t, "newer requests", item, map[string]any{"mine": true, "yearClosed": true})
	}
	next := w.must(w.call(w.cards.head, "GET", path+"&cursor="+cursor, ""), 200)
	items := rows(next, "items")
	if len(items) != 1 || next["nextCursor"] != nil {
		t.Fatal("expected one final request")
	}
	totals(t, "older request", items[0], map[string]any{"id": old["id"], "mine": false, "yearClosed": true})
	totals(t, "decision", w.must(w.decide("principal", items[0], "reject"), 200), map[string]any{"status": "rejected"})
}

func TestAttendanceAfterRollover(t *testing.T) {
	t.Parallel()
	w := newReviewWorld(t)
	seven := []string{"a1", "a2", "desk"}
	w.enter("principal", "homeroom_a", "2027-02-08", seven, map[string]string{"a1": "sakit"})
	w.enter("principal", "homeroom_a", "2027-02-09", seven, nil)
	enrolment := w.enrolments["a1"].String()
	w.must(w.call(w.subjects["operator"], "POST", "/roster/enrolments/"+enrolment+"/move",
		fmt.Sprintf(`{"classGroupId":"%s","effectiveFrom":"2027-02-09"}`, w.classes["homeroom_b"]), "If-Match", `"1"`), 200)
	w.enter("principal", "homeroom_b", "2027-02-10", []string{"a1", "b1"}, map[string]string{"a1": "izin"})
	// A pupil who leaves keeps the days up to the last one, and is expected on none after it.
	w.withdrawPupil("desk", "2027-02-10")
	board, read := coverageBoard(t, w.attendanceWorld)
	openNextAttendanceYear(w.attendanceWorld)
	totals(t, "left mid-year", w.recap("principal", "homeroom_a", "view")["desk"], map[string]any{"expected": 2, "recorded": 1, "held": 1, "missing": 0})
	totals(t, "small school", rows(w.must(read(board.String(), "2027-02"), 200), "items")[0], map[string]any{"coverage": "suppressed", "expected": nil})
	totals(t, "both classes", w.recap("principal", "homeroom_b", "view")["a1"], map[string]any{"sakit": 1, "izin": 1, "recorded": 2})
	totals(t, "operator, closed year", w.recap("operator", "homeroom_b", "view")["a1"], map[string]any{"sakit": 1, "izin": 1, "recorded": 2})
	if got := w.held("principal"); len(got) != 1 || got[0]["day"] != "2027-02-09" {
		t.Error("the principal lost the held day")
	}
	for who, want := range map[string][]string{"principal": {"7A", "7B"}, "operator": {"7A", "7B"}, "homeroom_a": {}} {
		if got := w.recapClasses(who); !slices.Equal(got, want) {
			t.Errorf("%s picks from %v in a closed year, want %v", who, got, want)
		}
	}
	w.refused(w.call(w.cards.head, "GET", "/attendance/classes?day=2027-06-30", ""), 422, "attendance-semester-missing")
	path := "/attendance/semester-recaps?semesterId=" + w.cards.semester + "&classGroupId="
	w.refused(w.call(w.cards.home, "GET", path+w.cards.classA, ""), 404, "attendance-class-unknown")
	w.refused(w.call(w.cards.head, "GET", "/attendance/class-groups/"+w.cards.classA+"/register-preview?day=2027-02-08", ""), 422, "attendance-semester-missing")
	// Another school in the same database, with classes and pupils of its own.
	other := savingsWorldOn(t, w.db, "academic", "grading", "attendance")
	otherClass, otherSemester := other.classes["homeroom_a"].String(), other.semesterID.String()
	for _, who := range []string{"principal", "operator"} {
		w.refused(w.call(w.subjects[who], "GET", path+otherClass, ""), 404, "attendance-class-unknown")
		w.refused(w.call(w.subjects[who], "GET", "/attendance/semester-recaps?semesterId="+otherSemester+"&classGroupId="+otherClass, ""), 422, "attendance-semester-missing")
		w.refused(w.call(w.subjects[who], "GET", "/attendance/semester-recaps/classes?semesterId="+otherSemester, ""), 422, "attendance-semester-missing")
	}
	w.refused(w.call(w.cards.head, "GET", "/attendance/held-registers?semesterId="+otherSemester, ""), 422, "attendance-semester-missing")
	for _, who := range []string{"principal", "operator"} {
		if r := w.call(w.subjects[who], "GET", path+w.cards.classA, "", tenancy.Header, other.unit.String()); r.Code != 403 && r.Code != 404 {
			t.Errorf("%s in another school: %d", who, r.Code)
		}
	}
}

// TestClosedYearRequestIsOnlyRejected: a request that outlives its year can be cleared, and changes nothing.
func TestClosedYearRequestIsOnlyRejected(t *testing.T) {
	t.Parallel()
	w := newReviewWorld(t)
	seven := []string{"a1", "a2", "desk"}
	for _, day := range []string{"2027-02-10", "2027-02-11", "2027-02-12"} {
		w.enter("homeroom_a", "homeroom_a", day, seven, map[string]string{"a1": "sakit"})
	}
	w.cards.clock.now = time.Date(2027, 2, 22, 3, 0, 0, 0, time.UTC)
	changed := w.marks(seven, map[string]string{"a1": "izin"})
	asked := w.must(w.propose("homeroom_a", "homeroom_a", "2027-02-10", "amend", "guardian_confirmation", changed), 201)
	own := w.must(w.propose("principal", "homeroom_a", "2027-02-11", "amend", "entry_error", changed), 201)
	totals(t, "in an open year", asked, map[string]any{"yearClosed": false})
	// A pupil who leaves makes the last day held.
	w.withdrawPupil("desk", "2027-02-12")
	heldPath := "/attendance/held-registers?semesterId=" + w.cards.semester
	totals(t, "held, open year", w.must(w.call(w.subjects["principal"], "GET", heldPath, ""), 200), map[string]any{"yearClosed": false})
	basis := w.preview("principal", "homeroom_a", "2027-02-12")
	openNextAttendanceYear(w.attendanceWorld)

	state := func() string {
		t.Helper()
		var revisions string
		ctx := tenancy.With(t.Context(), tenancy.Scope{Unit: w.unit, Subject: w.cards.head})
		if err := db.InTenantTx(ctx, w.pool, "compare every register revision", func(tx db.TenantTx) error {
			return tx.QueryRow(ctx, `SELECT COALESCE(string_agg(r::text,'|' ORDER BY id,revision),'') FROM attendance.register_revision r`).Scan(&revisions)
		}); err != nil {
			t.Fatal(err)
		}
		sheet := w.must(w.call(w.cards.home, "GET", w.cards.report(), ""), 200)
		return fmt.Sprint(revisions, w.recap("principal", "homeroom_a", "view"), rows(sheet, "items"))
	}
	before := state()
	listed := rows(w.must(w.call(w.subjects["principal"], "GET", "/attendance/correction-requests?status=pending", ""), 200), "items")
	if len(listed) != 2 || listed[0]["yearClosed"] != true || listed[1]["yearClosed"] != true {
		t.Fatalf("waiting requests of a closed year: %v", listed)
	}
	held := w.must(w.call(w.subjects["principal"], "GET", heldPath, ""), 200)
	totals(t, "held, closed year", held, map[string]any{"yearClosed": true})
	if days := rows(held, "items"); len(days) != 1 || days[0]["day"] != "2027-02-12" {
		t.Errorf("held days of a closed year: %v", days)
	}
	if days := w.held("homeroom_a"); len(days) != 0 {
		t.Errorf("a former homeroom teacher sees %v", days)
	}

	// Nothing of a closed year is approved, replaced, voided or corrected.
	for _, request := range []map[string]any{asked, own} {
		w.refused(w.decide("second", request, "approve"), 422, "attendance-semester-missing")
	}
	register, _ := basis["setAside"].(map[string]any)
	for _, kind := range []string{"rebase", "void", "amend"} {
		marks := w.marks([]string{"a1", "a2"}, nil)
		if kind == "void" {
			marks = nil
		}
		body := w.body("homeroom_a", "2027-02-12", basis["basis"], `,"kind":"`+kind+`","reason":"roster_change"`, marks...)
		w.refused(w.call(w.subjects["principal"], "POST", "/attendance/registers/"+fmt.Sprint(register["id"])+"/correction-requests", body, "If-Match", `"1"`), 422, "attendance-semester-missing")
	}

	// Only a principal of this school who did not ask rejects.
	w.refused(w.decide("principal", own, "reject"), 422, "same-person-refused")
	for _, who := range []string{"homeroom_a", "homeroom_b", "operator", "teller", "treasurer"} {
		if rec := w.decide(who, asked, "reject"); rec.Code != 403 {
			t.Errorf("%s rejected: %d %s", who, rec.Code, rec.Body)
		}
	}
	other := savingsWorldOn(t, w.db, "academic", "grading", "attendance")
	attendanceFlag(other, "attendance.daily_register", true)
	w.subjects["elsewhere"] = other.principal("lain")
	if rec := w.decide("elsewhere", asked, "reject"); rec.Code != 403 {
		t.Errorf("another school's principal rejected: %d %s", rec.Code, rec.Body)
	}
	w.refused(other.call(w.subjects["elsewhere"], "POST", "/attendance/correction-requests/"+fmt.Sprint(asked["id"])+"/decide",
		`{"decision":"reject","reason":"reviewed_evidence"}`, "If-Match", `"1"`), 404, "attendance-request-unknown")
	if n := w.readCount(`SELECT count(*) FROM attendance.correction_request WHERE status='pending'`); n != 2 {
		t.Fatalf("a refusal decided a request: %d wait", n)
	}

	totals(t, "rejected", w.must(w.decide("principal", asked, "reject"), 200), map[string]any{"status": "rejected", "version": 2, "yearClosed": true})
	totals(t, "rejected by the other", w.must(w.decide("second", own, "reject"), 200), map[string]any{"status": "rejected"})
	if n := w.readCount(`SELECT count(*) FROM audit.entry WHERE action='attendance.correction_request.decide' AND note='rejected reviewed_evidence'`); n != 2 {
		t.Errorf("audited rejections: %d", n)
	}
	if after := state(); after != before {
		t.Error("a rejection changed the revisions, recap or report card")
	}
}

// TestAttendanceMonthYear: year 0000 is no year, so it never answers for year one.
func TestAttendanceMonthYear(t *testing.T) {
	t.Parallel()
	w := newAttendanceWorld(t)
	w.policy("calendar_confirmed", `{"boolean":true}`, "2027-01-04")
	board, read := coverageBoard(t, w)
	class := func(month string) *httptest.ResponseRecorder {
		return w.call(w.subjects["principal"], "GET", "/attendance/monthly-reports?classGroupId="+w.classes["homeroom_a"].String()+"&month="+month, "")
	}
	for _, month := range []string{"0000-01", "0000-12"} {
		for name, rec := range map[string]*httptest.ResponseRecorder{"board": read(board.String(), month), "class": class(month)} {
			if rec.Code != 422 || !strings.Contains(rec.Body.String(), "Bulan tidak valid") {
				t.Errorf("%s, %s: %d %s", name, month, rec.Code, rec.Body)
			}
		}
	}
	if out := w.must(read(board.String(), "0001-01"), 200); out["from"] != "0001-01-01" {
		t.Errorf("the first year: %v", out)
	}
	w.refused(class("0001-01"), 404, "attendance-class-unknown")
	w.refused(read(board.String(), "9999-12"), 422, "attendance-month-closed")
	w.refused(class("9999-12"), 422, "attendance-month-closed")
}

func TestReportCardAttendanceAfterRollover(t *testing.T) {
	t.Parallel()
	last := time.Date(2027, 6, 30, 3, 0, 0, 0, time.UTC)
	w := reviewStarting(t, last)
	w.clock.now = last
	w.enter("principal", "homeroom_a", "2027-06-30", []string{"a1", "a2", "desk"}, map[string]string{"a1": "sakit"})
	check := func() {
		t.Helper()
		sheet := w.must(w.call(w.cards.home, "GET", w.cards.report(), ""), 200)
		for _, pupil := range rows(sheet, "items") {
			if pupil["studentId"] == w.students["a1"].String() {
				register, _ := pupil["register"].(map[string]any)
				totals(t, "report card", register, map[string]any{"sick": 1})
				return
			}
		}
		t.Error("pupil missing from report")
	}
	check()
	openNextAttendanceYear(w.attendanceWorld)
	check()
}

// coverageBoard adds a board member of the unit's foundation and returns how they read a month.
func coverageBoard(t *testing.T, w attendanceWorld) (value.ID, func(who, month string) *httptest.ResponseRecorder) {
	t.Helper()
	foundation := w.foundationID
	board := value.NewID()
	attendanceConsole(w.savingsWorld, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO auth.account(id,clerk_user_id,kind,foundation_id) VALUES ($1,$2,'board',$3)`, board, board.String(), foundation)
		return err
	})
	ctx := tenancy.WithSubject(t.Context(), board.String())
	cfg := testConfig(w.db.AppURL)
	cfg.ConsoleDatabaseURL = w.db.ConsoleURL
	var grants access.Service
	a := fx.New(app.Kernel(t.Context(), cfg, slog.New(slog.DiscardHandler)), access.Module, audit.Module, org.Module, auth.Module, fx.Populate(&grants))
	if err := a.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = a.Stop(context.WithoutCancel(t.Context())) })
	pool, err := pgxpool.New(ctx, w.db.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		return grants.GrantBoard(ctx, tx, foundation, board)
	}); err != nil {
		t.Fatal(err)
	}
	return board, func(who, month string) *httptest.ResponseRecorder {
		return w.call(who, "GET", "/attendance/foundation/monthly-reports?month="+month, "", tenancy.FoundationHeader, foundation.String())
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
	ctx := tenancy.With(tenancy.WithSubject(t.Context(), w.cards.operator), tenancy.Scope{Unit: w.unit, Foundation: w.foundationID, Subject: w.cards.operator, Write: true})
	account := func(who string) string {
		t.Helper()
		id, err := value.ParseID(w.subjects[who])
		if err != nil {
			t.Fatal(err)
		}
		row, err := w.directory.Account(ctx, id)
		if err != nil || row.StaffID == nil || row.FoundationID == nil || *row.FoundationID != w.foundationID {
			t.Fatal("expected a staff account of the school")
		}
		return row.StaffID.String()
	}
	maker, second := account("principal"), account("second")
	err := db.InTenantTx(ctx, w.pool, "verify staff uniqueness", func(tx db.TenantTx) error {
		user := value.NewID().String()
		if _, err := tx.Exec(ctx, `SELECT set_config('auth.clerk_user',$1,true)`, user); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO auth.account(id,clerk_user_id,kind,staff_id,foundation_id)
 VALUES ($1,$2,'staff',$3,$4)`, value.NewID(), user, maker, w.foundationID)
		return err
	})
	var refused *pgconn.PgError
	if !errors.As(err, &refused) || refused.ConstraintName != "account_staff" {
		t.Fatalf("a second account for one staff record: %v", err)
	}

	// Should a staff record ever move to another account, its request still is that person's own.
	spare := w.id(w.must(w.call(w.cards.operator, "POST", "/people/staff", `{"fullName":"Kepala pengganti","gender":"female","assignment":{"position":"principal","startsOn":"2026-07-13"}}`), 201))
	if err := db.InTenantTx(ctx, w.pool, "transfer the maker's staff identity", func(tx db.TenantTx) error {
		if _, err := tx.Exec(ctx, `SELECT set_config('auth.account_ids',$1,true)`, w.cards.head+","+w.subjects["second"]); err != nil {
			return err
		}
		for _, transfer := range [][3]string{{w.cards.head, maker, spare.String()}, {w.subjects["second"], second, maker}} {
			n, err := tx.Run(ctx, "reassign staff", `UPDATE auth.account SET staff_id=$3 WHERE id=$1 AND staff_id=$2`, transfer[0], transfer[1], transfer[2])
			if err != nil {
				return err
			}
			if n != 1 {
				return errors.New("expected one staff account to change")
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if account("second") != maker {
		t.Fatal("maker identity did not transfer")
	}
	listed := rows(w.must(w.call(w.subjects["second"], "GET", "/attendance/correction-requests?status=pending", ""), 200), "items")
	if len(listed) != 1 || listed[0]["mine"] != true {
		t.Errorf("the person's own request: %v", listed)
	}
	w.refused(w.decide("second", request, "approve"), 422, "same-person-refused")
}
