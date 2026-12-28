//go:build integration

package integration

import (
	"fmt"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func newStaffOffice(t *testing.T) reportWorld {
	t.Helper()
	w := newReportWorld(t, "hr")
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('hr.staff_office',$1,true)`, w.unit)
	return w
}

func leaveBody(kind, first, last, more string) string {
	return fmt.Sprintf(`{"kind":"%s","startsOn":"%s","endsOn":"%s","reason":"Rahasia alasan cuti","substitute":"Guru pengganti"%s}`, kind, first, last, more)
}

func (w reportWorld) ask(who, key, body string) *httptest.ResponseRecorder {
	return w.call(w.post(who, "/hr/leaves", key, body))
}

func (w reportWorld) decide(who string, leave map[string]any, version int, state, note string) *httptest.ResponseRecorder {
	return w.call(w.step(who, fmt.Sprintf("/hr/leaves/%v/decision", leave["id"]), version, fmt.Sprintf(`{"state":"%s","note":"%s"}`, state, note)))
}

// AC-001 and AC-002: who works here on what terms, and every reason to refuse a contract.
func TestStaffContracts(t *testing.T) {
	t.Parallel()
	w := newStaffOffice(t)
	const list, papers = "/hr/employees", "/hr/contracts"
	maths := w.staff["maths"].String()
	one := list + "/" + maths
	w.refused(w.call(w.maths, "GET", list, ""), 403, "forbidden")
	w.refused(w.call(w.maths, "GET", one, ""), 403, "forbidden")
	w.refused(w.call(w.operator, "GET", list+"/"+value.NewID().String(), ""), 404, "not-found")
	find := func() map[string]any {
		t.Helper()
		for _, e := range rows(w.must(w.call(w.head, "GET", list, ""), 200), "items") {
			if e["staffId"] == maths {
				return e
			}
		}
		t.Fatal("the teacher is not in the list")
		return nil
	}
	if e := find(); e["name"] != "Guru maths" || e["employment"] != nil || e["contract"] != nil || e["alert"] != nil {
		t.Errorf("before anything is filled in: %v", e)
	}

	terms := `{"status":"contract","joinedOn":"2026-07-13","education":"s1","certified":false}`
	w.must(w.call(w.put(w.operator, one, 1, terms)), 200)
	w.refused(w.call(w.put(w.operator, one, 1, terms)), 412, "version-conflict")
	w.must(w.call(w.put(w.operator, one, 2, `{"status":"contract","joinedOn":"2026-07-13","education":"s2","certified":true}`)), 200)

	paper := func(kind, first, last string) string {
		if last != "" {
			last = `,"endsOn":"` + last + `"`
		}
		return fmt.Sprintf(`{"staffId":"%s","kind":"%s","number":"Rahasia/001","duty":"Guru Matematika","startsOn":"%s"%s}`, maths, kind, first, last)
	}
	w.refused(w.call(w.post(w.operator, papers, "x", paper("contract", "2026-07-13", ""))), 422, "validation-failed")
	w.refused(w.call(w.post(w.operator, papers, "x", paper("contract", "2026-07-13", "2031-07-13"))), 409, "hr-contract-too-long")
	first := w.must(w.call(w.post(w.operator, papers, "one", paper("contract", "2026-07-13", "2027-03-31"))), 201)
	if again := w.must(w.call(w.post(w.operator, papers, "one", paper("contract", "2026-07-13", "2027-03-31"))), 201); len(rows(again, "contracts")) != 1 {
		t.Errorf("a retry made %v", again)
	}
	w.refused(w.call(w.post(w.operator, papers, "one", paper("contract", "2027-04-01", "2027-06-30"))), 422, "idempotency-key-reused")
	w.refused(w.call(w.post(w.operator, papers, "two", paper("contract", "2027-03-31", "2027-06-30"))), 409, "hr-contract-overlap")
	if e := find(); e["alert"] != "ends-soon" {
		t.Errorf("a contract that ends in March: %v", e)
	}
	w.must(w.call(w.post(w.operator, papers, "two", paper("contract", "2027-04-01", "2027-06-30"))), 201)
	if e := find(); e["alert"] != nil {
		t.Errorf("with a contract that follows: %v", e)
	}
	w.must(w.call(w.post(w.operator, papers, "three", paper("decree", "2026-07-13", ""))), 201)

	contract := papers + "/" + rows(first, "contracts")[0]["id"].(string)
	end := func(version int, day, reason string) *httptest.ResponseRecorder {
		return w.call(w.step(w.operator, contract+"/end", version, fmt.Sprintf(`{"endedOn":"%s","reason":"%s"}`, day, reason)))
	}
	w.refused(end(1, "2027-04-02", "Pindah"), 422, "validation-failed")
	w.must(end(1, "2027-02-28", "Rahasia pindah"), 200)
	w.refused(end(2, "2027-02-27", "Pindah"), 409, "hr-contract-ended")
	correction := `{"kind":"contract","number":"002","duty":"","startsOn":"2026-07-13","endsOn":"2027-03-31"}`
	w.refused(w.call(w.put(w.operator, contract, 2, correction)), 409, "hr-contract-ended")
	file := w.must(w.call(w.head, "GET", one, ""), 200)
	if last := rows(file, "contracts")[2]; last["endReason"] != "Rahasia pindah" && rows(file, "contracts")[1]["endReason"] != "Rahasia pindah" {
		t.Errorf("file = %v", file)
	}
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE unit_id=$1 AND action LIKE 'hr.%'`, w.unit); n != 6 {
		t.Errorf("%d writes in the trail, want 6", n)
	}
	w.tellsNothing("Rahasia|Guru Matematika")
}

// AC-003, AC-004 and AC-006: from a request to a decision, and who sees it.
func TestStaffLeave(t *testing.T) {
	t.Parallel()
	w := newStaffOffice(t)
	const mine, all = "/hr/my-leave", "/hr/leaves"
	left := func(who string) any {
		t.Helper()
		allowance, _ := w.must(w.call(who, "GET", mine, ""), 200)["allowance"].(map[string]any)
		return allowance["left"]
	}
	days := w.must(w.call(w.maths, "GET", "/hr/leave-days?startsOn=2027-03-01&endsOn=2027-03-08", ""), 200)
	if days["days"] != float64(7) || days["calendarKnown"] != false {
		t.Errorf("Monday to Monday without a calendar = %v", days)
	}
	asked := w.must(w.ask(w.maths, "one", leaveBody("annual", "2027-03-01", "2027-03-05", "")), 201)
	if again := w.must(w.ask(w.maths, "one", leaveBody("annual", "2027-03-01", "2027-03-05", "")), 201); again["id"] != asked["id"] || asked["days"] != float64(5) {
		t.Errorf("asked %v, again %v", asked, again)
	}
	w.refused(w.ask(w.maths, "one", leaveBody("annual", "2027-03-02", "2027-03-05", "")), 422, "idempotency-key-reused")
	w.refused(w.ask(w.maths, "two", leaveBody("sick", "2027-03-05", "2027-03-06", "")), 409, "hr-leave-overlap")
	w.refused(w.ask(w.maths, "two", leaveBody("annual", "2027-04-01", "2027-04-10", "")), 409, "hr-allowance")
	w.refused(w.ask(w.maths, "two", leaveBody("sick", "2027-03-07", "2027-03-07", "")), 409, "hr-no-open-day")
	named := func(name string) string { return fmt.Sprintf(`,"staffId":"%s"`, w.staff[name]) }
	w.refused(w.ask(w.maths, "two", leaveBody("sick", "2027-03-08", "2027-03-08", named("homeroom_a"))), 403, "hr-not-yours")
	if left(w.maths) != float64(7) {
		t.Errorf("left after asking: %v", left(w.maths))
	}

	// A colleague sees nothing of it, and cannot decide or withdraw.
	if got := rows(w.must(w.call(w.home, "GET", all, ""), 200), "items"); len(got) != 0 {
		t.Errorf("a colleague reads %v", got)
	}
	w.refused(w.decide(w.home, asked, 1, "approved", ""), 403, "forbidden")
	w.refused(w.call(w.step(w.home, fmt.Sprintf("/hr/leaves/%v/withdrawal", asked["id"]), 1, "")), 404, "not-found")
	w.refused(w.decide(w.operator, asked, 1, "approved", "Yayasan"), 403, "hr-not-yours")

	waiting := rows(w.must(w.call(w.head, "GET", all+"?state=requested", ""), 200), "items")
	if len(waiting) != 1 || waiting[0]["name"] != "Guru maths" || waiting[0]["canDecide"] != true {
		t.Fatalf("waiting = %v", waiting)
	}
	w.refused(w.decide(w.head, asked, 1, "declined", " "), 422, "validation-failed")
	w.refused(w.decide(w.head, asked, 1, "revoked", "Batal"), 409, "hr-decided")
	w.must(w.decide(w.head, asked, 1, "approved", ""), 200)
	w.refused(w.decide(w.head, asked, 1, "declined", "Rapat"), 409, "hr-decided")
	w.refused(w.call(w.step(w.maths, fmt.Sprintf("/hr/leaves/%v/withdrawal", asked["id"]), 2, "")), 409, "hr-decided")
	w.must(w.decide(w.head, asked, 2, "revoked", "Rahasia rapat"), 200)
	if left(w.maths) != float64(12) {
		t.Errorf("left after it was revoked: %v", left(w.maths))
	}
	second := w.must(w.ask(w.maths, "two", leaveBody("annual", "2027-03-01", "2027-03-05", "")), 201)
	w.must(w.call(w.step(w.maths, fmt.Sprintf("/hr/leaves/%v/withdrawal", second["id"]), 1, "")), 200)

	// The office records leave for a colleague; only somebody else decides. The foundation decides on the principal's.
	byOffice := w.must(w.ask(w.operator, "three", leaveBody("birth", "2027-03-01", "2027-05-31", named("homeroom_a"))), 201)
	w.refused(w.decide(w.operator, byOffice, 1, "approved", "Yayasan"), 403, "hr-own-leave")
	w.must(w.decide(w.head, byOffice, 1, "approved", ""), 200)
	principals := w.must(w.ask(w.head, "four", leaveBody("annual", "2027-04-01", "2027-04-02", "")), 201)
	w.refused(w.decide(w.head, principals, 1, "approved", ""), 403, "hr-own-leave")
	w.refused(w.decide(w.operator, principals, 1, "approved", ""), 422, "validation-failed")
	w.must(w.decide(w.operator, principals, 1, "approved", "Ketua yayasan, 12 Februari"), 200)

	// The rules begin with the law and never go below it.
	w.refused(w.call(w.put(w.operator, "/hr/leave-rules", 1, `{"annualDays":14,"afterMonths":6}`)), 403, "forbidden")
	w.refused(w.call(w.put(w.head, "/hr/leave-rules", 1, `{"annualDays":11,"afterMonths":6}`)), 422, "validation-failed")
	w.must(w.call(w.put(w.head, "/hr/leave-rules", 1, `{"annualDays":14,"afterMonths":12}`)), 200)
	if left(w.maths) != float64(14) {
		t.Errorf("left under the new rules: %v", left(w.maths))
	}
	w.must(w.call(w.put(w.operator, "/hr/employees/"+w.staff["maths"].String(), 1, `{"status":"honorary","joinedOn":"2026-07-13","certified":false}`)), 200)
	w.refused(w.ask(w.maths, "five", leaveBody("annual", "2027-07-12", "2027-07-12", "")), 422, "validation-failed")
	w.must(w.ask(w.maths, "five", leaveBody("annual", "2027-07-13", "2027-07-13", "")), 201)
	w.tellsNothing(`Rahasia|pengganti|Ketua yayasan|"birth"`)
}

// AC-003: requests sent at once spend the days once, and AC-006: another unit sees nothing.
func TestStaffLeaveRaces(t *testing.T) {
	t.Parallel()
	w := newStaffOffice(t)
	var all sync.WaitGroup
	codes := make([]int, 4)
	for i := range codes {
		all.Go(func() {
			codes[i] = w.ask(w.maths, fmt.Sprintf("race-%d", i), leaveBody("annual", fmt.Sprintf("2027-0%d-01", i+3), fmt.Sprintf("2027-0%d-08", i+3), "")).Code
		})
	}
	all.Wait()
	won := 0
	for _, code := range codes {
		if code == 201 {
			won++
		}
	}
	if won != 1 {
		t.Errorf("%d requests of a week each fit in twelve days: %v", won, codes)
	}

	// A row of another unit is neither read nor written, whatever the query says.
	other, someone := value.NewID(), value.NewID()
	add := `INSERT INTO hr.leave(id,unit_id,staff_id,kind,starts_on,ends_on,days,reason,requested_by,submission_key) VALUES ($1,$2,$1,'sick','2027-03-01','2027-03-01',1,'x',$1,'k')`
	w.exec(add, someone, other)
	w.exec(`INSERT INTO hr.employment(unit_id,staff_id,status,recorded_by,version) VALUES ($1,$2,'permanent',$2,2)`, other, someone)
	w.exec(`INSERT INTO hr.contract(id,unit_id,staff_id,kind,starts_on,recorded_by,submission_key) VALUES ($1,$2,$1,'decree','2027-03-01',$1,'k')`, someone, other)
	w.exec(`INSERT INTO hr.leave_rules(unit_id,annual_days,after_months,version) VALUES ($1,12,12,2)`, other)
	if _, err := w.db.Owner.Exec(t.Context(), `UPDATE hr.leave SET state='approved',decided_by=requested_by WHERE id=$1`, someone); err == nil {
		t.Error("the database lets somebody decide on their own request")
	}
	tx, err := w.app().Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(t.Context()) }()
	if _, err := tx.Exec(t.Context(), `SELECT set_config('app.unit_id',$1,true)`, w.unit.String()); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := tx.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM hr.leave WHERE unit_id=$1)+(SELECT count(*) FROM hr.employment WHERE unit_id=$1)
 +(SELECT count(*) FROM hr.contract WHERE unit_id=$1)+(SELECT count(*) FROM hr.leave_rules WHERE unit_id=$1)`, other).Scan(&n); err != nil || n != 0 {
		t.Errorf("another unit's records: %d, %v", n, err)
	}
	if _, err := tx.Exec(t.Context(), add, value.NewID(), other); err == nil {
		t.Error("leave was written into another unit")
	}
}
