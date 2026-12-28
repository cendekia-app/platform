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
	"slices"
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
)

type rosterPermissions struct {
	access.Service
	allowed access.Filter
}

func (p *rosterPermissions) Filter(context.Context, string, value.Date) (access.Filter, error) {
	return p.allowed, nil
}
func (p *rosterPermissions) Can(_ context.Context, _ string, target access.Target) error {
	if !p.allowed.All && target.StudentID != nil {
		return access.ErrNotFound
	}
	return nil
}

type rosterCore struct{ entitlement.Service }

func (rosterCore) Check(context.Context, string, bool) error { return nil }

type rosterTrail struct {
	audit.Service
	fail bool
}

func (t *rosterTrail) Record(ctx context.Context, tx pgx.Tx, entry audit.Entry) error {
	if err := t.Service.Record(ctx, tx, entry); err != nil {
		return err
	}
	if t.fail {
		return errors.New("audit unavailable")
	}
	return nil
}

func TestEnrolmentLifecycle(t *testing.T) {
	t.Parallel()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, roster.Module, people.Module, audit.Module)
	unit, foundation, student := value.NewID(), value.NewID(), value.NewID()
	ctx := tenancy.With(tenancy.WithSubject(t.Context(), "operator"), tenancy.Scope{Unit: unit, Foundation: foundation, Subject: "operator", Write: true})
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := d.Owner.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	year, semester, grade, a, b := value.NewID(), value.NewID(), value.NewID(), value.NewID(), value.NewID()
	next, wrong := value.NewID(), value.NewID()
	exec("INSERT INTO roster.school_year(id,unit_id,name,starts_on,ends_on,status) VALUES ($1,$2,'2026/2027','2026-07-01','2027-06-30','active'),($3,$2,'2027/2028','2027-07-01','2028-06-30','planned')", year, unit, next)
	exec("INSERT INTO roster.semester(id,unit_id,school_year_id,number,starts_on,ends_on) VALUES ($1,$2,$3,2,'2027-01-04','2027-06-30')", semester, unit, year)
	exec("INSERT INTO roster.grade_level(id,unit_id,code,name,position) VALUES ($1,$2,'seven','Seven',7)", grade, unit)
	exec("INSERT INTO roster.class_group(id,unit_id,school_year_id,grade_level_id,name) VALUES ($1,$2,$3,$4,'7A'),($5,$2,$3,$4,'7B'),($6,$2,$7,$4,'8A')", a, unit, year, grade, b, wrong, next)
	inactive, second := value.NewID(), value.NewID()
	for id, status := range map[value.ID]string{student: "active", inactive: "withdrawn", second: "active"} {
		exec("INSERT INTO people.student(id,unit_id,foundation_id,full_name,name_key,gender,birth_date,admission_kind,status,status_since) VALUES ($1,$2,$3,'Ahmad Example','ahmad example','male','2014-01-01','new',$4,'2027-01-01')", id, unit, foundation, status)
	}
	var routes app.RoutesIn
	var svc roster.Service
	var bus event.Bus
	permissions := &rosterPermissions{allowed: access.Filter{All: true}}
	trail := &rosterTrail{}
	clock := value.FixedClock{T: time.Date(2027, 2, 12, 0, 0, 0, 0, time.UTC)}
	instance := fx.New(app.Kernel(ctx, testConfig(d.AppURL), slog.New(slog.DiscardHandler)), people.Module, roster.Module, audit.Module,
		fx.Decorate(func(real audit.Service) audit.Service { trail.Service = real; return trail }),
		fx.Replace(fx.Annotate(clock, fx.As(new(value.Clock)))), fx.Provide(func() access.Service { return permissions }, func() entitlement.Service { return rosterCore{} }), fx.Populate(&routes, &svc, &bus))
	if err := instance.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = instance.Stop(context.Background()) })
	mux := http.NewServeMux()
	api := humago.New(mux, huma.DefaultConfig("Roster test", "1"))
	for _, r := range routes.All {
		if r.Module == roster.Name {
			r.Contracts(app.Contracts{Unit: api, Global: api, Allow: func(huma.Context, string) bool { return true }})
		}
	}
	call := func(path, body, header string, status int, problem string) string {
		t.Helper()
		method := "GET"
		if body != "" {
			method = "POST"
		}
		req := httptest.NewRequestWithContext(ctx, method, path, strings.NewReader(body))
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		if path == "/enrolments" {
			req.Header.Set("Idempotency-Key", header)
		} else if header != "" {
			req.Header.Set("If-Match", header)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code != status || !strings.Contains(w.Body.String(), problem) {
			t.Fatalf("%s = %d, want %d %s", path, w.Code, status, problem)
		}
		return w.Body.String()
	}
	input := func(id, group value.ID, date string) string {
		return fmt.Sprintf(`{"studentId":"%s","semesterId":"%s","classGroupId":"%s","effectiveFrom":"%s"}`, id, semester, group, date)
	}
	const start = "2027-01-04"
	first := input(student, a, start)
	key := value.NewID().String()
	trail.fail = true
	call("/enrolments", first, key, 503, "audit-unavailable")
	trail.fail = false
	var row struct{ ID value.ID }
	if err := json.Unmarshal([]byte(call("/enrolments", first, key, 201, a.String())), &row); err != nil || row.ID == (value.ID{}) {
		t.Fatal("missing enrolment")
	}
	call("/enrolments", first, key, 201, row.ID.String())
	call("/enrolments", input(student, b, start), value.NewID().String(), 409, "student-already-enrolled")
	call("/enrolments", input(inactive, b, start), value.NewID().String(), 409, "student-not-active")
	call("/enrolments", input(second, wrong, start), value.NewID().String(), 422, "class-group-wrong-year")
	call("/enrolments", input(second, b, "2026-12-30"), value.NewID().String(), 422, "effective-date-outside-semester")
	move := fmt.Sprintf(`{"classGroupId":"%s","effectiveFrom":"2027-02-10"}`, b)
	path := "/enrolments/" + row.ID.String()
	if strings.Contains(call(path+"/move", move, `"1"`, 200, b.String()), `"planned"`) {
		t.Error("immediate move has planned class")
	}
	call(path+"/move", move, `"1"`, 412, "version")
	call(path+"/move", move, `"2"`, 422, "placement-date-invalid")
	history := "/students/" + student.String() + "/class-history"
	list := call(history, "", "", 200, "2027-02-09")
	if !strings.Contains(list, "7B") || strings.Index(list, "7B") > strings.Index(list, "7A") {
		t.Error("wrong history order")
	}
	var placed struct{ ID value.ID }
	if err := json.Unmarshal([]byte(call("/enrolments", input(second, a, start), value.NewID().String(), 201, a.String())), &placed); err != nil {
		t.Fatal(err)
	}
	permissions.allowed = access.Filter{ClassGroups: []value.ID{a}}
	call("/enrolments?classGroupId="+b.String(), "", "", 200, `"items":[]`)
	list = call("/enrolments?q=ahm", "", "", 200, second.String())
	if strings.Contains(list, student.String()) {
		t.Error("foreign student in list")
	}
	call(history, "", "", 404, "not-found")
	permissions.allowed = access.Filter{All: true}
	call("/enrolments/"+placed.ID.String()+"/cancel", `{"note":"Salah input"}`, `"1"`, 200, "entered_in_error")
	call("/students/"+second.String()+"/class-history", "", "", 200, a.String())
	on := func(d string) value.Date {
		v, err := value.ParseDate(d)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	check := func(d string, want value.ID) {
		t.Helper()
		id, err := svc.ClassGroupOf(ctx, student, on(d))
		if want == (value.ID{}) {
			if !errors.Is(err, roster.ErrNotFound) {
				t.Fatal("placement during gap", err)
			}
			return
		}
		if id != want || err != nil {
			t.Fatal("wrong dated placement", err)
		}
		ids, err := svc.StudentsIn(ctx, want, on(d))
		// Before cancellation both students were in 7A. Neither belongs there today.
		if want == a {
			if err != nil || len(ids) != 2 || !slices.Contains(ids, student) || !slices.Contains(ids, second) {
				t.Fatal("prior class membership", err)
			}
		} else if err != nil || len(ids) != 1 || ids[0] != student {
			t.Fatal("students in group", err)
		}
	}
	if ids, err := svc.StudentsIn(ctx, a, value.Today(clock)); err != nil || len(ids) != 0 {
		t.Error("cancelled student remains active", err)
	}
	check(start, a)
	check("2027-02-09", a)
	check("2027-02-10", b)
	dispatch := func(name string, p any) {
		t.Helper()
		e, err := event.New(name, unit, clock.Now(), p)
		if err != nil {
			t.Fatal(err)
		}
		for range 2 {
			if err := bus.Dispatch(ctx, e); err != nil {
				t.Fatal(err)
			}
		}
	}
	exit := value.NewID()
	dispatch(people.StudentStatusChanged, people.StudentStatusChangedV1{StudentID: student, UnitID: unit, StatusEntryID: exit, Event: "withdrawn", EffectiveOn: on("2027-03-01")})
	check("2027-03-01", value.ID{})
	dispatch(people.StudentStatusChanged, people.StudentStatusChangedV1{StudentID: student, UnitID: unit, StatusEntryID: value.NewID(), ReversesEntryID: &exit, Event: "reinstated", EffectiveOn: on("2027-03-05")})
	check("2027-03-04", value.ID{})
	check("2027-03-05", b)
	dispatch(people.StudentTransferred, people.StudentTransferredV1{StudentID: student, UnitID: unit, Direction: "out", StatusEntryID: value.NewID(), EffectiveOn: on("2027-04-01")})
	check("2027-04-01", value.ID{})
	call(history, "", "", 200, "transferred_out")
	call(history, "", "", 200, "withdrawn")
	var n int
	if err := d.Owner.QueryRow(ctx, "SELECT count(*) FROM roster.outbox WHERE name=$1", roster.EnrolmentChanged).Scan(&n); err != nil || n != 7 {
		t.Fatalf("changes=%d, %v", n, err)
	}
	if err := d.Owner.QueryRow(ctx, `SELECT count(*) FROM audit.entry WHERE unit_id=$1 AND target_type='roster.enrolment'`, unit).Scan(&n); err != nil || n != 7 {
		t.Fatalf("committed audits=%d, %v", n, err)
	}
	for change, count := range map[string]int{"enrolled": 2, "moved": 1, "ended": 3, "reopened": 1} {
		if err := d.Owner.QueryRow(ctx, `SELECT count(*) FROM roster.outbox WHERE name=$1 AND payload->>'change'=$2`, roster.EnrolmentChanged, change).Scan(&n); err != nil || n != count {
			t.Errorf("%s events=%d, want %d", change, n, count)
		}
	}
}
