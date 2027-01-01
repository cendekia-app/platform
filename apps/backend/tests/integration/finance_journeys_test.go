//go:build integration

package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules"
	"github.com/cendekia-app/platform/apps/backend/modules/admission"
	"github.com/cendekia-app/platform/apps/backend/modules/auth"
	"github.com/cendekia-app/platform/apps/backend/modules/communication"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

// savingsWorld is a unit booted with every serving module and the real access, people, roster, finance and setting
// providers. Staff, students, class groups, enrolments, memberships and savings accounts are made through the
// operations of the owning modules. Five things have no live operation yet and are inserted as the owner: the
// organisation, the memberships (createMembership is 501), the first operator, the school year with its semesters and grade level (ST-06.12), and the
// sign-in accounts, which Clerk creates in production. The console seeds the entitlements through entitlement.Seeder.
type savingsWorld struct {
	t                                *testing.T
	router                           http.Handler
	unit                             value.ID
	foundationID, yearID, semesterID value.ID
	enrolments                       map[string]value.ID
	bus                              event.Bus
	directory                        auth.Service
	classes                          map[string]value.ID
	subjects                         map[string]string // role -> account subject
	staff                            map[string]value.ID
	students                         map[string]value.ID
	accounts                         map[string]value.ID
	exec                             func(string, ...any)
	last                             *lastCall
	db                               *testpg.Database
	logs                             *bytes.Buffer
	clock                            *movingClock
	files                            *keptFiles
}

// lastCall names the latest call in a failure message. Some tests call from several goroutines at once.
type lastCall struct{ atomic.Value }

func (c *lastCall) String() string { return fmt.Sprint(c.Load()) }

func (w *savingsWorld) call(subject, method, path, body string, headers ...string) *httptest.ResponseRecorder {
	w.t.Helper()
	w.last.Store(method + " " + path)
	req := httptest.NewRequestWithContext(w.t.Context(), method, "/api/v1"+path, strings.NewReader(body))
	req.Header.Set(testSubject, subject)
	req.Header.Set(tenancy.Header, w.unit.String())
	req.Header.Set("Content-Type", "application/json")
	if method == http.MethodPost {
		req.Header.Set("Idempotency-Key", value.NewID().String())
	}
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	rec := httptest.NewRecorder()
	w.router.ServeHTTP(rec, req)
	return rec
}

func (w *savingsWorld) must(rec *httptest.ResponseRecorder, want int) map[string]any {
	w.t.Helper()
	if rec.Code != want {
		w.t.Fatalf("%s: status %d, want %d: %s", w.last, rec.Code, want, rec.Body)
	}
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return out
}

func (w *savingsWorld) id(out map[string]any) value.ID {
	w.t.Helper()
	id, err := value.ParseID(fmt.Sprint(out["id"]))
	if err != nil {
		w.t.Fatalf("no id in %v", out)
	}
	return id
}

func newSavingsWorld(t *testing.T) *savingsWorld {
	t.Helper()
	return savingsWorldOn(t, nil)
}

// savingsWorldOn also activates the named modules, before the first request caches the entitlements.
func savingsWorldOn(t *testing.T, d *testpg.Database, also ...string) *savingsWorld {
	t.Helper()
	return savingsWorldAt(t, d, time.Time{}, also...)
}

func savingsWorldAt(t *testing.T, d *testpg.Database, classStart time.Time, also ...string) *savingsWorld {
	t.Helper()
	mods := make([]fx.Option, 0, len(servingModules)+3)
	for _, m := range servingModules {
		mods = append(mods, m)
	}
	if d == nil {
		d = pg.NewDatabase(t)
		migrate(t, d.OwnerURL, mods...)
	}
	w := &savingsWorld{t: t, last: new(lastCall), db: d, logs: new(bytes.Buffer), staff: map[string]value.ID{}, unit: value.NewID(), classes: map[string]value.ID{}, subjects: map[string]string{}, students: map[string]value.ID{}, accounts: map[string]value.ID{}, files: &keptFiles{kept: map[string][]byte{}}}
	foundation := value.NewID()
	seedOrgUnits(t, d.Owner, foundation, w.unit)
	d.ClearSavings(t, w.unit)
	w.exec = func(sql string, args ...any) {
		t.Helper()
		if _, err := d.Owner.Exec(t.Context(), sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	// The console seeds the unit's agreement and module activations.
	var seeder entitlement.Seeder
	seed := fx.New(app.Kernel(t.Context(), testConfig(d.ConsoleURL), slog.New(slog.DiscardHandler)), entitlement.Module, fx.Populate(&seeder))
	if err := seed.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, seed = seed.Stop(context.WithoutCancel(t.Context())), nil })
	if err := seeder.Seed(tenancy.WithConsole(t.Context()), foundation, w.unit); err != nil {
		t.Fatal(err)
	}
	for _, key := range also {
		w.exec(`INSERT INTO entitlement.activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by)
 SELECT $1,agreement_id,unit_id,$3,starts_on,ends_on,created_by FROM entitlement.activation WHERE unit_id=$2 AND module='finance'`, value.NewID(), w.unit, key)
	}
	w.exec(`INSERT INTO access.membership (unit_id, subject, read_only) VALUES ($1, 'operator', false)`, w.unit)
	w.exec(`INSERT INTO access.membership_role (unit_id, subject, role) VALUES ($1, 'operator', 'operator')`, w.unit)
	year, semester, grade := value.NewID(), value.NewID(), value.NewID()
	w.foundationID, w.yearID, w.semesterID = foundation, year, semester
	w.enrolments = make(map[string]value.ID)
	w.exec(`INSERT INTO roster.school_year(id,unit_id,name,starts_on,ends_on,status) VALUES ($1,$2,'2026/2027','2026-07-01','2027-06-30','active')`, year, w.unit)
	w.exec(`INSERT INTO roster.semester(id,unit_id,school_year_id,number,starts_on,ends_on) VALUES ($1,$2,$3,1,'2026-07-13','2026-12-19'),($4,$2,$3,2,'2027-01-04','2027-06-30')`, value.NewID(), w.unit, year, semester)
	w.exec(`INSERT INTO roster.grade_level(id,unit_id,code,name,position) VALUES ($1,$2,'seven','Seven',7)`, grade, w.unit)

	w.clock = &movingClock{time.Date(2027, 2, 12, 3, 0, 0, 0, time.UTC)}
	today := w.clock.now
	if !classStart.IsZero() {
		w.clock.now = classStart
	}
	w.router = signedInHandlerWithLog(t, d.AppURL, slog.New(slog.NewJSONHandler(w.logs, nil)), append(mods, modules.BindRelations,
		fx.Populate(&w.bus, &w.directory),
		fx.Replace(fx.Annotate(w.clock, fx.As(new(value.Clock)))), fx.Provide(func() admission.Files { return w.files }, func() communication.Files { return w.files }),
	)...)

	w.subjects["operator"] = "operator" // the console grants the first operator; they then act as their own account
	// Staff, each with a sign-in account and a membership for their role.
	for _, s := range []struct{ role, position string }{
		{"operator", "operator"}, {"homeroom_a", "teacher"}, {"homeroom_b", "teacher"}, {"teller", "administration"}, {"treasurer", "treasurer"},
	} {
		staff := w.id(w.must(w.call(w.subjects["operator"], "POST", "/people/staff", fmt.Sprintf(`{"fullName":"Staf %s","gender":"female","assignment":{"position":"%s","startsOn":"2026-07-13"}}`, s.role, s.position)), 201))
		account := value.NewID()
		w.exec(`INSERT INTO auth.account(id,clerk_user_id,kind,staff_id,foundation_id) VALUES ($1,$2,'staff',$3,$4)`, account, account.String(), staff, foundation)
		role := strings.TrimSuffix(strings.TrimSuffix(s.role, "_a"), "_b")
		if role == "homeroom" {
			role = "homeroom_teacher"
		}
		w.exec(`INSERT INTO access.membership(unit_id,account_id,foundation_id,read_only) VALUES ($1,$2,$3,false)`, w.unit, account, foundation)
		w.exec(`INSERT INTO access.membership_role(unit_id,account_id,role) VALUES ($1,$2,$3)`, w.unit, account, role)
		w.subjects[s.role] = account.String()
		w.staff[s.role] = staff
		if s.position == "teacher" {
			class := w.id(w.must(w.call(w.subjects["operator"], "POST", "/roster/class-groups", fmt.Sprintf(`{"schoolYearId":"%s","gradeLevelId":"%s","name":"7%s","homeroomStaffId":"%s"}`, year, grade, strings.ToUpper(s.role[len(s.role)-1:]), staff)), 201))
			w.classes[s.role] = class
		}
	}
	// Two students in 7A, one in 7B and one at the teller desk, in 7A.
	for _, s := range []struct{ name, class string }{{"a1", "homeroom_a"}, {"a2", "homeroom_a"}, {"b1", "homeroom_b"}, {"desk", "homeroom_a"}} {
		student := w.id(w.must(w.call(w.subjects["operator"], "POST", "/people/students", fmt.Sprintf(`{"fullName":"Siswa %s","nis":"%s","gender":"male","birthDate":"2012-03-04","admission":{"kind":"new"}}`, s.name, "1"+s.name)), 201))
		enrolment := w.must(w.call(w.subjects["operator"], "POST", "/roster/enrolments", fmt.Sprintf(`{"studentId":"%s","semesterId":"%s","classGroupId":"%s","effectiveFrom":"2027-01-04"}`, student, semester, w.classes[s.class])), 201)
		w.enrolments[s.name] = w.id(enrolment)
		w.students[s.name] = student
		w.accounts[s.name] = w.id(w.must(w.call(w.subjects["treasurer"], "POST", "/finance/savings/accounts", fmt.Sprintf(`{"studentId":"%s"}`, student)), 201))
	}
	w.clock.now = today
	return w
}

func (w *savingsWorld) accountIDs(rec *httptest.ResponseRecorder) []string {
	w.t.Helper()
	var page struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &page) != nil {
		w.t.Fatalf("%s: %d %s", w.last, rec.Code, rec.Body)
	}
	ids := make([]string, len(page.Items))
	for i, it := range page.Items {
		ids[i] = it.ID
	}
	return ids
}

func TestSavingsListAndDetailByRole(t *testing.T) {
	t.Parallel()
	w := newSavingsWorld(t)
	treasurer, homeroom := w.subjects["treasurer"], w.subjects["homeroom_a"]
	all := w.accountIDs(w.call(treasurer, "GET", "/finance/savings/accounts", ""))
	for _, n := range []string{"a1", "a2", "b1", "desk"} {
		if !slices.Contains(all, w.accounts[n].String()) {
			t.Errorf("treasurer list misses %s", n)
		}
	}
	own := w.accountIDs(w.call(homeroom, "GET", "/finance/savings/accounts?classGroupId="+w.classes["homeroom_a"].String(), ""))
	if len(own) != 3 || slices.Contains(own, w.accounts["b1"].String()) {
		t.Errorf("homeroom list of own class = %v", own)
	}
	if rec := w.call(homeroom, "GET", "/finance/savings/accounts?classGroupId="+w.classes["homeroom_b"].String(), ""); rec.Code != http.StatusNotFound && len(w.accountIDs(rec)) != 0 {
		t.Errorf("homeroom list of another class: %d %s", rec.Code, rec.Body)
	}
	w.must(w.call(homeroom, "GET", "/finance/savings/accounts/"+w.accounts["a1"].String(), ""), 200)
	w.must(w.call(homeroom, "GET", "/finance/savings/accounts/"+w.accounts["b1"].String(), ""), 404)
	w.must(w.call(treasurer, "GET", "/finance/savings/accounts/"+w.accounts["b1"].String(), ""), 200)
}

func TestSavingsDepositsByRole(t *testing.T) {
	t.Parallel()
	w := newSavingsWorld(t)
	homeroom, teller, treasurer := w.subjects["homeroom_a"], w.subjects["teller"], w.subjects["treasurer"]
	own := fmt.Sprintf(`{"classGroupId":"%s","lines":[{"accountId":"%s","amount":10000},{"accountId":"%s","amount":5000}]}`, w.classes["homeroom_a"], w.accounts["a1"], w.accounts["a2"])
	w.must(w.call(homeroom, "POST", "/finance/savings/deposits/collective", own), 201)
	other := fmt.Sprintf(`{"classGroupId":"%s","lines":[{"accountId":"%s","amount":10000}]}`, w.classes["homeroom_b"], w.accounts["b1"])
	w.must(w.call(homeroom, "POST", "/finance/savings/deposits/collective", other), 404)
	mixed := strings.Replace(own, w.accounts["a2"].String(), w.accounts["b1"].String(), 1)
	w.must(w.call(homeroom, "POST", "/finance/savings/deposits/collective", mixed), http.StatusNotFound)
	// A class deposit waits for the treasurer's count (FR-016): the balance stays and the amount is pending.
	a1 := w.must(w.call(treasurer, "GET", "/finance/savings/accounts/"+w.accounts["a1"].String(), ""), 200)
	if a1["balance"] != float64(0) || a1["pendingAmount"] != float64(10000) {
		t.Errorf("after the class deposit: balance %v, pending %v, want 0 and 10000", a1["balance"], a1["pendingAmount"])
	}
	if got := w.must(w.call(treasurer, "GET", "/finance/savings/accounts/"+w.accounts["b1"].String(), ""), 200)["balance"]; got != float64(0) {
		t.Errorf("another class was credited: %v", got)
	}

	w.exec(`INSERT INTO flag.feature_flags (key, unit_id, enabled) VALUES ('finance.teller_deposit', $1, true)`, w.unit)
	atDesk := fmt.Sprintf(`{"accountId":"%s","amount":7000}`, w.accounts["desk"])
	refused := w.must(w.call(teller, "POST", "/finance/savings/deposits/teller", atDesk), 422)
	if !strings.HasSuffix(fmt.Sprint(refused["type"]), "channel-not-enabled") {
		t.Fatalf("default teller policy: %v", refused)
	}
	w.enableTeller()
	// The teller takes any student's deposit, but not through a blocked card, and not into a closed account.
	w.must(w.call(teller, "POST", "/finance/savings/deposits/teller", atDesk), 201)
	card := value.NewID()
	w.exec(`INSERT INTO finance.savings_card(id,unit_id,account_id,code,issue_key,status,issued_at,blocked_at,blocked_reason) VALUES ($1,$2,$3,'AAAAAAAAAAAAAAAAAAAAAAAAAA','card-1','blocked',now(),now(),'lost')`, card, w.unit, w.accounts["desk"])
	blocked := w.call(teller, "POST", "/finance/savings/deposits/teller", fmt.Sprintf(`{"accountId":"%s","amount":7000,"cardId":"%s"}`, w.accounts["desk"], card))
	if blocked.Code != http.StatusConflict || !strings.Contains(blocked.Body.String(), "card-blocked") {
		t.Errorf("blocked card: %d %s", blocked.Code, blocked.Body)
	}
	if got := w.must(w.call(treasurer, "GET", "/finance/savings/accounts/"+w.accounts["desk"].String(), ""), 200)["pendingAmount"]; got != float64(7000) {
		t.Errorf("a refused deposit changed the pending amount: %v", got)
	}
	// A disputed handover keeps the pending amount from whoever still has to recount that cash.
	w.exec(`INSERT INTO flag.feature_flags (key, unit_id, enabled) VALUES ('finance.cash_custody', $1, true)`, w.unit)
	var cash value.ID
	if err := w.db.Owner.QueryRow(t.Context(), `SELECT id FROM finance.ledger_account WHERE unit_id=$1 AND kind='custody_cash' AND holder_id=$2`, w.unit, w.staff["teller"]).Scan(&cash); err != nil {
		t.Fatal(err)
	}
	handover := w.must(w.call(teller, "POST", "/finance/savings/handovers", fmt.Sprintf(`{"custodyAccountId":"%s"}`, cash), "Idempotency-Key", "handover"), 201)
	w.must(w.call(treasurer, "POST", "/finance/savings/handovers/"+w.id(handover).String()+"/count", `{"countedAmount":5000}`,
		"Idempotency-Key", "short", "If-Match", fmt.Sprintf(`"%v"`, handover["version"])), 200)
	if got := w.must(w.call(treasurer, "GET", "/finance/savings/accounts/"+w.accounts["desk"].String(), ""), 200)["pendingAmount"]; got != nil {
		t.Errorf("pending amount under a disputed handover for treasurer: %v, want omitted", got)
	}
	if got := w.must(w.call(teller, "GET", "/finance/savings/accounts/"+w.accounts["desk"].String(), ""), 200)["pendingAmount"]; got != float64(7000) {
		t.Errorf("pending amount under a disputed handover for teller: %v, want 7000", got)
	}
	w.must(w.call(treasurer, "POST", "/finance/savings/accounts/"+w.accounts["b1"].String()+"/close", "", "If-Match", `"1"`), 200)
	closed := w.call(teller, "POST", "/finance/savings/deposits/teller", fmt.Sprintf(`{"accountId":"%s","amount":7000}`, w.accounts["b1"]))
	if w.must(closed, http.StatusConflict)["type"] != "https://cendekia.app/problems/account-closed" {
		t.Errorf("closed account via the teller: %d %s", closed.Code, closed.Body)
	}
	if got := w.must(w.call(treasurer, "GET", "/finance/savings/accounts/"+w.accounts["b1"].String(), ""), 200); got["status"] != "closed" || got["pendingAmount"] != float64(0) {
		t.Errorf("closed account after the refused deposit: status %v, pending %v", got["status"], got["pendingAmount"])
	}
}
