//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/jackc/pgx/v5"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

type movingClock struct{ now time.Time }

func (c *movingClock) Now() time.Time { return c.now }

// openMoney reports savings for every graduate.
type openMoney struct{}

func (openMoney) CheckRollover(_ context.Context, _ pgx.Tx, c roster.RolloverCohort) ([]roster.RolloverCheck, error) {
	if len(c.Graduates) == 0 {
		return nil, nil
	}
	total := value.Rupiah(50000)
	return []roster.RolloverCheck{{Code: "graduates_savings", Severity: "warning", Count: int32(len(c.Graduates)), Total: &total}}, nil
}

type rolloverFixture struct {
	t                                *testing.T
	d                                *testpg.Database
	unit, foundation, year           value.ID
	first, second                    value.ID // semesters of the active year
	fourA, fourB, fiveA, fiveB, sixA value.ID
	teacher                          value.ID // leads every class
	trail                            *rosterTrail
	clock                            *movingClock
	svc                              roster.Service
	bus                              event.Bus
	mux                              *http.ServeMux
	permissions                      *rosterPermissions
}

// newRolloverFixture is a unit with grades 4 to 6 on 10 June 2027, inside semester 2.
func newRolloverFixture(t *testing.T) *rolloverFixture {
	t.Helper()
	f := &rolloverFixture{
		t: t, d: pg.NewDatabase(t), unit: value.NewID(), foundation: value.NewID(), year: value.NewID(), first: value.NewID(), second: value.NewID(),
		teacher: value.NewID(), trail: &rosterTrail{}, clock: &movingClock{time.Date(2027, 6, 10, 3, 0, 0, 0, time.UTC)},
		permissions: &rosterPermissions{allowed: access.Filter{All: true}},
	}
	migrate(t, f.d.OwnerURL, roster.Module, people.Module, audit.Module)
	f.exec("INSERT INTO roster.school_year(id,unit_id,name,starts_on,ends_on,status) VALUES ($1,$2,'2026/2027','2026-07-01','2027-06-30','active')", f.year, f.unit)
	f.exec("INSERT INTO roster.semester(id,unit_id,school_year_id,number,starts_on,ends_on) VALUES ($1,$2,$3,1,'2026-07-13','2026-12-18'),($4,$2,$3,2,'2027-01-04','2027-06-30')", f.first, f.unit, f.year, f.second)
	f.exec("INSERT INTO people.staff(id,unit_id,foundation_id,full_name,name_key,gender) VALUES ($1,$2,$3,'Guru Contoh','guru contoh','female')", f.teacher, f.unit, f.foundation)
	f.exec("INSERT INTO people.staff_assignment(id,unit_id,foundation_id,staff_id,position,starts_on) VALUES ($1,$2,$3,$4,'teacher','2026-07-01')", value.NewID(), f.unit, f.foundation, f.teacher)
	grades := map[int]value.ID{4: value.NewID(), 5: value.NewID(), 6: value.NewID()}
	for n, id := range grades {
		f.exec("INSERT INTO roster.grade_level(id,unit_id,code,name,position) VALUES ($1,$2,$3,$4,$5)", id, f.unit, fmt.Sprintf("g%d", n), fmt.Sprintf("Kelas %d", n), n)
	}
	for _, c := range []struct {
		id    *value.ID
		grade int
		name  string
	}{{&f.fourA, 4, "4A"}, {&f.fourB, 4, "4B"}, {&f.fiveA, 5, "5A"}, {&f.fiveB, 5, "5B"}, {&f.sixA, 6, "6A"}} {
		*c.id = value.NewID()
		f.exec("INSERT INTO roster.class_group(id,unit_id,school_year_id,grade_level_id,name) VALUES ($1,$2,$3,$4,$5)", *c.id, f.unit, f.year, grades[c.grade], c.name)
		f.exec("INSERT INTO roster.homeroom_assignment(id,unit_id,class_group_id,staff_id,effective_from,reason,recorded_by) VALUES ($1,$2,$3,$4,'2026-07-01','assigned','seed')", value.NewID(), f.unit, *c.id, f.teacher)
	}
	f.exec("INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('roster.rollover',$1,true)", f.unit)

	var routes app.RoutesIn
	instance := fx.New(app.Kernel(f.as("operator"), testConfig(f.d.AppURL), slog.New(slog.DiscardHandler)), people.Module, roster.Module, audit.Module,
		fx.Decorate(func(real audit.Service) audit.Service { f.trail.Service = real; return f.trail }),
		fx.Replace(fx.Annotate(f.clock, fx.As(new(value.Clock)))),
		fx.Provide(func() access.Service { return f.permissions }, func() entitlement.Service { return rosterCore{} },
			fx.Annotate(func() roster.RolloverChecker { return openMoney{} }, fx.ResultTags(`group:"roster.rollover_checks"`))),
		fx.Populate(&routes, &f.svc, &f.bus))
	if err := instance.Start(f.as("operator")); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = instance.Stop(context.Background()) })
	f.mux = http.NewServeMux()
	api := humago.New(f.mux, huma.DefaultConfig("Rollover test", "1"))
	for _, r := range routes.All {
		if r.Module == roster.Name {
			r.Contracts(app.Contracts{Unit: api, Global: api, Allow: func(huma.Context, string) bool { return true }})
		}
	}
	return f
}

func (f *rolloverFixture) exec(sql string, args ...any) {
	f.t.Helper()
	if _, err := f.d.Owner.Exec(f.t.Context(), sql, args...); err != nil {
		f.t.Fatal(err)
	}
}

func (f *rolloverFixture) count(sql string, args ...any) int {
	f.t.Helper()
	var n int
	if err := f.d.Owner.QueryRow(f.t.Context(), sql, args...).Scan(&n); err != nil {
		f.t.Fatal(err)
	}
	return n
}

func (f *rolloverFixture) as(subject string) context.Context { return f.in(f.unit, subject) }

func (f *rolloverFixture) in(unit value.ID, subject string) context.Context {
	return tenancy.With(tenancy.WithSubject(f.t.Context(), subject), tenancy.Scope{Unit: unit, Foundation: f.foundation, Subject: subject, Write: true})
}

// pupils adds n active pupils to a class for semester 2, or to no class.
func (f *rolloverFixture) pupils(class, semester value.ID, n int) []value.ID {
	f.t.Helper()
	out := make([]value.ID, n)
	batch := &pgx.Batch{}
	for i := range out {
		out[i] = value.NewID()
		batch.Queue("INSERT INTO people.student(id,unit_id,foundation_id,full_name,name_key,gender,birth_date,admission_kind,status,status_since) VALUES ($1,$2,$3,'Murid Contoh','murid contoh','male','2015-01-01','new','active','2026-07-01')", out[i], f.unit, f.foundation)
		if class == (value.ID{}) {
			continue
		}
		enrolment := value.NewID()
		batch.Queue("INSERT INTO roster.enrolment(id,unit_id,student_id,semester_id) VALUES ($1,$2,$3,$4)", enrolment, f.unit, out[i], semester)
		batch.Queue("INSERT INTO roster.placement(id,unit_id,enrolment_id,class_group_id,effective_from,recorded_by) SELECT $1,$2,$3,$4,starts_on,'seed' FROM roster.semester WHERE id=$5", value.NewID(), f.unit, enrolment, class, semester)
	}
	if err := f.d.Owner.SendBatch(f.t.Context(), batch).Close(); err != nil {
		f.t.Fatal(err)
	}
	return out
}

type rolloverView struct {
	ID           value.ID
	Status       string
	Stale        bool
	TargetYearID value.ID
	Version      int
	SecondPerson bool
	Checks       []struct {
		Code        string
		Count       int
		TotalAmount int64
	}
	Classes []struct {
		Name                                             string
		Pupils, Promoted, Repeated, Graduated, Undecided int
		Targets                                          []struct {
			ClassGroupID value.ID
			Name         string
			Count        int
		}
	}
}

func (f *rolloverFixture) send(ctx context.Context, method, path, body, match string) *httptest.ResponseRecorder {
	f.t.Helper()
	req := httptest.NewRequestWithContext(ctx, method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Idempotency-Key", value.NewID().String())
	if match != "" {
		req.Header.Set("If-Match", match)
	}
	w := httptest.NewRecorder()
	f.mux.ServeHTTP(w, req)
	return w
}

// want sends a request on the plan and expects a status, plus a problem when it is refused.
func (f *rolloverFixture) want(subject, method, path, body string, v *rolloverView, status int, problem string) {
	f.t.Helper()
	match := ""
	if v.Version > 0 {
		match = fmt.Sprintf("%q", fmt.Sprint(v.Version))
	}
	w := f.send(f.as(subject), method, path, body, match)
	if w.Code != status || !strings.Contains(w.Body.String(), problem) {
		f.t.Fatalf("%s %s = %d %s, want %d %s", method, path, w.Code, w.Body, status, problem)
	}
	if status < 300 {
		*v = rolloverView{}
		if err := json.Unmarshal(w.Body.Bytes(), v); err != nil {
			f.t.Fatal(err)
		}
	}
}

func (f *rolloverFixture) start() *rolloverView {
	f.t.Helper()
	v := &rolloverView{}
	f.want("operator", "POST", "/year-rollovers", fmt.Sprintf(`{"sourceYearId":"%s"}`, f.year), v, 201, "")
	return v
}

func (f *rolloverFixture) decide(v *rolloverView, body string, status int, problem string) {
	f.t.Helper()
	f.want("operator", "POST", "/year-rollovers/"+v.ID.String()+"/decisions", body, v, status, problem)
}

func (f *rolloverFixture) graduate(v *rolloverView) {
	f.t.Helper()
	f.decide(v, fmt.Sprintf(`{"sourceClassGroupId":"%s","outcome":"graduate","decisionReference":"SK-1","graduatesOn":"2027-06-09"}`, f.sixA), 200, "")
}

func (f *rolloverFixture) submit(v *rolloverView, status int, problem string) {
	f.t.Helper()
	f.want("operator", "POST", "/year-rollovers/"+v.ID.String()+"/submit", "", v, status, problem)
}

func (f *rolloverFixture) lock(subject string, v *rolloverView, acknowledged bool, status int, problem string) {
	f.t.Helper()
	f.want(subject, "POST", "/year-rollovers/"+v.ID.String()+"/lock", fmt.Sprintf(`{"approvalReference":"SK-9","acknowledgeWarnings":%t}`, acknowledged), v, status, problem)
}

func (f *rolloverFixture) refresh(v *rolloverView) {
	f.t.Helper()
	f.want("operator", "GET", "/year-rollovers/"+v.ID.String(), "", v, 200, "")
}

func (f *rolloverFixture) firstDay() { f.clock.now = time.Date(2027, 7, 1, 1, 0, 0, 0, time.UTC) }

// target finds the copied class by name.
func (f *rolloverFixture) target(v *rolloverView, name string) value.ID {
	f.t.Helper()
	var id value.ID
	if err := f.d.Owner.QueryRow(f.t.Context(), "SELECT id FROM roster.class_group WHERE school_year_id=$1 AND name=$2", v.TargetYearID, name).Scan(&id); err != nil {
		f.t.Fatal(err)
	}
	return id
}

func (f *rolloverFixture) classOn(student value.ID, on string) value.ID {
	f.t.Helper()
	day, err := value.ParseDate(on)
	if err != nil {
		f.t.Fatal(err)
	}
	id, err := f.svc.ClassGroupOf(f.as("operator"), student, day)
	if err != nil && !errors.Is(err, roster.ErrNotFound) {
		f.t.Fatal(err)
	}
	return id
}

func TestRolloverOpensTheNextYear(t *testing.T) {
	t.Parallel()
	f := newRolloverFixture(t)
	four, repeater, six := f.pupils(f.fourA, f.second, 2), f.pupils(f.fourB, f.second, 1)[0], f.pupils(f.sixA, f.second, 2)
	loose := f.pupils(value.ID{}, f.second, 1)[0]

	// AC-001: the next year, its classes and a proposal.
	v := f.start()
	if v.Classes[0].Name != "4A" || v.Classes[0].Promoted != 2 || v.Classes[0].Targets[0].Name != "5A" || v.Classes[4].Undecided != 2 {
		t.Fatalf("proposal: %+v", v.Classes)
	}
	if n := f.count("SELECT count(*) FROM roster.class_group WHERE school_year_id=$1", v.TargetYearID); n != 5 {
		t.Fatalf("copied %d classes", n)
	}
	if w := f.send(f.as("operator"), "POST", "/year-rollovers", fmt.Sprintf(`{"sourceYearId":"%s"}`, f.year), ""); w.Code != 409 || !strings.Contains(w.Body.String(), "rollover-exists") {
		t.Fatalf("second plan = %d %s", w.Code, w.Body)
	}
	f.submit(v, 409, "rollover-blocked")

	// AC-002: whole class, one pupil, and refusals.
	f.graduate(v)
	fourNext, fiveNext := f.target(v, "4B"), f.target(v, "5A")
	pick := func(student value.ID, rest string) string {
		return fmt.Sprintf(`{"studentIds":["%s"],%s}`, student, rest)
	}
	f.decide(v, pick(repeater, fmt.Sprintf(`"outcome":"repeat","targetClassGroupId":"%s"`, fourNext)), 422, "rollover-decision-invalid")
	f.decide(v, pick(four[0], fmt.Sprintf(`"outcome":"promote","targetClassGroupId":"%s"`, fourNext)), 422, "rollover-decision-invalid")
	f.decide(v, pick(repeater, fmt.Sprintf(`"outcome":"repeat","targetClassGroupId":"%s","reason":"attendance","decisionReference":"Rapat 3"`, fourNext)), 200, "")
	f.decide(v, pick(loose, fmt.Sprintf(`"outcome":"promote","targetClassGroupId":"%s"`, fiveNext)), 200, "")

	// AC-003: a change after submission returns the plan to draft, a new pupil makes it stale.
	f.submit(v, 200, "")
	f.decide(v, pick(loose, fmt.Sprintf(`"outcome":"promote","targetClassGroupId":"%s"`, fourNext)), 200, "")
	if v.Status != "draft" {
		t.Fatalf("status %s after a change", v.Status)
	}
	f.submit(v, 200, "")

	// AC-004: early, same person, warnings, stale.
	f.lock("principal", v, true, 409, "rollover-too-early")
	f.firstDay()
	f.lock("operator", v, true, 422, "same-person-refused")
	f.lock("principal", v, false, 409, "rollover-blocked")
	late := f.pupils(f.fiveB, f.second, 1)[0]
	f.lock("principal", v, true, 409, "rollover-stale")
	f.refresh(v)
	if !v.Stale {
		t.Fatal("plan is not stale")
	}
	f.want("principal", "POST", "/year-rollovers/"+v.ID.String()+"/return", "", v, 200, "")
	f.decide(v, pick(late, fmt.Sprintf(`"outcome":"promote","targetClassGroupId":"%s"`, f.target(v, "6A"))), 200, "")
	f.submit(v, 200, "")
	f.lock("principal", v, true, 200, "")
	if v.Status != "locked" || v.Classes[4].Graduated != 2 || v.Classes[1].Repeated != 1 {
		t.Fatalf("locked: %+v", v)
	}
	if f.count("SELECT count(*) FROM roster.school_year WHERE (id=$1 AND status='closed') OR (id=$2 AND status='active')", f.year, v.TargetYearID) != 2 {
		t.Fatal("years did not switch")
	}
	for student, class := range map[value.ID]value.ID{four[0]: fiveNext, repeater: fourNext, loose: fourNext, late: f.target(v, "6A"), six[0]: {}} {
		if got := f.classOn(student, "2027-07-20"); got != class {
			t.Errorf("class = %v, want %v", got, class)
		}
	}
	if f.classOn(six[0], "2027-06-01") != f.sixA || f.classOn(four[0], "2027-06-01") != f.fourA {
		t.Error("history changed")
	}
	if f.count("SELECT count(*) FROM people.student WHERE id=ANY($1) AND status='graduated'", six) != 2 {
		t.Error("graduates are still active")
	}
	if f.count("SELECT count(DISTINCT action) FROM audit.entry WHERE action IN ('roster.rollover.create','roster.rollover.decide','roster.rollover.submit','roster.rollover.return','roster.rollover.lock')") != 5 {
		t.Error("no audit trail")
	}

	f.lock("principal", v, true, 409, "rollover-locked")

	// The status events that follow find nothing left to end.
	rows, err := f.d.Owner.Query(t.Context(), "SELECT name,payload FROM people.outbox WHERE unit_id=$1", f.unit)
	if err != nil {
		t.Fatal(err)
	}
	type sent struct {
		Name    string
		Payload json.RawMessage
	}
	published, err := pgx.CollectRows(rows, pgx.RowToStructByPos[sent])
	if err != nil || len(published) != 2 {
		t.Fatalf("%d events: %v", len(published), err)
	}
	const ended = "SELECT coalesce(sum(version),0) FROM roster.enrolment WHERE unit_id=$1"
	before := f.count(ended, f.unit)
	for _, p := range published {
		e, err := event.New(p.Name, f.unit, f.clock.Now(), p.Payload)
		if err != nil {
			t.Fatal(err)
		}
		if err := f.bus.Dispatch(f.as("relay"), e); err != nil {
			t.Fatal(err)
		}
	}
	if f.count(ended, f.unit) != before {
		t.Error("an event changed a closed year")
	}

	// AC-006: the old year is history.
	for path, body := range map[string]string{
		"/class-groups/" + f.fourA.String() + "/homeroom": fmt.Sprintf(`{"staffId":"%s","effectiveFrom":"2027-06-20"}`, f.teacher),
		"/semesters/" + f.second.String() + "/continue":   "",
	} {
		if w := f.send(f.as("operator"), "POST", path, body, `"1"`); w.Code != 409 || !strings.Contains(w.Body.String(), "school-year-closed") {
			t.Errorf("%s in a closed year = %d %s", path, w.Code, w.Body)
		}
	}
	body := fmt.Sprintf(`{"studentId":"%s","semesterId":"%s","classGroupId":"%s","effectiveFrom":"2027-06-20"}`, f.pupils(value.ID{}, f.second, 1)[0], f.second, f.fourA)
	if w := f.send(f.as("operator"), "POST", "/enrolments", body, ""); w.Code != 409 || !strings.Contains(w.Body.String(), "school-year-closed") {
		t.Errorf("enrolment in a closed year = %d %s", w.Code, w.Body)
	}
	led, err := f.svc.ClassGroupsLedBy(f.as("operator"), f.teacher, value.Today(f.clock))
	if err != nil || len(led) != 5 {
		t.Fatalf("leads %d classes: %v", len(led), err)
	}
	for _, id := range led {
		if id == f.fourA {
			t.Error("still leads a class of the closed year")
		}
	}
}

// BR-005: the history contains only the pupils the principal actually approved.
func TestRolloverLeavesOutWithdrawnPupils(t *testing.T) {
	t.Parallel()
	f := newRolloverFixture(t)
	four := f.pupils(f.fourA, f.second, 2)
	f.pupils(f.sixA, f.second, 1)
	v := f.start()
	f.graduate(v)
	f.exec("UPDATE people.student SET status='withdrawn', status_since='2027-06-10' WHERE id=$1", four[0])
	f.submit(v, 200, "")
	if v.Classes[0].Promoted != 1 {
		t.Fatal("expected one promotion at submission")
	}
	f.firstDay()
	f.lock("principal", v, true, 200, "")
	f.refresh(v)
	if v.Classes[0].Pupils != 1 || v.Classes[0].Promoted != 1 || v.Classes[4].Graduated != 1 {
		t.Fatalf("locked history has %d pupils in 4A, %d promoted and %d graduates", v.Classes[0].Pupils, v.Classes[0].Promoted, v.Classes[4].Graduated)
	}
}

// AC-005: the audit log refusing the last record undoes everything.
func TestRolloverFailureLeavesTheOldYear(t *testing.T) {
	t.Parallel()
	f := newRolloverFixture(t)
	f.pupils(f.fourA, f.second, 3)
	six := f.pupils(f.sixA, f.second, 1)
	v := f.start()
	f.graduate(v)
	f.submit(v, 200, "")
	f.firstDay()
	events := f.count("SELECT count(*) FROM people.outbox")
	f.trail.fail = true
	f.lock("principal", v, true, 503, "")
	f.trail.fail = false
	if f.count("SELECT count(*) FROM roster.school_year WHERE id=$1 AND status='active'", f.year) != 1 ||
		f.count("SELECT count(*) FROM people.student WHERE id=ANY($1) AND status='active'", six) != 1 ||
		f.count("SELECT count(*) FROM people.outbox") != events ||
		f.count("SELECT count(*) FROM roster.enrolment e JOIN roster.semester s ON s.id=e.semester_id WHERE s.school_year_id=$1", v.TargetYearID) != 0 {
		t.Fatal("a failed opening left something behind")
	}
	f.lock("principal", v, true, 200, "")
}

// AC-008: semester 2 continues semester 1, once.
func TestContinueSemester(t *testing.T) {
	t.Parallel()
	f := newRolloverFixture(t)
	f.clock.now = time.Date(2027, 1, 4, 1, 0, 0, 0, time.UTC)
	four := f.pupils(f.fourA, f.first, 2)
	left := f.pupils(f.fourB, f.first, 1)[0]
	f.exec("UPDATE people.student SET status='withdrawn' WHERE id=$1", left)
	path := "/semesters/" + f.second.String() + "/continue"
	for _, want := range []string{`"placed":2`, `"placed":0`} {
		if w := f.send(f.as("operator"), "POST", path, "", ""); w.Code != 200 || !strings.Contains(w.Body.String(), want) {
			t.Fatalf("continue = %d %s, want %s", w.Code, w.Body, want)
		}
	}
	if f.classOn(four[0], "2027-02-01") != f.fourA || f.classOn(left, "2027-02-01") != (value.ID{}) {
		t.Error("wrong classes in semester 2")
	}
	if w := f.send(f.as("operator"), "POST", "/semesters/"+f.first.String()+"/continue", "", ""); w.Code != 409 {
		t.Errorf("semester 1 = %d", w.Code)
	}
}

// AC-009: another unit sees nothing and can change nothing.
func TestRolloverIsolation(t *testing.T) {
	t.Parallel()
	f := newRolloverFixture(t)
	mine := f.pupils(f.fourA, f.second, 1)[0]
	v := f.start()
	other := value.NewID()
	f.exec("INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('roster.rollover',$1,true)", other)
	foreign := f.in(other, "operator")
	path := "/year-rollovers/" + v.ID.String()
	for _, c := range []struct{ method, path, body string }{
		{"GET", path, ""},
		{"GET", path + "/students", ""},
		{"POST", path + "/submit", ""},
		{"POST", path + "/return", ""},
		{"POST", path + "/lock", `{"approvalReference":"SK-9","acknowledgeWarnings":true}`},
		{"POST", path + "/decisions", fmt.Sprintf(`{"studentIds":["%s"],"outcome":"promote","targetClassGroupId":"%s"}`, mine, f.target(v, "5B"))},
		{"POST", "/year-rollovers", fmt.Sprintf(`{"sourceYearId":"%s"}`, f.year)},
		{"POST", "/semesters/" + f.second.String() + "/continue", ""},
	} {
		if w := f.send(foreign, c.method, c.path, c.body, `"1"`); w.Code != 404 {
			t.Errorf("%s %s = %d %s", c.method, c.path, w.Code, w.Body)
		}
	}
	if w := f.send(foreign, "GET", "/year-rollovers", "", ""); w.Code != 200 || strings.Contains(w.Body.String(), v.ID.String()) {
		t.Errorf("list = %d %s", w.Code, w.Body)
	}
}

// The rollout switch hides the plan from a unit that is not part of it.
func TestRolloverIsOffByDefault(t *testing.T) {
	t.Parallel()
	f := newRolloverFixture(t)
	f.exec("DELETE FROM flag.feature_flags WHERE unit_id=$1", f.unit)
	if w := f.send(f.as("operator"), "GET", "/year-rollovers", "", ""); w.Code != 404 {
		t.Errorf("list = %d %s", w.Code, w.Body)
	}
}

// AC-010: 1,000 pupils in under a minute.
func TestRolloverOfAThousandPupils(t *testing.T) {
	t.Parallel()
	f := newRolloverFixture(t)
	for _, class := range []value.ID{f.fourA, f.fourB, f.fiveA} {
		f.pupils(class, f.second, 250)
	}
	f.pupils(f.sixA, f.second, 250)
	v := f.start()
	// 5A and 5B both go to 6A, the only class of grade 6.
	f.graduate(v)
	f.submit(v, 200, "")
	f.firstDay()
	began := time.Now()
	f.lock("principal", v, true, 200, "")
	took := time.Since(began)
	t.Logf("opened in %s", took.Round(time.Millisecond))
	if took > time.Minute {
		t.Errorf("took %s", took)
	}
	if n := f.count("SELECT count(*) FROM roster.enrolment e JOIN roster.semester s ON s.id=e.semester_id WHERE s.school_year_id=$1", v.TargetYearID); n != 750 {
		t.Errorf("placed %d", n)
	}
}
