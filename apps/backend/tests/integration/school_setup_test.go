//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

type madrasah struct{ org.Service }

func (madrasah) Unit(_ context.Context, id org.UnitID) (org.UnitInfo, error) {
	return org.UnitInfo{ID: id, Level: "mts"}, nil
}

type setupPermissions struct {
	rosterPermissions
	groups  roster.Service
	teacher value.ID
}

func (p *setupPermissions) Can(ctx context.Context, permission string, target access.Target) error {
	if p.teacher != (value.ID{}) && permission == "people.student.list" {
		return access.ErrForbidden
	}
	return p.rosterPermissions.Can(ctx, permission, target)
}

// Resolve the teacher's scope through the real roster contract on the date supplied by HTTP.
func (p *setupPermissions) Filter(ctx context.Context, permission string, on value.Date) (access.Filter, error) {
	if p.teacher == (value.ID{}) {
		return p.rosterPermissions.Filter(ctx, permission, on)
	}
	groups, err := p.groups.ClassGroupsLedBy(ctx, p.teacher, on)
	return access.Filter{ClassGroups: groups}, err
}

type setupRecord struct {
	ID        value.ID      `json:"id"`
	StaffID   value.ID      `json:"staffId"`
	Code      string        `json:"code"`
	Version   int32         `json:"version"`
	Position  int32         `json:"position"`
	Semesters []setupRecord `json:"semesters"`
	Items     []setupRecord `json:"items"`
}

type setupFixture struct {
	bus              event.Bus
	db               *testpg.Database
	ctx              context.Context
	unit, foundation value.ID
	trail            *rosterTrail
	permissions      *setupPermissions
	clock            *value.FixedClock
	call             func(method, path, body string, status int, contains string) setupRecord
}

func newSetupFixture(t *testing.T) setupFixture {
	t.Helper()
	permissions := &setupPermissions{rosterPermissions: rosterPermissions{allowed: access.Filter{All: true}}}
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, roster.Module, people.Module, audit.Module)
	unit, foundation := value.NewID(), value.NewID()
	ctx := tenancy.With(tenancy.WithSubject(t.Context(), "operator"), tenancy.Scope{Unit: unit, Foundation: foundation, Subject: "operator", Write: true})
	trail := &rosterTrail{}
	clock := value.FixedClock{T: time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)}
	var routes app.RoutesIn
	var bus event.Bus
	instance := fx.New(app.Kernel(ctx, testConfig(d.AppURL), slog.New(slog.DiscardHandler)), people.Module, roster.Module, audit.Module,
		fx.Decorate(func(inner audit.Service) audit.Service { trail.Service = inner; return trail }),
		fx.Replace(fx.Annotate(&clock, fx.As(new(value.Clock)))),
		fx.Provide(func() access.Service { return permissions },
			func() entitlement.Service { return rosterCore{} }, func() org.Service { return madrasah{} }),
		fx.Populate(&routes, &permissions.groups, &bus))
	if err := instance.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = instance.Stop(context.Background()) })
	router := server.NewRouter(server.Options{Timeout: time.Minute, Log: slog.New(slog.DiscardHandler), TrustedProxy: true})
	api := huma.NewGroup(humago.New(router.API(), huma.DefaultConfig("Roster test", "1")), "/api")
	for _, r := range routes.All {
		if r.Module == roster.Name || r.Module == people.Name {
			r.Contracts(app.Contracts{Unit: api, Global: api, Allow: func(huma.Context, string) bool { return true }})
		}
	}
	call := func(method, path, body string, status int, contains string) setupRecord {
		t.Helper()
		req := httptest.NewRequestWithContext(ctx, method, "/api"+path, strings.NewReader(body))
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		req.Header.Set("Idempotency-Key", value.NewID().String())
		req.Header.Set("If-Match", `"1"`)
		req.Header.Set("X-Forwarded-For", "198.51.100.7, 203.0.113.9")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != status || !strings.Contains(w.Body.String(), contains) {
			t.Fatalf("%s %s returned %d, expected %d and matching response", method, req.URL.Path, w.Code, status)
		}
		var out setupRecord
		if status >= 400 {
			return out
		}
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}

	return setupFixture{bus, d, ctx, unit, foundation, trail, permissions, &clock, call}
}

// TestSchoolSetupOverHTTP covers AC-001, AC-002, AC-006, AC-007 and FR-058.
func TestSchoolSetupOverHTTP(t *testing.T) {
	t.Parallel()

	f := newSetupFixture(t)
	d, ctx, unit, trail, call := f.db, f.ctx, f.unit, f.trail, f.call
	year := func(name, start, end, first, second string) string {
		return `{"name":"` + name + `","startsOn":"` + start + `","endsOn":"` + end + `","semesters":[{"number":1,"startsOn":"` + start + `","endsOn":"` + first + `"},{"number":2,"startsOn":"` + second + `","endsOn":"` + end + `"}]}`
	}
	current := year("2026/2027", "2026-07-01", "2027-06-30", "2026-12-31", "2027-01-01")

	trail.fail = true
	call(http.MethodPost, "/school-years", current, 503, "audit-unavailable")
	trail.fail = false
	y := call(http.MethodPost, "/school-years", current, 201, `"planned"`)
	if y.Version != 1 || len(y.Semesters) != 2 {
		t.Fatalf("AC-001: %+v", y)
	}
	call(http.MethodPost, "/school-years", year("2026/2028", "2028-07-01", "2029-06-30", "2028-12-31", "2029-01-01"), 422, "body.name")
	call(http.MethodPost, "/school-years", year("2027/2028", "2027-06-01", "2028-06-30", "2027-12-31", "2028-01-01"), 422, "school-year-overlap")
	call(http.MethodPost, "/school-years", year("2027/2028", "2027-07-01", "2028-06-30", "2027-12-31", "2027-12-15"), 422, "semester-dates-invalid")
	call(http.MethodPatch, "/semesters/"+y.Semesters[0].ID.String(), `{"endsOn":"2026-12-30"}`, 200, "2026-12-30")
	call(http.MethodPost, "/school-years/"+y.ID.String()+"/activate", "", 200, `"active"`)

	grades := call(http.MethodPost, "/grade-levels/seed", "", 201, `"items"`).Items
	if len(grades) != 3 || grades[0].Code != "7" || grades[1].Code != "8" || grades[2].Code != "9" || grades[2].Position != 3 {
		t.Fatalf("AC-006: %+v", grades)
	}
	call(http.MethodPost, "/grade-levels/seed", "", 409, "grade-levels-exist")
	if _, err := d.Owner.Exec(ctx, "INSERT INTO roster.class_group(id,unit_id,school_year_id,grade_level_id,name) VALUES ($1,$2,$3,$4,'7A')", value.NewID(), unit, y.ID, grades[0].ID); err != nil {
		t.Fatal(err)
	}
	call(http.MethodPost, "/grade-levels/"+grades[0].ID.String()+"/archive", "", 409, "grade-level-in-use")
	call(http.MethodPost, "/grade-levels/"+grades[1].ID.String()+"/archive", "", 200, `"archived":true`)
	call(http.MethodPatch, "/grade-levels/"+grades[2].ID.String(), `{"name":"Kelas IX"}`, 200, "Kelas IX")

	for action, want := range map[string]struct {
		n       int
		changes string
	}{
		"roster.school_year.create":   {1, `[{"field":"label","new":"2026/2027"},{"field":"status","new":"planned"},{"field":"startsOn","new":"2026-07-01"}]`},
		"roster.school_year.activate": {1, `[{"field":"status","old":"planned","new":"active"}]`},
		"roster.semester.update":      {1, `[{"field":"endsOn","old":"2026-12-31","new":"2026-12-30"}]`},
		"roster.grade_level.create":   {3, `[{"field":"archived","new":"false"}]`},
		"roster.grade_level.archive":  {1, `[{"field":"archived","old":"false","new":"true"}]`},
		"roster.grade_level.update":   {1, `[{"field":"label","old":"9","new":"Kelas IX"}]`},
	} {
		var n int
		if err := d.Owner.QueryRow(ctx, `SELECT count(*) FROM audit.entry WHERE unit_id=$1 AND action=$2 AND actor_subject='operator' AND source_ip='203.0.113.9' AND changes @> $3::jsonb`, unit, action, want.changes).Scan(&n); err != nil || n != want.n {
			var got string
			_ = d.Owner.QueryRow(ctx, "SELECT string_agg(changes::text, ' ') FROM audit.entry WHERE action=$1", action).Scan(&got)
			t.Errorf("%s: %d entries, want %d (%v): %s", action, n, want.n, err, got)
		}
	}
	var total int
	if err := d.Owner.QueryRow(ctx, "SELECT count(*) FROM audit.entry WHERE unit_id=$1", unit).Scan(&total); err != nil || total != 8 {
		t.Fatalf("%d entries, want 8 (%v)", total, err)
	}
}

func TestClassGroupsOverHTTP(t *testing.T) {
	t.Parallel()
	f := newSetupFixture(t)
	call := f.call
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := f.db.Owner.Exec(f.ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	year := call("POST", "/school-years", `{"name":"2026/2027","startsOn":"2026-07-01","endsOn":"2027-06-30","semesters":[{"number":1,"startsOn":"2026-07-01","endsOn":"2026-12-31"},{"number":2,"startsOn":"2027-01-01","endsOn":"2027-06-30"}]}`, 201, "planned")
	call("POST", "/school-years/"+year.ID.String()+"/activate", "", 200, "active")
	grade := call("POST", "/grade-levels/seed", "", 201, `"7"`).Items[0]
	rina, dedi := value.NewID(), value.NewID()
	for staff, name := range map[value.ID]string{rina: "Rina", dedi: "Dedi"} {
		exec("INSERT INTO people.staff(id,unit_id,foundation_id,full_name,name_key,gender) VALUES ($1,$2,$3,$4,lower($4),'female')", staff, f.unit, f.foundation, name)
		exec("INSERT INTO people.staff_assignment(id,unit_id,foundation_id,staff_id,position,starts_on) VALUES ($1,$2,$3,$4,'teacher','2026-07-01')", value.NewID(), f.unit, f.foundation, staff)
	}
	create := func(name string, staff value.ID) string {
		return fmt.Sprintf(`{"schoolYearId":"%s","gradeLevelId":"%s","name":"%s","homeroomStaffId":"%s"}`, year.ID, grade.ID, name, staff)
	}
	f.trail.fail = true
	call("POST", "/class-groups", create("7A", rina), 503, "audit-unavailable")
	f.trail.fail = false
	g := call("POST", "/class-groups", create("7A", rina), 201, `"homeroomStaffId":"`+rina.String()+`"`)
	path := "/class-groups/" + g.ID.String()
	history := call("GET", path+"/homeroom-history", "", 200, "2026-08-01")
	if len(history.Items) != 1 || history.Items[0].StaffID != rina {
		t.Fatal("AC-008: initial homeroom")
	}
	call("POST", "/class-groups", create(" 7a ", rina), 409, "class-group-name-taken")
	call("POST", "/class-groups", create("7B", value.NewID()), 422, "staff-not-assignable")
	call("POST", path+"/homeroom", fmt.Sprintf(`{"staffId":"%s","effectiveFrom":"2027-02-01"}`, dedi), 200, rina.String())
	history = call("GET", path+"/homeroom-history", "", 200, "2027-02-01")
	if len(history.Items) != 2 || history.Items[0].StaffID != dedi || history.Items[1].StaffID != rina {
		t.Fatal("AC-010: assignment history")
	}
	var n int
	if err := f.db.Owner.QueryRow(f.ctx, "SELECT count(*) FROM roster.outbox WHERE name=$1", roster.HomeroomAssigned).Scan(&n); err != nil || n != 1 {
		t.Fatalf("events %d: %v", n, err)
	}
	student := value.NewID()
	exec("INSERT INTO people.student(id,unit_id,foundation_id,full_name,name_key,gender,birth_date,admission_kind,status,status_since) VALUES ($1,$2,$3,'Siswa Contoh','siswa contoh','male','2014-01-01','new','active','2027-01-01')", student, f.unit, f.foundation)
	f.clock.T = time.Date(2027, 1, 31, 0, 0, 0, 0, time.UTC)
	call("POST", "/enrolments", fmt.Sprintf(`{"studentId":"%s","semesterId":"%s","classGroupId":"%s","effectiveFrom":"2027-01-04"}`, student, year.Semesters[1].ID, g.ID), 201, g.ID.String())
	f.permissions.teacher = rina
	call("GET", "/enrolments", "", 200, g.ID.String())
	f.clock.T = f.clock.T.AddDate(0, 0, 1)
	call("GET", "/enrolments", "", 200, `"items":[]`)
	f.permissions.teacher = dedi
	call("GET", "/enrolments", "", 200, g.ID.String())
	f.permissions.teacher = value.ID{}
	spare := call("POST", "/class-groups", create("7B", rina), 201, "7B")
	call("PATCH", "/class-groups/"+spare.ID.String(), `{"name":"7C"}`, 200, "7C")
	empty := call("POST", "/class-groups", create("7D", rina), 201, "7D")
	call("POST", "/class-groups/"+empty.ID.String()+"/archive", "", 200, `"archived":true`)
	for action, change := range map[string]string{
		"create":   `[{"field":"label","new":"7A"}]`,
		"update":   `[{"field":"label","old":"7B","new":"7C"}]`,
		"archive":  `[{"field":"archived","old":"false","new":"true"}]`,
		"homeroom": fmt.Sprintf(`[{"field":"staffId","old":"%s","new":"%s"}]`, rina, dedi),
	} {
		if err := f.db.Owner.QueryRow(f.ctx, `SELECT count(*) FROM audit.entry WHERE unit_id=$1 AND action=$2 AND changes @> $3::jsonb`, f.unit, "roster.class_group."+action, change).Scan(&n); err != nil || n != 1 {
			t.Errorf("%s audits %d: %v", action, n, err)
		}
	}

	departure, err := event.New(people.StaffAssignmentEnded, f.unit, f.clock.Now(), people.StaffAssignmentEndedV1{UnitID: f.unit, StaffID: dedi, EndsOn: value.Today(f.clock)})
	if err != nil {
		t.Fatal(err)
	}
	relay := tenancy.With(t.Context(), tenancy.Scope{Unit: f.unit, Write: true, Subject: event.RelaySubject})
	f.trail.fail = true
	if err := f.bus.Dispatch(relay, departure); err == nil {
		t.Fatal("departure committed without audit")
	}
	f.trail.fail = false
	f.clock.T = f.clock.T.AddDate(0, 0, 1)
	call("GET", path, "", 200, dedi.String())
	for range 2 {
		if err := f.bus.Dispatch(relay, departure); err != nil {
			t.Fatal(err)
		}
	}
	cleared := call("GET", path+"/homeroom-history", "", 200, "staff_left")
	if len(cleared.Items) != 3 || cleared.Items[0].StaffID != (value.ID{}) {
		t.Fatal("AC-008: expected one clearance")
	}
	change := fmt.Sprintf(`[{"field":"staffId","old":"%s","new":""}]`, dedi)
	if err := f.db.Owner.QueryRow(f.ctx, `SELECT count(*) FROM audit.entry WHERE unit_id=$1 AND action='roster.class_group.homeroom' AND actor_kind='system' AND changes @> $2::jsonb`, f.unit, change).Scan(&n); err != nil || n != 1 {
		t.Fatalf("departure audits %d: %v", n, err)
	}
}

// AC-014 and AC-020 exercise the picker and class list on the same records.
func TestClassListOverHTTP(t *testing.T) {
	t.Parallel()
	f := newSetupFixture(t)
	f.clock.T = time.Date(2027, 1, 4, 0, 0, 0, 0, time.UTC)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := f.db.Owner.Exec(f.ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	year, term, grade, a, b, teacher := value.NewID(), value.NewID(), value.NewID(), value.NewID(), value.NewID(), value.NewID()
	exec("INSERT INTO roster.school_year(id,unit_id,name,starts_on,ends_on,status) VALUES ($1,$2,'2026/2027','2026-07-01','2027-06-30','active')", year, f.unit)
	exec("INSERT INTO roster.semester(id,unit_id,school_year_id,number,starts_on,ends_on) VALUES ($1,$2,$3,2,'2027-01-04','2027-06-30')", term, f.unit, year)
	exec("INSERT INTO roster.grade_level(id,unit_id,code,name,position) VALUES ($1,$2,'seven','Seven',7)", grade, f.unit)
	exec("INSERT INTO roster.class_group(id,unit_id,school_year_id,grade_level_id,name) VALUES ($1,$2,$3,$4,'7A'),($5,$2,$3,$4,'7B')", a, f.unit, year, grade, b)
	exec("INSERT INTO roster.homeroom_assignment(id,unit_id,class_group_id,staff_id,effective_from,reason,recorded_by) VALUES ($1,$2,$3,$4,'2026-07-01','assigned','operator')", value.NewID(), f.unit, a, teacher)
	exec(`INSERT INTO people.student(id,unit_id,foundation_id,full_name,name_key,gender,birth_date,admission_kind,status,status_since)
 SELECT gen_random_uuid(),$1,$2,label,lower(label),'male','2014-01-01','new','active','2027-01-01'
 FROM (SELECT (CASE WHEN i<=2 THEN 'Ahmad ' ELSE 'Contoh ' END)||i AS label FROM generate_series(1,1000) AS i) s`, f.unit, f.foundation)
	start := time.Now()
	matches := f.call("GET", "/students?q=ahm&status=active&limit=10", "", 200, "items").Items
	t.Logf("student search over 1000 rows: %s", time.Since(start))
	if len(matches) != 2 {
		t.Fatal("expected two picker matches")
	}
	other := f.call("GET", "/students?q=contoh&limit=1", "", 200, "items").Items
	if len(other) != 1 {
		t.Fatal("picker page size")
	}
	enrol := func(student, group value.ID) setupRecord {
		return f.call("POST", "/enrolments", fmt.Sprintf(`{"studentId":"%s","semesterId":"%s","classGroupId":"%s","effectiveFrom":"2027-01-04"}`, student, term, group), 201, group.String())
	}
	first := enrol(matches[0].ID, a)
	got, err := f.permissions.groups.ClassGroupOf(f.ctx, matches[0].ID, value.Today(f.clock))
	if err != nil || got != a {
		t.Fatal("AC-014: first placement", err)
	}
	var count int
	if err := f.db.Owner.QueryRow(f.ctx, `SELECT count(*) FROM roster.outbox WHERE name=$1 AND payload->>'change'='enrolled' AND payload->>'enrolmentId'=$2`, roster.EnrolmentChanged, first.ID.String()).Scan(&count); err != nil || count != 1 {
		t.Fatal("AC-014: enrolled event", err)
	}
	enrol(matches[1].ID, b)
	enrol(other[0].ID, a)
	f.permissions.teacher = teacher
	path := "/enrolments?status=active&semesterId=" + term.String()
	f.call("GET", path+"&classGroupId="+b.String(), "", 200, `"items":[]`)
	f.call("GET", "/students", "", 403, "forbidden")
	found := f.call("GET", path+"&q=ahm", "", 200, first.ID.String()).Items
	if len(found) != 1 || found[0].ID != first.ID {
		t.Fatal("AC-020: expected only matching own-class enrolment")
	}
}
