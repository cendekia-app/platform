//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules"
)

type invoiceFixture struct {
	handler   http.Handler
	members   http.Handler // every module with its own membership and permission checks
	owner     *pgxpool.Pool
	scopes    map[value.ID]tenancy.Scope
	agreement value.ID
	first     value.ID // 3 students in the whole of November, one of whom leaves on the 11th and returns on the 21st
	second    value.ID // 1 student, covered from 16 November
}

type invoiceView struct {
	ID, Number, State string
	Total, Paid       int64
	Lines             []struct {
		Kind, UnitID string
		StudentDays  int64
		Days         int
		Amount       int64
	}
	Payments []struct {
		ID     string
		Amount int64
	}
	Items []struct{ ID string } // of a list
}

// newInvoiceFixture runs every module as deployed on 10 January 2027. Rate 1.000 at ×1,3, floor 30.000, onboarding 50.000.
func newInvoiceFixture(t *testing.T) *invoiceFixture {
	t.Helper()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, modules.All)
	f := &invoiceFixture{owner: d.Owner, scopes: map[value.ID]tenancy.Scope{}, agreement: value.NewID(), first: value.NewID(), second: value.NewID()}
	foundation := value.NewID()
	seedOrgUnits(t, d.Owner, foundation, f.first, f.second)
	f.exec(t, `INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES('billing.subscription_invoices',NULL,true)`)
	f.exec(t, `INSERT INTO billing.plan(id,code,name,term,rate_per_student_month,term_multiplier_bp,unit_floor_month,onboarding_fee,created_by)
 VALUES(uuidv7(),'semester_test','Paket Semester','semester',1000,13000,30000,50000,'test')`)
	f.exec(t, `INSERT INTO entitlement.agreement(id,foundation_id,reference,plan_code,student_quota,starts_on,ends_on,created_by)
 VALUES($1,$2,'PKS-1','semester_test',100,'2026-11-01','2027-04-30','test')`, f.agreement, foundation)
	for _, a := range []struct {
		unit          value.ID
		module, start string
	}{{f.first, "core", "2026-11-01"}, {f.first, "finance", "2026-11-01"}, {f.second, "core", "2026-11-01"}, {f.second, "attendance", "2026-11-16"}} {
		f.exec(t, `INSERT INTO entitlement.activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by) VALUES(uuidv7(),$1,$2,$3,$4::date,'2027-04-30','test')`, f.agreement, a.unit, a.module, a.start)
	}
	for i, unit := range []value.ID{f.first, f.first, f.first, f.second} {
		student := value.NewID()
		f.exec(t, `INSERT INTO people.student(id,unit_id,foundation_id,full_name,name_key,gender,birth_date,admission_kind,status,status_since)
 VALUES($1,$2,$3,'Murid Uji','murid uji','female','2015-02-03','new','active','2026-07-13')`, student, unit, foundation)
		f.status(t, unit, student, "registered", "active", "2026-07-13")
		if i == 0 {
			f.status(t, unit, student, "withdrawn", "withdrawn", "2026-11-11")
			f.status(t, unit, student, "reinstated", "active", "2026-11-21")
		}
	}
	for _, unit := range []value.ID{f.first, f.second} {
		f.scopes[unit] = tenancy.Scope{Foundation: foundation, Unit: unit}
	}
	f.start(t, d.AppURL, d.ConsoleURL)
	f.members = signedInHandler(t, d.AppURL, modules.All)
	return f
}

func (f *invoiceFixture) start(t *testing.T, appURL, consoleURL string) {
	t.Helper()
	cfg := testConfig(appURL)
	cfg.ConsoleDatabaseURL = consoleURL
	var routes app.RoutesIn
	clock := &value.FixedClock{T: time.Date(2027, 1, 10, 3, 0, 0, 0, time.UTC)}
	a := fx.New(fx.NopLogger, app.Kernel(t.Context(), cfg, slog.New(slog.DiscardHandler)), modules.All,
		fx.Replace(fx.Annotate(clock, fx.As(new(value.Clock)))), fx.Populate(&routes))
	if err := a.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = a.Stop(context.Background()) })
	var billing []app.Routes
	for _, r := range routes.All {
		if r.Module == "billing" {
			register := r.Contracts
			r.Contracts = func(c app.Contracts) {
				c.Allow = func(huma.Context, string) bool { return true }
				register(c)
			}
			billing = append(billing, r)
		}
	}
	var err error
	f.handler, err = app.NewHandler(app.HandlerIn{Log: slog.New(slog.DiscardHandler), Routes: billing, Resolver: staticResolver{scopes: f.scopes}, Config: config.Config{Env: config.Local, ReqTimeout: 5 * time.Second}})
	if err != nil {
		t.Fatal(err)
	}
}

func (f *invoiceFixture) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := f.owner.Exec(t.Context(), sql, args...); err != nil {
		t.Fatal(err)
	}
}

func (f *invoiceFixture) status(t *testing.T, unit, student value.ID, event, to, on string) {
	t.Helper()
	f.exec(t, `INSERT INTO people.student_status_entry(id,unit_id,student_id,event,to_status,effective_on,withdrawal_reason,recorded_by)
 VALUES(uuidv7(),$1,$2,$3,$4,$5::date,CASE WHEN $3='withdrawn' THEN 'moved_away' END,'test')`, unit, student, event, to, on)
}

// call sends a request as console staff, or for a unit when one is given, and answers the status, the problem code and the invoice.
func (f *invoiceFixture) call(t *testing.T, unit *value.ID, method, path, key, body string) (int, string, invoiceView) {
	t.Helper()
	ctx := tenancy.WithSubject(t.Context(), value.NewID().String())
	if unit == nil {
		ctx = tenancy.WithConsoleIdentity(tenancy.WithSubject(t.Context(), "01a2a850-0000-7000-8000-000000000001"))
	}
	req := httptest.NewRequestWithContext(ctx, method, "/api/v1/billing"+path, strings.NewReader(body))
	if unit != nil {
		req.Header.Set("X-Unit-ID", unit.String())
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	w := httptest.NewRecorder()
	f.handler.ServeHTTP(w, req)
	var problem struct{ Type string }
	var view invoiceView
	if w.Code >= 400 {
		_ = json.Unmarshal(w.Body.Bytes(), &problem)
		return w.Code, problem.Type[strings.LastIndex(problem.Type, "/")+1:], view
	}
	if err := json.Unmarshal(w.Body.Bytes(), &view); err != nil {
		t.Fatal(err)
	}
	return w.Code, "", view
}

func (f *invoiceFixture) member(t *testing.T, subject, role string, unit value.ID) {
	t.Helper()
	f.exec(t, `INSERT INTO access.membership(unit_id,subject,read_only) VALUES($1,$2,$3)`, unit, subject, role == "foundation_board")
	f.exec(t, `INSERT INTO access.membership_role(unit_id,subject,role) VALUES($1,$2,$3)`, unit, subject, role)
}

// asMember reads the invoices of the foundation the way a signed-in member does, past the real resolver.
func (f *invoiceFixture) asMember(t *testing.T, subject, path string, into *invoiceView) int {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), "GET", "/api/v1/billing/foundation/invoices"+path, http.NoBody)
	req.Header.Set(testSubject, subject)
	req.Header.Set(tenancy.FoundationHeader, f.scopes[f.first].Foundation.String())
	w := httptest.NewRecorder()
	f.members.ServeHTTP(w, req)
	if w.Code == 200 {
		if err := json.Unmarshal(w.Body.Bytes(), into); err != nil {
			t.Fatal(err)
		}
	}
	return w.Code
}

func (f *invoiceFixture) issue(t *testing.T, key, from, to, total string) (int, string, invoiceView) {
	t.Helper()
	return f.call(t, nil, "POST", "/console/invoices", key, `{"agreementId":"`+f.agreement.String()+`","fromMonth":"`+from+`","toMonth":"`+to+`","dueOn":"2027-01-24","total":`+total+`}`)
}

func (f *invoiceFixture) want(t *testing.T, what string, code int, problem string, wantCode int, wantProblem string) {
	t.Helper()
	if code != wantCode || problem != wantProblem {
		t.Fatalf("%s: %d %q, want %d %q", what, code, problem, wantCode, wantProblem)
	}
}

// TestInvoiceCountsPricesAndIssues covers 0051 AC-002, AC-004 and the preview.
func TestInvoiceCountsPricesAndIssues(t *testing.T) {
	t.Parallel()
	f := newInvoiceFixture(t)
	preview := "/console/agreements/" + f.agreement.String() + "/invoice-preview?fromMonth=2026-11-01&toMonth="
	code, problem, seen := f.call(t, nil, "GET", preview+"2026-11-01", "", "")
	f.want(t, "preview", code, problem, 200, "")
	// First unit: 30+30+20 student days × 1.000 × 1,3 ÷ 30 = 3.467 up to the floor of 30.000. Second: 15 days, floor 15.000.
	if len(seen.Lines) != 5 || seen.Total != 30_000+15_000+50_000 {
		t.Fatalf("preview %+v", seen)
	}
	days := map[string]int64{}
	for _, l := range seen.Lines {
		if l.Kind == "usage" {
			days[l.UnitID] = l.StudentDays
		}
	}
	if days[f.first.String()] != 80 || days[f.second.String()] != 15 {
		t.Fatalf("student days %v", days)
	}
	for path, want := range map[string]string{"2027-01-01": "month-open", "2027-05-01": "month-outside-agreement"} {
		code, problem, _ := f.call(t, nil, "GET", preview+path, "", "")
		f.want(t, path, code, problem, 409, want)
	}

	f.exec(t, `UPDATE billing.plan SET unit_floor_month=0`)
	code, problem, _ = f.issue(t, "stale", "2026-11-01", "2026-11-01", "95000")
	f.want(t, "changed amounts", code, problem, 409, "usage-changed")
	f.exec(t, `UPDATE billing.plan SET unit_floor_month=30000`)

	code, problem, issued := f.issue(t, "one", "2026-11-01", "2026-11-01", "95000")
	f.want(t, "issue", code, problem, 201, "")
	if issued.Number != "CDK-2027-0001" || issued.State != "open" || issued.Total != 95_000 {
		t.Fatalf("issued %+v", issued)
	}
	code, problem, again := f.issue(t, "one", "2026-11-01", "2026-11-01", "95000")
	f.want(t, "repeat", code, problem, 201, "")
	if again.ID != issued.ID {
		t.Fatal("a repeated request made a second invoice")
	}
	code, problem, _ = f.issue(t, "one", "2026-12-01", "2026-12-01", "1")
	f.want(t, "key for other months", code, problem, 422, "idempotency-key-reused")
	code, problem, december := f.call(t, nil, "GET", strings.Replace(preview, "2026-11-01", "2026-12-01", 1)+"2026-12-01", "", "")
	f.want(t, "December", code, problem, 200, "")
	if december.Total != 60_000 {
		t.Fatalf("the onboarding fee came twice: %+v", december)
	}
	var trail int
	if err := f.owner.QueryRow(t.Context(), `SELECT count(*) FROM audit.entry WHERE action='billing.subscription_close.create'`).Scan(&trail); err != nil || trail != 1 {
		t.Fatalf("audit rows %d, %v", trail, err)
	}
}

// TestInvoiceMonthIsBilledOnce covers 0051 AC-003.
func TestInvoiceMonthIsBilledOnce(t *testing.T) {
	t.Parallel()
	f := newInvoiceFixture(t)
	var wg sync.WaitGroup
	var mu sync.Mutex
	got := map[string]int{}
	for _, key := range []string{"a", "b", "c", "d"} {
		wg.Go(func() {
			_, problem, _ := f.issue(t, key, "2026-11-01", "2026-11-01", "95000")
			mu.Lock()
			defer mu.Unlock()
			got[problem]++
		})
	}
	wg.Wait()
	if got[""] != 1 || got["month-billed"] != 3 {
		t.Fatalf("answers %v", got)
	}
}

// TestInvoicePaymentsAndCancelling covers 0051 AC-005 and AC-006.
func TestInvoicePaymentsAndCancelling(t *testing.T) {
	t.Parallel()
	f := newInvoiceFixture(t)
	_, _, invoice := f.issue(t, "one", "2026-11-01", "2026-12-01", "155000")
	path := "/console/invoices/" + invoice.ID
	pay := func(key, amount, reference string) (int, string, invoiceView) {
		return f.call(t, nil, "POST", path+"/payments", key, `{"amount":`+amount+`,"receivedOn":"2027-01-09","bankReference":"`+reference+`"}`)
	}
	code, problem, _ := pay("p1", "155001", "TRX-1")
	f.want(t, "too much", code, problem, 409, "payment-exceeds-due")
	code, problem, seen := pay("p2", "100000", "TRX-1")
	f.want(t, "first part", code, problem, 200, "")
	if seen.State != "partial" || seen.Paid != 100_000 {
		t.Fatalf("after one part %+v", seen)
	}
	_, _, seen = pay("p2", "100000", "TRX-1")
	if len(seen.Payments) != 1 {
		t.Fatal("a repeated request paid twice")
	}
	code, problem, _ = pay("p3", "5000", "TRX-1")
	f.want(t, "same reference", code, problem, 409, "bank-reference-used")
	_, _, seen = pay("p4", "55000", "TRX-2")
	if seen.State != "paid" {
		t.Fatalf("after both parts %+v", seen)
	}
	for state, want := range map[string]int{"paid": 1, "open": 0} {
		if _, _, list := f.call(t, nil, "GET", "/console/invoices?state="+state, "", ""); len(list.Items) != want {
			t.Fatalf("%d invoices are %s, want %d", len(list.Items), state, want)
		}
	}
	reason := `{"reason":"Salah mencatat transfer"}`
	code, problem, _ = f.call(t, nil, "POST", path+"/cancel", "", reason)
	f.want(t, "cancel a paid invoice", code, problem, 409, "invoice-paid")
	for i, p := range seen.Payments {
		code, problem, seen = f.call(t, nil, "POST", path+"/payments/"+p.ID+"/reverse", "r"+p.ID, reason)
		f.want(t, "reverse", code, problem, 200, "")
		if want := []string{"partial", "open"}[i]; seen.State != want {
			t.Fatalf("after reversal %d: %s", i, seen.State)
		}
		code, problem, _ = f.call(t, nil, "POST", path+"/payments/"+p.ID+"/reverse", "again"+p.ID, reason)
		f.want(t, "reverse twice", code, problem, 409, "payment-reversed")
	}
	code, problem, seen = f.call(t, nil, "POST", path+"/cancel", "", reason)
	f.want(t, "cancel", code, problem, 200, "")
	if seen.State != "cancelled" {
		t.Fatalf("cancelled invoice is %s", seen.State)
	}
	code, problem, _ = pay("p5", "1", "TRX-3")
	f.want(t, "pay a cancelled invoice", code, problem, 409, "invoice-cancelled")
	code, problem, seen = f.issue(t, "two", "2026-11-01", "2026-12-01", "155000")
	f.want(t, "bill again", code, problem, 201, "")
	if seen.Number != "CDK-2027-0002" {
		t.Fatalf("number %s was used again", seen.Number)
	}
}

// TestInvoiceStaysWithTheWholeFoundation covers 0051 AC-007 and FR-010.
func TestInvoiceStaysWithTheWholeFoundation(t *testing.T) {
	t.Parallel()
	f := newInvoiceFixture(t)
	_, _, invoice := f.issue(t, "one", "2026-11-01", "2026-11-01", "95000")
	code, problem, _ := f.call(t, &f.first, "GET", "/invoices/"+invoice.ID, "", "")
	f.want(t, "one of two units", code, problem, 404, "not-found")
	for _, unit := range []value.ID{f.first, f.second} {
		f.member(t, "board", "foundation_board", unit)
	}
	f.member(t, "treasurer", "treasurer", f.first)
	f.member(t, "teller", "teller", f.first)
	seen := invoiceView{}
	if code := f.asMember(t, "board", "/"+invoice.ID, &seen); code != 200 || len(seen.Lines) != len(invoice.Lines) || seen.Total != invoice.Total {
		t.Fatalf("the board sees %d %+v", code, seen)
	}
	for subject, want := range map[string]int{"board": 1, "treasurer": 0} {
		page := invoiceView{}
		if code := f.asMember(t, subject, "", &page); code != 200 || len(page.Items) != want {
			t.Fatalf("%s lists %d %+v", subject, code, page.Items)
		}
	}
	if code := f.asMember(t, "treasurer", "/"+invoice.ID, &seen); code != 404 {
		t.Fatalf("the treasurer of one of two units: %d", code)
	}
	if code := f.asMember(t, "teller", "", &seen); code != 403 {
		t.Fatalf("a teller: %d", code)
	}
	f2 := newInvoiceFixture(t)
	f2.exec(t, `UPDATE flag.feature_flags SET enabled=false WHERE key='billing.subscription_invoices'`)
	code, problem, _ = f2.issue(t, "one", "2026-11-01", "2026-11-01", "95000")
	f2.want(t, "flag off", code, problem, 409, "invoices-off")
}

// TestInvoiceOnboardingFeeIsBilledOnce covers 0051 BR-003: two people bill two months at the same moment.
func TestInvoiceOnboardingFeeIsBilledOnce(t *testing.T) {
	t.Parallel()
	f := newInvoiceFixture(t)
	tx, err := f.owner.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err = tx.Exec(t.Context(), "SELECT pg_advisory_xact_lock(hashtextextended($1, 0))", "invoice:"+f.agreement.String()); err != nil {
		t.Fatal(err)
	}
	months := [][2]string{{"2026-11-01", "95000"}, {"2026-12-01", "110000"}}
	codes, problems := make([]int, 2), make([]string, 2)
	var wg sync.WaitGroup
	for i, m := range months {
		wg.Go(func() { codes[i], problems[i], _ = f.issue(t, m[0], m[0], m[0], m[1]) })
	}
	time.Sleep(time.Second) // Both have priced their month and wait for the agreement.
	if err = tx.Rollback(t.Context()); err != nil {
		t.Fatal(err)
	}
	wg.Wait()
	if codes[0]+codes[1] != 201+409 || problems[0]+problems[1] != "usage-changed" {
		t.Fatalf("codes %v, problems %v", codes, problems)
	}
}

// TestInvoiceCancelledWhileBilling covers 0051 BR-003: the onboarding fee comes back when its invoice is cancelled, so an
// invoice priced without the fee is refused.
func TestInvoiceCancelledWhileBilling(t *testing.T) {
	t.Parallel()
	f := newInvoiceFixture(t)
	_, _, first := f.issue(t, "one", "2026-11-01", "2026-11-01", "95000")
	tx, err := f.owner.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err = tx.Exec(t.Context(), "SELECT pg_advisory_xact_lock(hashtextextended($1, 0))", "invoice:"+f.agreement.String()); err != nil {
		t.Fatal(err)
	}
	var cancelled, issued int
	var problem string
	var wg sync.WaitGroup
	wg.Go(func() {
		cancelled, _, _ = f.call(t, nil, "POST", "/console/invoices/"+first.ID+"/cancel", "", `{"reason":"Salah bulan tagihan"}`)
	})
	waitForLock(t, f.owner) // The cancellation is first in line.
	wg.Go(func() { issued, problem, _ = f.issue(t, "two", "2026-12-01", "2026-12-01", "60000") })
	time.Sleep(time.Second) // The second invoice is priced without the fee and waits as well.
	if err = tx.Rollback(t.Context()); err != nil {
		t.Fatal(err)
	}
	wg.Wait()
	if cancelled != 200 || issued != 409 || problem != "usage-changed" {
		t.Fatalf("cancel %d, issue %d %q", cancelled, issued, problem)
	}
}

// TestInvoiceKeyOnTwoInvoices covers 0051 BR-004: one key never records two payments, not even at the same moment.
func TestInvoiceKeyOnTwoInvoices(t *testing.T) {
	t.Parallel()
	f := newInvoiceFixture(t)
	_, _, first := f.issue(t, "one", "2026-11-01", "2026-11-01", "95000")
	_, _, second := f.issue(t, "two", "2026-12-01", "2026-12-01", "60000")
	tx, err := f.owner.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err = tx.Exec(t.Context(), "LOCK TABLE billing.invoice_payment IN SHARE MODE"); err != nil {
		t.Fatal(err)
	}
	codes, problems := make([]int, 2), make([]string, 2)
	var wg sync.WaitGroup
	for i, id := range []string{first.ID, second.ID} {
		wg.Go(func() {
			codes[i], problems[i], _ = f.call(t, nil, "POST", "/console/invoices/"+id+"/payments", "same", `{"amount":1000,"receivedOn":"2027-01-09","bankReference":"TRX-9"}`)
		})
	}
	time.Sleep(time.Second) // Both have looked for the key and wait to write.
	if err = tx.Rollback(t.Context()); err != nil {
		t.Fatal(err)
	}
	wg.Wait()
	if codes[0]+codes[1] != 200+422 || problems[0]+problems[1] != "idempotency-key-reused" {
		t.Fatalf("codes %v, problems %v", codes, problems)
	}
}

// The second school has no active pupils in November or the first of two December coverage periods.
func TestInvoiceEmptyCoveragePeriods(t *testing.T) {
	t.Parallel()
	f := newInvoiceFixture(t)
	f.exec(t, `UPDATE billing.plan SET unit_floor_month=0`)
	f.exec(t, `UPDATE entitlement.activation SET ends_on='2026-12-05' WHERE unit_id=$1 AND module='attendance'`, f.second)
	f.exec(t, `INSERT INTO entitlement.activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by)
 VALUES(uuidv7(),$1,$2,'finance','2026-12-16','2027-04-30','test')`, f.agreement, f.second)
	var pupil value.ID
	if err := f.owner.QueryRow(t.Context(), `SELECT id FROM people.student WHERE unit_id=$1`, f.second).Scan(&pupil); err != nil {
		t.Fatal(err)
	}
	f.status(t, f.second, pupil, "withdrawn", "withdrawn", "2026-11-01")
	f.status(t, f.second, pupil, "reinstated", "active", "2026-12-10")
	path := "/console/agreements/" + f.agreement.String() + "/invoice-preview?fromMonth=2026-11-01&toMonth=2026-12-01"
	code, problem, seen := f.call(t, nil, "GET", path, "", "")
	f.want(t, "preview", code, problem, 200, "")
	var usage [][3]int64
	for _, l := range seen.Lines {
		if l.Kind == "usage" && l.UnitID == f.second.String() {
			usage = append(usage, [3]int64{int64(l.Days), l.StudentDays, l.Amount})
		}
	}
	// December bills just the last 16 days, at 1,300 per month.
	if len(usage) != 2 || usage[0] != [3]int64{15, 0, 0} || usage[1] != [3]int64{21, 16, 671} {
		t.Fatalf("covered days, student days and charge: %v", usage)
	}
}
