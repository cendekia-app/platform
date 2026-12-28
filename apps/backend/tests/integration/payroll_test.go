//go:build integration

package integration

import (
	"errors"
	"fmt"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type payWorld struct {
	reportWorld
	treasurer          string
	base, lesson, coop string
}

var errNothing = errors.New("no rows")

const (
	payTerms    = `{"taxStatus":"TK/0","permanent":true,"health":true,"accident":true,"oldAge":true,"pension":true}`
	schoolRates = `{"accidentRate":24,"pensionCeiling":11000000,"minimumWage":4000000,"source":"Rahasia surat BPJS"}`
)

func newPayWorld(t *testing.T) payWorld {
	t.Helper()
	w := payWorld{reportWorld: newReportWorld(t, "payroll")}
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('payroll.pay_runs',$1,true)`, w.unit)
	w.treasurer = w.subjects["treasurer"]
	add := func(name, kind string) string {
		return w.id(w.must(w.call(w.post(w.treasurer, "/payroll/components", kind, fmt.Sprintf(`{"name":"%s","kind":"%s"}`, name, kind))), 201)).String()
	}
	w.base, w.lesson, w.coop = add("Rahasia pokok", "fixed"), add("Honor mengajar", "lesson"), add("Koperasi", "deduction")
	return w
}

// pays sets up one person with basic pay and an amount per lesson.
func (w payWorld) pays(who string, version int, base, lesson int) *httptest.ResponseRecorder {
	return w.call(w.put(w.treasurer, "/payroll/staff/"+w.staff[who].String(), version,
		fmt.Sprintf(`{"terms":%s,"amounts":[{"componentId":"%s","amount":%d},{"componentId":"%s","amount":%d}]}`, payTerms, w.base, base, w.lesson, lesson)))
}

func (w payWorld) open(month, key string) *httptest.ResponseRecorder {
	return w.call(w.post(w.treasurer, "/payroll/runs", key, `{"month":"`+month+`"}`))
}

// moves takes a step on a run at the version it has now.
func (w payWorld) moves(who string, run map[string]any, step, body string) *httptest.ResponseRecorder {
	w.t.Helper()
	path := fmt.Sprintf("/payroll/runs/%v", run["id"])
	version, _ := w.must(w.call(w.treasurer, "GET", path, ""), 200)["version"].(float64)
	return w.call(w.step(who, path+"/"+step, int(version), body))
}

func (w payWorld) slip(run map[string]any, who string) map[string]any {
	w.t.Helper()
	for _, s := range rows(run, "slips") {
		if s["staffId"] == w.staff[who].String() {
			return s
		}
	}
	w.t.Fatalf("no slip of %s in %v", who, run)
	return nil
}

// AC-002: who sets up pay, and where the rates come from.
func TestPaySetup(t *testing.T) {
	t.Parallel()
	w := newPayWorld(t)
	const staff, components = "/payroll/staff", "/payroll/components"
	maths := staff + "/" + w.staff["maths"].String()
	for _, who := range []string{w.operator, w.maths, w.home, w.subjects["teller"]} {
		w.refused(w.call(who, "GET", staff, ""), 403, "forbidden")
		w.refused(w.call(who, "GET", maths, ""), 403, "forbidden")
		w.refused(w.call(who, "GET", "/payroll/runs", ""), 403, "forbidden")
	}
	w.refused(w.call(w.post(w.head, components, "x", `{"name":"Bonus","kind":"variable"}`)), 403, "forbidden")
	w.refused(w.call(w.post(w.treasurer, components, "x", `{"name":"KOPERASI","kind":"variable"}`)), 409, "payroll-component-exists")
	w.refused(w.call(w.post(w.treasurer, components, "deduction", `{"name":"Lain","kind":"variable"}`)), 422, "idempotency-key-reused")
	w.must(w.call(w.put(w.treasurer, components+"/"+w.coop, 1, `{"name":"Iuran koperasi","archived":false}`)), 200)
	w.refused(w.call(w.put(w.treasurer, components+"/"+w.coop, 1, `{"name":"Iuran","archived":false}`)), 412, "version-conflict")

	w.must(w.pays("maths", 1, 8_000_000, 50_000), 200)
	w.refused(w.pays("maths", 1, 9_000_000, 50_000), 412, "version-conflict")
	w.refused(w.call(w.put(w.treasurer, maths, 2, fmt.Sprintf(`{"terms":%s,"amounts":[{"componentId":"%s","amount":1}]}`, payTerms, value.NewID()))), 422, "validation-failed")
	w.refused(w.call(w.treasurer, "GET", staff+"/"+value.NewID().String(), ""), 404, "not-found")
	found := w.must(w.call(w.head, "GET", maths, ""), 200)
	if setup, _ := found["setup"].(map[string]any); found["name"] != "Guru maths" || len(rows(setup, "amounts")) != 2 {
		t.Errorf("setup = %v", found)
	}

	const month = "/payroll/rates/2027-01"
	w.refused(w.call(w.put(w.treasurer, month, 1, strings.Replace(schoolRates, "24", "25", 1))), 422, "validation-failed")
	w.refused(w.call(w.put(w.head, month, 1, schoolRates)), 403, "forbidden")
	book := w.must(w.call(w.put(w.treasurer, month, 1, schoolRates)), 200)
	if national := rows(book, "national"); len(national) != 3 || len(rows(book, "school")) != 1 || !strings.HasPrefix(fmt.Sprint(national[0]["url"]), "https://peraturan.go.id/") {
		t.Errorf("rates = %v", book)
	}
	w.must(w.call(w.put(w.treasurer, month, 2, strings.Replace(schoolRates, "4000000", "4100000", 1))), 200)
	w.tellsNothing("Rahasia|8000000|11000000|4100000")
}

// AC-003, AC-004 and AC-007: a month from the setup to the payslip.
func TestAPayRun(t *testing.T) {
	t.Parallel()
	w := newPayWorld(t)
	w.must(w.pays("maths", 1, 8_000_000, 50_000), 200)
	w.refused(w.pays("treasurer", 1, 2_000_000, 0), 422, "validation-failed") // an amount of zero is left out by the caller
	w.must(w.call(w.put(w.treasurer, "/payroll/staff/"+w.staff["treasurer"].String(), 1, fmt.Sprintf(`{"terms":%s,"amounts":[{"componentId":"%s","amount":2000000}]}`, payTerms, w.base))), 200)
	subject := w.subject("MTK", "Matematika", "score", 1)
	teaching := w.teach(0, [2]string{subject, "maths"})[0]
	for _, e := range []struct {
		first, last int
		outcome, on string
	}{{1, 2, "taught", "2027-01-11"}, {3, 5, "taught", "2027-01-31"}, {6, 6, "cancelled", "2027-01-12"}, {1, 4, "taught", "2027-02-01"}} {
		w.exec(`INSERT INTO academic.journal_entry(id,unit_id,teaching_id,staff_id,taught_on,first_hour,last_hour,outcome,topic) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,'Aljabar')`,
			value.NewID(), w.unit, teaching, w.staff["maths"], e.on, e.first, e.last, e.outcome)
	}

	w.refused(w.open("2027-01", "jan"), 409, "payroll-rate-missing")
	w.must(w.call(w.put(w.treasurer, "/payroll/rates/2027-01", 1, schoolRates)), 200)
	w.refused(w.open("2027-06", "june"), 409, "payroll-month-range")
	january := w.must(w.open("2027-01", "jan"), 201)
	if again := w.must(w.open("2027-01", "jan"), 201); again["id"] != january["id"] {
		t.Error("a retry opened another run")
	}
	w.refused(w.open("2027-02", "jan"), 422, "idempotency-key-reused")
	w.refused(w.open("2027-01", "other"), 409, "payroll-month-exists")
	w.refused(w.open("2027-02", "other"), 409, "payroll-month-order")

	pay := w.slip(january, "maths")
	if pay["earnings"] != float64(8_250_000) || pay["taxGross"] != float64(8_613_200) || pay["taxRate"] != float64(175) || pay["tax"] != float64(150_731) || pay["net"] != float64(7_779_269) {
		t.Errorf("slip = %v", pay)
	}
	if missing := rows(january, "missing"); len(missing) != 5 || len(rows(january, "slips")) != 2 {
		t.Errorf("without a setup: %v", missing)
	}

	// A deduction larger than the pay stops the month; a smaller one passes.
	slip := func(coop int) *httptest.ResponseRecorder {
		t.Helper()
		path := fmt.Sprintf("/payroll/runs/%v", january["id"])
		version, _ := w.must(w.call(w.treasurer, "GET", path, ""), 200)["version"].(float64)
		return w.call(w.put(w.treasurer, path+"/slips/"+w.staff["maths"].String(), int(version),
			fmt.Sprintf(`{"final":false,"lines":[{"componentId":"%s","lessons":0,"amount":8000000},{"componentId":"%s","lessons":6,"amount":50000},{"componentId":"%s","lessons":0,"amount":%d}]}`, w.base, w.lesson, w.coop, coop)))
	}
	w.must(slip(9_000_000), 200)
	w.refused(w.moves(w.treasurer, january, "submission", ""), 409, "payroll-net-negative")
	w.refused(slip(-5), 422, "validation-failed")
	pay = w.slip(w.must(slip(100_000), 200), "maths")
	if lines := rows(pay, "lines"); pay["earnings"] != float64(8_300_000) || pay["deductions"] != float64(100_000) || lines[1]["amount"] != float64(300_000) {
		t.Errorf("changed slip = %v", pay)
	}

	w.refused(w.moves(w.head, january, "decision", `{"decision":"approved","note":""}`), 409, "payroll-run-closed")
	w.must(w.moves(w.treasurer, january, "submission", ""), 200)
	w.refused(slip(0), 409, "payroll-run-closed")
	w.refused(w.moves(w.treasurer, january, "decision", `{"decision":"approved","note":""}`), 403, "forbidden")
	w.refused(w.moves(w.head, january, "decision", `{"decision":"returned","note":" "}`), 422, "validation-failed")
	w.must(w.moves(w.head, january, "decision", `{"decision":"returned","note":"Rahasia catatan"}`), 200)
	w.must(w.moves(w.treasurer, january, "submission", ""), 200)
	w.must(w.moves(w.head, january, "decision", `{"decision":"approved","note":""}`), 200)
	w.refused(w.moves(w.treasurer, january, "rebuild", ""), 409, "payroll-run-closed")

	const own = "/payroll/my-payslips"
	if got := rows(w.must(w.call(w.maths, "GET", own, ""), 200), "items"); len(got) != 0 {
		t.Errorf("a payslip before payment: %v", got)
	}
	w.refused(w.moves(w.treasurer, january, "payment", `{"paidOn":"2027-02-13"}`), 422, "validation-failed")
	w.must(w.moves(w.treasurer, january, "payment", `{"paidOn":"2027-01-29"}`), 200)
	w.refused(w.moves(w.head, january, "decision", `{"decision":"void","note":"Salah"}`), 409, "payroll-run-closed")
	mine := rows(w.must(w.call(w.maths, "GET", own, ""), 200), "items")
	if len(mine) != 1 || mine[0]["slip"].(map[string]any)["staffId"] != w.staff["maths"].String() {
		t.Errorf("own payslips = %v", mine)
	}
	if got := rows(w.must(w.call(w.home, "GET", own, ""), 200), "items"); len(got) != 0 {
		t.Errorf("a colleague reads %v", got)
	}

	// February: the difference is shown, a last month settles the year, and a void month can be made again.
	february := w.must(w.open("2027-02", "feb"), 201)
	if s := w.slip(february, "maths"); s["earnings"] != float64(8_200_000) || s["netLastMonth"] != pay["net"] {
		t.Errorf("february = %v, january net %v", s, pay["net"])
	}
	path := fmt.Sprintf("/payroll/runs/%v/slips/%s", february["id"], w.staff["maths"])
	last := w.slip(w.must(w.call(w.put(w.treasurer, path, 1, fmt.Sprintf(`{"final":true,"lines":[{"componentId":"%s","lessons":0,"amount":8000000}]}`, w.base))), 200), "maths")
	year, _ := last["year"].(map[string]any)
	if year["months"] != float64(2) || year["tax"] != float64(0) || last["tax"] != -pay["tax"].(float64) {
		t.Errorf("two months of work are below the relief, so the tax comes back: %v", last)
	}
	w.must(w.moves(w.treasurer, february, "submission", ""), 200)
	w.must(w.moves(w.head, february, "decision", `{"decision":"approved","note":""}`), 200)
	w.must(w.moves(w.head, february, "decision", `{"decision":"void","note":"Salah tarif"}`), 200)
	w.must(w.open("2027-02", "feb-again"), 201)
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE unit_id=$1 AND action LIKE 'payroll.run.%'`, w.unit); n != 14 {
		t.Errorf("%d writes about runs in the trail, want 14", n)
	}
	w.tellsNothing("Rahasia|8250000|7779269|100000")
}

// AC-004, AC-006 and AC-007: races, frozen slips and another unit.
func TestPayRunsAreKept(t *testing.T) {
	t.Parallel()
	w := newPayWorld(t)
	w.must(w.pays("maths", 1, 8_000_000, 50_000), 200)
	w.must(w.call(w.put(w.treasurer, "/payroll/rates/2027-01", 1, schoolRates)), 200)
	race := func(n int, one func(i int) int) (won int) {
		t.Helper()
		var all sync.WaitGroup
		codes := make([]int, n)
		for i := range codes {
			all.Go(func() { codes[i] = one(i) })
		}
		all.Wait()
		for _, code := range codes {
			if code < 300 {
				won++
			}
		}
		return won
	}
	if won := race(4, func(i int) int { return w.open("2027-01", fmt.Sprintf("race-%d", i)).Code }); won != 1 {
		t.Errorf("%d runs of one month", won)
	}
	run := rows(w.must(w.call(w.treasurer, "GET", "/payroll/runs", ""), 200), "items")[0]
	path := fmt.Sprintf("/payroll/runs/%v", run["id"])
	w.must(w.call(w.step(w.treasurer, path+"/submission", 1, "")), 200)
	// The principal sent the same decision twice.
	if won := race(3, func(int) int {
		return w.call(w.step(w.head, path+"/decision", 2, `{"decision":"approved","note":""}`)).Code
	}); won != 1 {
		t.Errorf("%d approvals counted", won)
	}

	pool := w.app()
	in := func(unit value.ID, sql string, args ...any) error {
		t.Helper()
		tx, err := pool.Begin(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback(t.Context()) }()
		if _, err := tx.Exec(t.Context(), `SELECT set_config('app.unit_id',$1,true)`, unit.String()); err != nil {
			t.Fatal(err)
		}
		tag, err := tx.Exec(t.Context(), sql, args...)
		if err == nil && tag.RowsAffected() == 0 {
			err = errNothing
		}
		return err
	}
	if err := in(w.unit, `DELETE FROM payroll.slip WHERE run_id=$1`, run["id"]); err == nil || !strings.Contains(err.Error(), "never change") {
		t.Errorf("a slip of an approved run was deleted: %v", err)
	}
	for _, sql := range []string{`UPDATE payroll.slip SET net=0 WHERE run_id=$1`, `DELETE FROM payroll.run WHERE id=$1`, `UPDATE payroll.national_rate SET source=$1::text`} {
		if err := in(w.unit, sql, run["id"]); err == nil || !strings.Contains(err.Error(), "permission denied") {
			t.Errorf("%s: %v", sql, err)
		}
	}
	if _, err := w.db.Owner.Exec(t.Context(), `UPDATE payroll.run SET decided_by=submitted_by WHERE id=$1`, run["id"]); err == nil {
		t.Error("the database lets one account prepare and approve")
	}
	other := value.NewID()
	for _, table := range []string{"component", "setup", "setup_amount", "school_rate", "run", "slip"} {
		if err := in(w.unit, `SELECT 1 FROM payroll.`+table); err != nil {
			t.Errorf("own %s: %v", table, err)
		}
		if err := in(other, `SELECT 1 FROM payroll.`+table); !errors.Is(err, errNothing) {
			t.Errorf("another unit reads %s: %v", table, err)
		}
	}
	if err := in(other, `INSERT INTO payroll.run(id,unit_id,month,created_by,submission_key) VALUES ($1,$2,'2027-03-01',$1,'k')`, value.NewID(), w.unit); err == nil {
		t.Error("a run was written into another unit")
	}
}

func TestPayrollIsOffByDefault(t *testing.T) {
	t.Parallel()
	w := newReportWorld(t, "payroll")
	w.refused(w.call(w.subjects["treasurer"], "GET", "/payroll/runs", ""), 403, "payroll-off")
	w.refused(w.call(w.maths, "GET", "/payroll/my-payslips", ""), 403, "payroll-off")
}
