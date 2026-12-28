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
	"sync"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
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
)

// classScoped mimics the class relation of the real access service: a caller who is limited to class groups may
// read a student only while that student sits in one of them.
type classScoped struct {
	access.Service
	allowed access.Filter
	classOf func(context.Context, value.ID, value.Date) (value.ID, error)
}

func (p *classScoped) Filter(context.Context, string, value.Date) (access.Filter, error) {
	return p.allowed, nil
}

func (p *classScoped) Can(ctx context.Context, _ string, target access.Target) error {
	if p.allowed.All || target.StudentID == nil {
		return nil
	}
	group, err := p.classOf(ctx, *target.StudentID, target.On)
	if err != nil {
		return access.ErrNotFound
	}
	for _, g := range p.allowed.ClassGroups {
		if g == group {
			return nil
		}
	}
	return access.ErrNotFound
}

type rosterFixture struct {
	t                      *testing.T
	ctx                    context.Context
	unit                   value.ID
	semester, nextSemester value.ID
	a, b, nextGroup        value.ID
	svc                    roster.Service
	bus                    event.Bus
	mux                    *http.ServeMux
	permissions            *classScoped
	exec                   func(string, ...any)
	count                  func(string, ...any) int
	clock                  value.FixedClock
	newStudent             func() value.ID
}

func newRosterFixture(t *testing.T) *rosterFixture {
	t.Helper()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, roster.Module, people.Module, audit.Module)
	f := &rosterFixture{t: t, unit: value.NewID(), semester: value.NewID(), nextSemester: value.NewID(), a: value.NewID(), b: value.NewID(), nextGroup: value.NewID()}
	foundation := value.NewID()
	f.ctx = tenancy.With(tenancy.WithSubject(t.Context(), "operator"), tenancy.Scope{Unit: f.unit, Foundation: foundation, Subject: "operator", Write: true})
	f.exec = func(sql string, args ...any) {
		t.Helper()
		if _, err := d.Owner.Exec(f.ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	f.count = func(sql string, args ...any) int {
		t.Helper()
		var n int
		if err := d.Owner.QueryRow(f.ctx, sql, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	year, next, grade := value.NewID(), value.NewID(), value.NewID()
	f.exec("INSERT INTO roster.school_year(id,unit_id,name,starts_on,ends_on,status) VALUES ($1,$2,'2026/2027','2026-07-01','2027-06-30','active'),($3,$2,'2027/2028','2027-07-01','2028-06-30','planned')", year, f.unit, next)
	f.exec("INSERT INTO roster.semester(id,unit_id,school_year_id,number,starts_on,ends_on) VALUES ($1,$2,$3,2,'2027-01-04','2027-06-30'),($4,$2,$5,1,'2027-07-12','2027-12-18')", f.semester, f.unit, year, f.nextSemester, next)
	f.exec("INSERT INTO roster.grade_level(id,unit_id,code,name,position) VALUES ($1,$2,'seven','Seven',7)", grade, f.unit)
	f.exec("INSERT INTO roster.class_group(id,unit_id,school_year_id,grade_level_id,name) VALUES ($1,$2,$3,$4,'7A'),($5,$2,$3,$4,'7B'),($6,$2,$7,$4,'8A')", f.a, f.unit, year, grade, f.b, f.nextGroup, next)
	f.newStudent = func() value.ID {
		id := value.NewID()
		f.exec("INSERT INTO people.student(id,unit_id,foundation_id,full_name,name_key,gender,birth_date,admission_kind,status,status_since) VALUES ($1,$2,$3,'Ahmad Example','ahmad example','male','2014-01-01','new','active','2027-01-01')", id, f.unit, foundation)
		return id
	}
	var routes app.RoutesIn
	f.permissions = &classScoped{allowed: access.Filter{All: true}}
	f.clock = value.FixedClock{T: time.Date(2027, 2, 12, 0, 0, 0, 0, time.UTC)}
	instance := fx.New(app.Kernel(f.ctx, testConfig(d.AppURL), slog.New(slog.DiscardHandler)), people.Module, roster.Module, audit.Module,
		fx.Replace(fx.Annotate(f.clock, fx.As(new(value.Clock)))), fx.Provide(func() access.Service { return f.permissions }, func() entitlement.Service { return rosterCore{} }), fx.Populate(&routes, &f.svc, &f.bus))
	if err := instance.Start(f.ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = instance.Stop(context.Background()) })
	f.permissions.classOf = f.svc.ClassGroupOf
	f.mux = http.NewServeMux()
	api := humago.New(f.mux, huma.DefaultConfig("Roster test", "1"))
	for _, r := range routes.All {
		if r.Module == roster.Name {
			r.Contracts(app.Contracts{Unit: api, Global: api, Allow: func(huma.Context, string) bool { return true }})
		}
	}
	return f
}

func (f *rosterFixture) do(method, path, body, header string) *httptest.ResponseRecorder {
	f.t.Helper()
	req := httptest.NewRequestWithContext(f.ctx, method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if path == "/enrolments" {
		if header == "" {
			header = value.NewID().String()
		}
		req.Header.Set("Idempotency-Key", header)
	} else if header != "" {
		req.Header.Set("If-Match", header)
	}
	w := httptest.NewRecorder()
	f.mux.ServeHTTP(w, req)
	return w
}

// enrol places the student in a class group of the semester and returns the enrolment ID.
func (f *rosterFixture) enrol(student, semester, group value.ID, from string) value.ID {
	f.t.Helper()
	w := f.do("POST", "/enrolments", fmt.Sprintf(`{"studentId":"%s","semesterId":"%s","classGroupId":"%s","effectiveFrom":"%s"}`, student, semester, group, from), "")
	var row struct{ ID value.ID }
	if w.Code != 201 || json.Unmarshal(w.Body.Bytes(), &row) != nil {
		f.t.Fatalf("enrol = %d %s", w.Code, w.Body.String())
	}
	return row.ID
}

func (f *rosterFixture) day(s string) value.Date {
	f.t.Helper()
	v, err := value.ParseDate(s)
	if err != nil {
		f.t.Fatal(err)
	}
	return v
}

func (f *rosterFixture) send(name string, payload any) error {
	f.t.Helper()
	e, err := event.New(name, f.unit, f.clock.Now(), payload)
	if err != nil {
		f.t.Fatal(err)
	}
	return f.bus.Dispatch(f.ctx, e)
}

func (f *rosterFixture) inClass(student value.ID, on string) value.ID {
	f.t.Helper()
	id, err := f.svc.ClassGroupOf(f.ctx, student, f.day(on))
	if err != nil && !errors.Is(err, roster.ErrNotFound) {
		f.t.Fatal(err)
	}
	return id
}

func TestDepartureRefusesPermanentlyInvalidEvents(t *testing.T) {
	t.Parallel()
	f := newRosterFixture(t)
	student := f.newStudent()
	f.enrol(student, f.semester, f.a, "2027-01-04")
	valid := people.StudentStatusChangedV1{StudentID: student, UnitID: f.unit, StatusEntryID: value.NewID(), Event: "withdrawn", EffectiveOn: f.day("2027-03-01")}
	bad := func(mutate func(*people.StudentStatusChangedV1)) people.StudentStatusChangedV1 {
		p := valid
		mutate(&p)
		return p
	}
	for name, p := range map[string]people.StudentStatusChangedV1{
		"unknown status":    bad(func(p *people.StudentStatusChangedV1) { p.Event = "expelled" }),
		"missing student":   bad(func(p *people.StudentStatusChangedV1) { p.StudentID = value.ID{} }),
		"missing entry":     bad(func(p *people.StudentStatusChangedV1) { p.StatusEntryID = value.ID{} }),
		"missing date":      bad(func(p *people.StudentStatusChangedV1) { p.EffectiveOn = value.Date{} }),
		"other unit":        bad(func(p *people.StudentStatusChangedV1) { p.UnitID = value.NewID() }),
		"reinstate no link": bad(func(p *people.StudentStatusChangedV1) { p.Event = "reinstated" }),
	} {
		if err := f.send(people.StudentStatusChanged, p); !event.IsPoison(err) {
			t.Errorf("%s: err=%v, want a poison error", name, err)
		}
	}
	malformed, err := event.New(people.StudentStatusChanged, f.unit, f.clock.Now(), valid)
	if err != nil {
		t.Fatal(err)
	}
	malformed.Payload = []byte("{not json")
	if err := f.bus.Dispatch(f.ctx, malformed); !event.IsPoison(err) {
		t.Errorf("malformed payload: err=%v, want a poison error", err)
	}
	if err := f.send(people.StudentTransferred, people.StudentTransferredV1{StudentID: student, UnitID: f.unit, Direction: "sideways", StatusEntryID: value.NewID(), EffectiveOn: f.day("2027-03-01")}); !event.IsPoison(err) {
		t.Errorf("unknown direction: err=%v, want a poison error", err)
	}
	if f.inClass(student, "2027-02-01") != f.a {
		t.Fatal("an invalid event changed the roster")
	}
	if err := f.send(people.StudentStatusChanged, valid); err != nil {
		t.Fatal(err)
	}
	if f.inClass(student, "2027-03-01") != (value.ID{}) {
		t.Error("the valid event after the invalid ones was not applied")
	}
}

func TestReinstatementOnTheDayOfTheLatestPlacement(t *testing.T) {
	t.Parallel()
	f := newRosterFixture(t)
	student := f.newStudent()
	f.enrol(student, f.semester, f.a, "2027-01-04")
	exit := value.NewID()
	if err := f.send(people.StudentStatusChanged, people.StudentStatusChangedV1{StudentID: student, UnitID: f.unit, StatusEntryID: exit, Event: "withdrawn", EffectiveOn: f.day("2027-01-04")}); err != nil {
		t.Fatal(err)
	}
	if err := f.send(people.StudentStatusChanged, people.StudentStatusChangedV1{StudentID: student, UnitID: f.unit, StatusEntryID: value.NewID(), ReversesEntryID: &exit, Event: "reinstated", EffectiveOn: f.day("2027-01-04")}); err != nil {
		t.Fatalf("same-day reinstatement: %v", err)
	}
	if f.inClass(student, "2027-01-04") != f.a || f.inClass(student, "2027-02-01") != f.a {
		t.Error("the reinstated student is not back in the class")
	}
}

func TestDepartureEndsAndReopensFutureSemesterEnrolments(t *testing.T) {
	t.Parallel()
	f := newRosterFixture(t)
	student := f.newStudent()
	f.enrol(student, f.semester, f.a, "2027-01-04")
	f.enrol(student, f.nextSemester, f.nextGroup, "2027-07-12")
	exit := value.NewID()
	if err := f.send(people.StudentStatusChanged, people.StudentStatusChangedV1{StudentID: student, UnitID: f.unit, StatusEntryID: exit, Event: "withdrawn", EffectiveOn: f.day("2027-03-01")}); err != nil {
		t.Fatal(err)
	}
	if f.inClass(student, "2027-08-01") != (value.ID{}) {
		t.Error("the withdrawn student still sits in a future class")
	}
	if ids, err := f.svc.StudentsIn(f.ctx, f.nextGroup, f.day("2027-08-01")); err != nil || len(ids) != 0 {
		t.Errorf("future class members=%v, %v", ids, err)
	}
	if err := f.send(people.StudentStatusChanged, people.StudentStatusChangedV1{StudentID: student, UnitID: f.unit, StatusEntryID: value.NewID(), ReversesEntryID: &exit, Event: "reinstated", EffectiveOn: f.day("2027-03-05")}); err != nil {
		t.Fatal(err)
	}
	if f.inClass(student, "2027-03-05") != f.a || f.inClass(student, "2027-08-01") != f.nextGroup {
		t.Error("reinstatement did not reopen both enrolments")
	}
	if n := f.count("SELECT count(*) FROM roster.enrolment WHERE unit_id=$1 AND student_id=$2 AND status='active'", f.unit, student); n != 2 {
		t.Errorf("active enrolments=%d, want 2", n)
	}
}

func TestDepartureBeforeTheFirstPlacementKeepsIt(t *testing.T) {
	t.Parallel()
	f := newRosterFixture(t)
	student := f.newStudent()
	f.enrol(student, f.semester, f.a, "2027-01-04")
	if err := f.send(people.StudentStatusChanged, people.StudentStatusChangedV1{StudentID: student, UnitID: f.unit, StatusEntryID: value.NewID(), Event: "withdrawn", EffectiveOn: f.day("2026-12-01")}); err != nil {
		t.Fatal(err)
	}
	if n := f.count("SELECT count(*) FROM roster.enrolment WHERE unit_id=$1 AND student_id=$2 AND ended_on='2027-01-04'", f.unit, student); n != 1 {
		t.Error("an exit before the first placement was not clamped to it")
	}
	w := f.do("GET", "/students/"+student.String()+"/class-history", "", "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "7A") {
		t.Errorf("history lost the placement: %d %s", w.Code, w.Body.String())
	}
}

func TestClassScopedCallerReadsOnlyOwnClass(t *testing.T) {
	t.Parallel()
	f := newRosterFixture(t)
	mine, other := f.newStudent(), f.newStudent()
	f.enrol(mine, f.semester, f.a, "2027-01-04")
	f.enrol(other, f.semester, f.b, "2027-01-04")
	f.permissions.allowed = access.Filter{ClassGroups: []value.ID{f.a}}
	if w := f.do("GET", "/students/"+other.String()+"/class-history", "", ""); w.Code != 404 {
		t.Errorf("history of another class = %d, want 404", w.Code)
	}
	if w := f.do("GET", "/students/"+mine.String()+"/class-history", "", ""); w.Code != 200 {
		t.Errorf("history of own class = %d, want 200", w.Code)
	}
	w := f.do("GET", "/enrolments", "", "")
	if w.Code != 200 || strings.Contains(w.Body.String(), other.String()) || !strings.Contains(w.Body.String(), mine.String()) {
		t.Errorf("list = %d %s", w.Code, w.Body.String())
	}
	if w := f.do("GET", "/enrolments?classGroupId="+f.b.String(), "", ""); w.Code != 200 || strings.Contains(w.Body.String(), other.String()) {
		t.Errorf("list of another class = %d %s", w.Code, w.Body.String())
	}
}

func TestConcurrentMovesOfOneStudentSerialize(t *testing.T) {
	t.Parallel()
	f := newRosterFixture(t)
	student := f.newStudent()
	id := f.enrol(student, f.semester, f.a, "2027-01-04")
	var wg sync.WaitGroup
	codes := make([]int, 2)
	for i, group := range []value.ID{f.b, f.b} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			body := fmt.Sprintf(`{"classGroupId":"%s","effectiveFrom":"2027-02-10"}`, group)
			codes[i] = f.do("POST", "/enrolments/"+id.String()+"/move", body, `"1"`).Code
		}()
	}
	wg.Wait()
	if (codes[0] != 200 || codes[1] != 412) && (codes[0] != 412 || codes[1] != 200) {
		t.Fatalf("codes=%v, want one 200 and one 412", codes)
	}
	if n := f.count("SELECT count(*) FROM roster.placement WHERE unit_id=$1 AND enrolment_id=$2", f.unit, id); n != 2 {
		t.Errorf("placements=%d, want 2", n)
	}
}

func TestPlannedMoveResponses(t *testing.T) {
	t.Parallel()
	f := newRosterFixture(t)
	student, key := f.newStudent(), value.NewID().String()
	body := fmt.Sprintf(`{"studentId":"%s","semesterId":"%s","classGroupId":"%s","effectiveFrom":"2027-01-04"}`, student, f.semester, f.a)
	create := func() *httptest.ResponseRecorder { return f.do("POST", "/enrolments", body, key) }
	var row struct {
		ID, ClassGroupID value.ID
		EffectiveFrom    string
		Version          int
		Planned          *struct {
			ClassGroupID  value.ID
			EffectiveFrom string
		}
	}
	if w := create(); w.Code != 201 || json.Unmarshal(w.Body.Bytes(), &row) != nil {
		t.Fatalf("create: %d", w.Code)
	}
	path := "/enrolments/" + row.ID.String()
	check := func(op string, w *httptest.ResponseRecorder, code, version int) {
		t.Helper()
		row.ClassGroupID = value.ID{}
		if w.Code != code || json.Unmarshal(w.Body.Bytes(), &row) != nil || row.ClassGroupID != f.a || row.EffectiveFrom != "2027-01-04" || row.Version != version {
			t.Errorf("%s did not return current placement at version %d (HTTP %d)", op, version, w.Code)
		}
	}
	check("move", f.do("POST", path+"/move", fmt.Sprintf(`{"classGroupId":"%s","effectiveFrom":"2027-04-01"}`, f.b), `"1"`), 200, 2)
	if row.Planned == nil || row.Planned.ClassGroupID != f.b || row.Planned.EffectiveFrom != "2027-04-01" {
		t.Error("missing planned class and date")
	}
	row.Planned = nil
	check("retry", create(), 201, 2)
	if f.inClass(student, "2027-04-01") != f.b {
		t.Error("planned class missing")
	}
	if w := f.do("POST", path+"/move", fmt.Sprintf(`{"classGroupId":"%s","effectiveFrom":"2027-03-01"}`, f.a), `"2"`); w.Code != 422 {
		t.Errorf("out-of-order move: %d", w.Code)
	}
	check("cancel", f.do("POST", path+"/cancel", `{"note":"Salah input"}`, `"2"`), 200, 3)
	if f.count(`SELECT count(*) FROM roster.outbox WHERE payload->>'change'='ended' AND payload->>'fromClassGroupId'=$1`, f.a.String()) != 1 {
		t.Error("cancellation did not publish current class")
	}
}

func TestFoundationPlacementReads(t *testing.T) {
	t.Parallel()
	f := newRosterFixture(t)
	student := f.newStudent()
	f.enrol(student, f.semester, f.a, "2027-01-04")
	scope, _ := tenancy.From(f.ctx)
	on := value.Today(f.clock)
	for _, allowed := range []bool{true, false} {
		unit := f.unit
		if !allowed {
			unit = value.NewID()
		}
		ctx := tenancy.With(f.ctx, tenancy.Scope{Foundation: scope.Foundation, Units: []value.ID{unit}})
		ids, err := f.svc.StudentsIn(ctx, f.a, on)
		if err != nil || (allowed && (len(ids) != 1 || ids[0] != student)) || (!allowed && len(ids) != 0) {
			t.Errorf("foundation members (allowed=%t): %d, %v", allowed, len(ids), err)
		}
		group, err := f.svc.ClassGroupOf(ctx, student, on)
		if (allowed && (err != nil || group != f.a)) || (!allowed && !errors.Is(err, roster.ErrNotFound)) {
			t.Errorf("foundation class (allowed=%t): %v", allowed, err)
		}
	}
}

func TestPlannedMoveExitReason(t *testing.T) {
	t.Parallel()
	f := newRosterFixture(t)
	student, exit := f.newStudent(), value.NewID()
	id := f.enrol(student, f.semester, f.a, "2027-01-04")
	if w := f.do("POST", "/enrolments/"+id.String()+"/move", fmt.Sprintf(`{"classGroupId":"%s","effectiveFrom":"2027-04-01"}`, f.b), `"1"`); w.Code != 200 {
		t.Fatal(w.Code)
	}
	check := func(stage string) {
		if f.count(`SELECT count(*) FROM roster.placement_span WHERE enrolment_id=$1 AND class_group_id=$2 AND through_day='2027-02-28' AND reason='withdrawn'`, id, f.a) != 1 {
			t.Errorf("%s: missing withdrawal on effective class", stage)
		}
		if f.count(`SELECT count(*) FROM roster.placement_span WHERE enrolment_id=$1 AND class_group_id=$2 AND reason<>''`, id, f.b) != 0 {
			t.Errorf("%s: planned class received exit reason", stage)
		}
	}
	if err := f.send(people.StudentStatusChanged, people.StudentStatusChangedV1{StudentID: student, UnitID: f.unit, StatusEntryID: exit, Event: "withdrawn", EffectiveOn: f.day("2027-03-01")}); err != nil {
		t.Fatal(err)
	}
	check("exit")
	if err := f.send(people.StudentStatusChanged, people.StudentStatusChangedV1{StudentID: student, UnitID: f.unit, StatusEntryID: value.NewID(), ReversesEntryID: &exit, Event: "reinstated", EffectiveOn: f.day("2027-03-05")}); err != nil {
		t.Fatal(err)
	}
	check("reinstatement")
}

func TestFoundationSiblingPlacements(t *testing.T) {
	t.Parallel()
	f := newRosterFixture(t)
	scope, _ := tenancy.From(f.ctx)
	sibling, other := value.NewID(), value.NewID()
	ctx := tenancy.With(f.ctx, tenancy.Scope{Foundation: scope.Foundation, Units: []value.ID{f.unit, sibling}})
	on := value.Today(f.clock)
	for _, unit := range []value.ID{f.unit, sibling, other} {
		foundation := scope.Foundation
		if unit == other {
			foundation = value.NewID()
		}
		year, semester, grade, group, student, enrolment := value.NewID(), value.NewID(), value.NewID(), value.NewID(), value.NewID(), value.NewID()
		if unit == f.unit {
			student = f.newStudent()
			group = f.a
			f.enrol(student, f.semester, group, "2027-01-04")
		} else {
			f.exec("INSERT INTO roster.school_year(id,unit_id,name,starts_on,ends_on,status) VALUES ($1,$2,'2026/2027','2026-07-01','2027-06-30','active')", year, unit)
			f.exec("INSERT INTO roster.semester(id,unit_id,school_year_id,number,starts_on,ends_on) VALUES ($1,$2,$3,2,'2027-01-04','2027-06-30')", semester, unit, year)
			f.exec("INSERT INTO roster.grade_level(id,unit_id,code,name,position) VALUES ($1,$2,'seven','Seven',7)", grade, unit)
			f.exec("INSERT INTO roster.class_group(id,unit_id,school_year_id,grade_level_id,name) VALUES ($1,$2,$3,$4,'7A')", group, unit, year, grade)
			f.exec("INSERT INTO people.student(id,unit_id,foundation_id,full_name,name_key,gender,birth_date,admission_kind,status,status_since) VALUES ($1,$2,$3,'Student Example','student example','male','2014-01-01','new','active','2027-01-01')", student, unit, foundation)
			f.exec("INSERT INTO roster.enrolment(id,unit_id,student_id,semester_id) VALUES ($1,$2,$3,$4)", enrolment, unit, student, semester)
			f.exec("INSERT INTO roster.placement(id,unit_id,enrolment_id,class_group_id,effective_from,recorded_by) VALUES ($1,$2,$3,$4,'2027-01-04','operator')", value.NewID(), unit, enrolment, group)
		}
		members, err := f.svc.StudentsIn(ctx, group, on)
		if err != nil {
			t.Fatal(err)
		}
		got, err := f.svc.ClassGroupOf(ctx, student, on)
		if unit == other {
			if len(members) != 0 || !errors.Is(err, roster.ErrNotFound) {
				t.Error("foreign placement visible")
			}
		} else if len(members) != 1 || members[0] != student || err != nil || got != group {
			t.Error("missing sibling placement")
		}
	}
}
