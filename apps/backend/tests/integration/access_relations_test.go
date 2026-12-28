//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/auth"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

// Placements arrive in ST-06.6. Keep roster homerooms and replace only placement lookup.
type placements struct {
	roster.Service
	groups map[value.ID]value.ID
}

func (p placements) ClassGroupOf(_ context.Context, id value.ID, _ value.Date) (value.ID, error) {
	if group, ok := p.groups[id]; ok {
		return group, nil
	}
	return value.ID{}, roster.ErrNotFound
}

type countedAccounts struct {
	auth.Service
	batches, singles int
}

func (a *countedAccounts) Account(ctx context.Context, id value.ID) (auth.AccountInfo, error) {
	a.singles++
	return a.Service.Account(ctx, id)
}
func (a *countedAccounts) Accounts(ctx context.Context, ids []value.ID) ([]auth.AccountInfo, error) {
	a.batches++
	return a.Service.Accounts(ctx, ids)
}

type eligibleStaff struct {
	people.Service
	offline bool
}

func (e *eligibleStaff) StaffAssignable(context.Context, value.ID, value.Date) error {
	if e.offline {
		return errors.New("offline")
	}
	return nil
}

type relationClock struct{ now time.Time }

func (c *relationClock) Now() time.Time { return c.now }

// The real class group route and a custody consumer share the normal permission middleware.
func TestHTTPRelations(t *testing.T) {
	t.Parallel()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, access.Module, auth.Module, org.Module, roster.Module)
	unit, foundation := value.NewID(), value.NewID()
	seedOrgUnits(t, d.Owner, foundation, unit)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := d.Owner.Exec(t.Context(), sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	teacher, teller, board, peer := value.NewID(), value.NewID(), value.NewID(), value.NewID()
	staff, holder, other := value.NewID(), value.NewID(), value.NewID()
	successor, replacement := value.NewID(), value.NewID()
	for _, m := range []struct {
		id    value.ID
		role  string
		staff *value.ID
	}{{teacher, "homeroom_teacher", &staff}, {successor, "homeroom_teacher", &replacement}, {teller, "teller", &holder}, {peer, "teller", &other}, {board, "foundation_board", nil}} {
		kind := "staff"
		if m.staff == nil {
			kind = "board"
		}
		exec("INSERT INTO auth.account(id,clerk_user_id,kind,staff_id,foundation_id) VALUES ($1,$2,$3,$4,$5)", m.id, m.id.String(), kind, m.staff, foundation)
		exec("INSERT INTO access.membership(unit_id,account_id,foundation_id,read_only) VALUES ($1,$2,$3,$4)", unit, m.id, foundation, m.staff == nil)
		exec("INSERT INTO access.membership_role(unit_id,account_id,role) VALUES ($1,$2,$3)", unit, m.id, m.role)
	}
	outsider := value.NewID()
	exec("INSERT INTO auth.account(id,clerk_user_id,kind,staff_id,foundation_id) VALUES ($1,$2,'staff',$3,$4)", outsider, outsider.String(), value.NewID(), foundation)
	year, grade, a, b := value.NewID(), value.NewID(), value.NewID(), value.NewID()
	exec("INSERT INTO roster.school_year(id,unit_id,name,starts_on,ends_on,status) VALUES ($1,$2,'2026/2027','2026-07-01','2027-06-30','active')", year, unit)
	exec("INSERT INTO roster.grade_level(id,unit_id,code,name,position) VALUES ($1,$2,'seven','Seven',7)", grade, unit)
	exec("INSERT INTO roster.class_group(id,unit_id,school_year_id,grade_level_id,name) VALUES ($1,$2,$3,$4,'7A'),($5,$2,$3,$4,'7B')", a, unit, year, grade, b)
	assign := func(id value.ID, day string) {
		exec("INSERT INTO roster.homeroom_assignment(id,unit_id,class_group_id,staff_id,effective_from,reason,recorded_by) VALUES ($1,$2,$3,$4,$5,'assigned','operator')", value.NewID(), unit, a, id, day)
	}
	assign(staff, "2026-07-01")
	// Load the real account directory separately so only testAuth sets the caller.
	var accounts auth.Service
	instance := fx.New(app.Kernel(t.Context(), testConfig(d.AppURL), slog.New(slog.DiscardHandler)), auth.Module, access.Module, fx.Populate(&accounts))
	if err := instance.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = instance.Stop(context.Background()) })
	var svc access.Service
	var bus event.Bus
	clock := &relationClock{time.Date(2027, 2, 14, 2, 0, 0, 0, time.UTC)}
	studentA, studentB := value.NewID(), value.NewID()
	classes := map[value.ID]value.ID{studentA: a, studentB: b}
	counter := &countedAccounts{Service: accounts}
	eligibility := &eligibleStaff{}
	router := signedInHandler(t, d.AppURL, org.Module, access.Module, roster.Module, modules.BindRelations,
		fx.Provide(func() auth.Service { return counter }, func() people.Service { return eligibility }),
		fx.Replace(fx.Annotate(clock, fx.As(new(value.Clock)))), fx.Populate(&svc, &bus), relationRoutes(classes),
		fx.Decorate(func(r roster.Service) roster.Service { return placements{r, classes} }))
	ctx := tenancy.With(tenancy.WithSubject(t.Context(), teacher.String()), tenancy.Scope{Subject: teacher.String(), Unit: unit, Foundation: foundation, Write: true})
	check := func(user value.ID, method, path string, want int) {
		t.Helper()
		req := httptest.NewRequestWithContext(t.Context(), method, "/api/v1/"+path, nil)
		req.Header.Set(testSubject, user.String())
		req.Header.Set(tenancy.Header, unit.String())
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if path == "custody/enrolments" {
			var ids []value.ID
			if json.Unmarshal(w.Body.Bytes(), &ids) != nil || !slices.Equal(ids, []value.ID{studentA}) {
				t.Error("unexpected enrolment list")
			}
		}
		if w.Code != want {
			t.Fatalf("%s %s = %d, want %d", method, path, w.Code, want)
		}
	}
	group := "roster/class-groups/"
	if err := svc.Can(ctx, "people.student.list", access.Target{}); !errors.Is(err, access.ErrForbidden) {
		t.Fatal("AC-020: homeroom teacher may not list all students", err)
	}
	check(teacher, "GET", group+a.String(), 200)
	check(teacher, "GET", group+b.String(), 404)
	check(teacher, "GET", "custody/students/"+studentA.String(), 200)
	check(teacher, "GET", "custody/students/"+studentB.String(), 404)
	check(teacher, "GET", "custody/enrolments", 200)
	classes[studentA] = b
	change, err := event.New(roster.EnrolmentChanged, unit, clock.Now(), roster.EnrolmentChangedV1{UnitID: unit, StudentID: studentA, Change: "moved", FromClassGroupID: &a, ToClassGroupID: &b, EffectiveOn: value.Today(clock)})
	if err != nil {
		t.Fatal(err)
	}
	// The API instance receives no relay dispatch. Reads expire by TTL.
	clock.now = clock.now.Add(time.Minute)
	check(teacher, "GET", "custody/students/"+studentA.String(), 404)
	// Exercise worker delivery separately after proving the API decisions.
	if err := bus.Dispatch(ctx, change); err != nil {
		t.Fatal(err)
	}

	check(teller, "GET", "custody/records/"+holder.String(), 200)
	check(teller, "GET", "custody/records/"+other.String(), 404)
	check(board, "GET", group+b.String(), 200)
	check(board, "POST", "roster/class-groups", 403)
	if id, err := svc.CurrentStaff(ctx); err != nil || id != staff {
		t.Fatal("current staff", err)
	}
	counter.batches, counter.singles = 0, 0
	if ids, err := svc.MembersWithRole(ctx, "teller"); err != nil || len(ids) != 2 || !slices.Contains(ids, holder) || !slices.Contains(ids, other) {
		t.Fatal("tellers", err)
	}
	if counter.batches != 1 || counter.singles != 0 {
		t.Error("expected one batch for staff roles")
	}
	if ids, err := svc.HoldersOf(ctx, "finance.handover.read", access.Target{HolderStaff: &holder}); err != nil || !slices.Equal(ids, []value.ID{holder}) {
		t.Fatal("handover holders", err)
	}
	if ids, err := svc.BoardAccounts(ctx, foundation); err != nil || !slices.Equal(ids, []value.ID{board}) {
		t.Fatal("board", err)
	}
	if ms, err := svc.MembershipsOf(ctx, teacher); err != nil || len(ms) != 1 || ms[0].UnitID != unit || ms[0].FoundationID != foundation {
		t.Fatal("memberships", err)
	}
	if _, err := svc.MembershipsOf(ctx, peer); !errors.Is(err, access.ErrForbidden) {
		t.Fatal("peer memberships visible")
	}
	if info, err := accounts.AccountOfStaff(ctx, holder); err != nil || info.ID != teller {
		t.Fatal("scoped staff account", err)
	}
	if rows, err := accounts.Accounts(ctx, []value.ID{teacher, teller, outsider}); err != nil || len(rows) != 2 {
		t.Fatal("scoped accounts", err)
	}
	if _, err := accounts.Account(ctx, outsider); !errors.Is(err, auth.ErrNotFound) {
		t.Fatal("account outside unit visible", err)
	}
	if _, err := accounts.Accounts(ctx, make([]value.ID, 201)); err == nil {
		t.Fatal("account batch over limit")
	}
	if _, err := accounts.Account(t.Context(), teacher); !errors.Is(err, auth.ErrNotFound) {
		t.Fatal("unscoped lookup", err)
	}
	if ids, err := svc.ClassGroupsOf(ctx, staff); err != nil || !slices.Equal(ids, []value.ID{a}) {
		t.Fatal("led groups", err)
	}
	check(successor, "GET", group+a.String(), 404)
	clock.now = clock.now.AddDate(0, 0, 1)
	check(teacher, "GET", group+a.String(), 200)
	check(successor, "GET", group+a.String(), 404)
	assign(replacement, "2027-02-15")
	e, err := event.New(roster.HomeroomAssigned, unit, clock.Now(), roster.HomeroomAssignedV1{UnitID: unit, ClassGroupID: a, PreviousStaffID: &staff, StaffID: &replacement, EffectiveFrom: value.Today(clock)})
	if err != nil {
		t.Fatal(err)
	}
	// The API instance receives no relay dispatch. Reads expire by TTL.
	clock.now = clock.now.Add(time.Minute)
	check(teacher, "GET", group+a.String(), 404)
	check(successor, "GET", group+a.String(), 200)
	// Exercise worker delivery separately after proving the API decisions.
	if err := bus.Dispatch(ctx, e); err != nil {
		t.Fatal(err)
	}

	check(teller, "GET", "custody/records/"+holder.String(), 200)
	boardCtx := tenancy.With(tenancy.WithSubject(t.Context(), board.String()), tenancy.Scope{Unit: unit, Subject: board.String(), Foundation: foundation})
	if _, err := svc.CurrentStaff(boardCtx); !errors.Is(err, access.ErrForbidden) {
		t.Error("read-only staff", err)
	}
	eligibility.offline = true
	if err := svc.Can(ctx, "finance.deposit.create", access.Target{ClassGroupID: &a}); !errors.Is(err, access.ErrForbidden) {
		t.Error("offline source allowed write or used stale staff", err)
	}
	eligibility.offline = false
	exec("UPDATE auth.account SET status='deactivated',deactivated_at=now() WHERE id=$1", peer)
	clock.now = clock.now.Add(time.Minute)
	check(peer, "GET", "custody/records/"+other.String(), 404)
	exec("UPDATE access.membership SET status='revoked',revoked_at=now() WHERE account_id=$1", teller)
	clock.now = clock.now.Add(time.Minute)
	check(teller, "GET", "custody/records/"+holder.String(), 403)
}

func relationRoutes(classes map[value.ID]value.ID) fx.Option {
	return app.ProvideRoutes(func(s access.Service) app.Routes {
		return app.Routes{Module: "custody", Title: "Custody test", Contracts: func(c app.Contracts) {
			type request struct {
				Holder value.ID `path:"holder"`
			}
			type response struct{ Body bool }
			type studentRequest struct {
				Student value.ID `path:"student"`
			}
			app.Handle[studentRequest, response](c, "unit", "people.student.read", huma.Operation{OperationID: "testStudent", Method: "GET", Path: "/students/{student}"}, func(ctx context.Context, in *studentRequest) (*response, error) {
				err := s.Can(ctx, "people.student.read", access.Target{StudentID: &in.Student})
				if errors.Is(err, access.ErrNotFound) {
					return nil, huma.Error404NotFound("not-found")
				}
				if err != nil {
					return nil, huma.Error403Forbidden("forbidden")
				}
				return &response{true}, nil
			})
			type list struct{ Body []value.ID }
			app.Handle[struct{}, list](c, "unit", "roster.enrolment.read", huma.Operation{OperationID: "testEnrolment", Method: "GET", Path: "/enrolments"}, func(ctx context.Context, _ *struct{}) (*list, error) {
				filter, err := s.Filter(ctx, "roster.enrolment.read", value.Date{})
				if err != nil {
					return nil, huma.Error403Forbidden("forbidden")
				}
				rows := &list{}
				for id, group := range classes {
					if filter.All || slices.Contains(filter.ClassGroups, group) {
						rows.Body = append(rows.Body, id)
					}
				}
				return rows, nil
			})
			const perm = "finance.handover.read"
			app.Handle[request, response](c, "unit", perm, huma.Operation{OperationID: "testCustody", Method: "GET", Path: "/records/{holder}"}, func(ctx context.Context, in *request) (*response, error) {
				err := s.Can(ctx, perm, access.Target{HolderStaff: &in.Holder})
				if errors.Is(err, access.ErrNotFound) {
					return nil, huma.Error404NotFound("not-found")
				}
				if err != nil {
					return nil, huma.Error403Forbidden("forbidden")
				}
				return &response{true}, nil
			})
		}}
	})
}
