//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/jackc/pgx/v5"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

type staffSet map[value.ID]bool

func (s staffSet) StaffAssignable(_ context.Context, id value.ID, _ value.Date) error {
	if !s[id] {
		return people.ErrNotFound
	}
	return nil
}

type groupTrail struct {
	audit.Service
	entries []audit.Entry
	fail    bool
}

func (a *groupTrail) Record(_ context.Context, _ pgx.Tx, e audit.Entry) error {
	if a.fail {
		return errors.New("unavailable")
	}
	a.entries = append(a.entries, e)
	return nil
}
func TestHomeroomHistory(t *testing.T) {
	t.Parallel()
	pool, owner := migrate(t)
	unit, a, b := value.NewID(), value.NewID(), value.NewID()
	ctx := scope(unit, true)
	clock := value.FixedClock{T: day(t, "2027-01-11").MidnightUTC()}
	years := application.NewSchoolYears(postgres.NewSchoolYearStore(pool, noTrail{}), clock)
	y, err := years.Create(ctx, y2026(t, "year"))
	if err != nil {
		t.Fatal(err)
	}
	grades, err := application.NewGradeLevels(postgres.NewGradeLevelStore(pool, noTrail{}), unitLevel("mts")).Seed(ctx, "seed")
	if err != nil {
		t.Fatal(err)
	}
	trail := &groupTrail{fail: true}
	store := postgres.NewGroupStore(pool, clock, trail)
	svc := application.ClassGroups{Store: store, Staff: staffSet{a: true, b: true}, Clock: clock}
	create := application.GroupChange{Key: "create", Year: y.ID, Grade: &grades[0].ID, Name: new("7A"), Staff: a}
	if _, err := svc.Change(ctx, create); !errors.Is(err, application.ErrAudit) {
		t.Fatalf("audit failure: %v", err)
	}
	trail.fail = false
	g, err := svc.Change(ctx, create)
	if err != nil || len(g.History) != 1 {
		t.Fatalf("create history: %v", err)
	}
	if replay, err := svc.Change(ctx, create); err != nil || replay.ID != g.ID {
		t.Fatalf("create replay: %v", err)
	}
	create.Key, create.Name = "dup", new(" 7a ")
	if _, err := svc.Change(ctx, create); !errors.Is(err, domain.ErrClassGroupNameTaken) {
		t.Fatalf("duplicate: %v", err)
	}
	other := scope(value.NewID(), true)
	if _, err := svc.Get(other, g.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("foreign read: %v", err)
	}
	change := application.GroupChange{ID: g.ID, Key: "assign", Staff: b, From: day(t, "2027-02-01")}
	if _, err := svc.Change(other, change); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("foreign write: %v", err)
	}
	bad := change
	bad.Staff = value.NewID()
	if _, err := svc.Change(ctx, bad); !errors.Is(err, domain.ErrStaffNotAssignable) {
		t.Fatalf("staff: %v", err)
	}
	for range 2 {
		if _, err := svc.Change(ctx, change); err != nil {
			t.Fatal(err)
		}
	}
	bad = change
	bad.Key, bad.From = "early", day(t, "2027-01-15")
	if _, err := svc.Change(ctx, bad); !errors.Is(err, domain.ErrHomeroomDateInvalid) {
		t.Fatalf("early: %v", err)
	}
	e, err := event.New(people.StaffAssignmentEnded, unit, clock.Now(), people.StaffAssignmentEndedV1{UnitID: unit, StaffID: b, EndsOn: day(t, "2027-03-31")})
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := store.StaffEnded(ctx, e); err != nil {
			t.Fatal(err)
		}
	}
	if len(trail.entries) != 3 {
		t.Fatalf("audit entries: %d", len(trail.entries))
	}
	for i, want := range []string{"create", "homeroom", "homeroom"} {
		entry := trail.entries[i]
		if entry.Action != "roster.class_group."+want || entry.TargetID != g.ID {
			t.Fatal("wrong audit target")
		}
		if i > 0 {
			found := false
			for _, c := range entry.Changes {
				if c.Field == "staffId" {
					found = string(c.Old) == `"`+[]string{"", a.String(), b.String()}[i]+`"` && string(c.New) == `"`+[]string{"", b.String(), ""}[i]+`"`
				}
			}
			if !found {
				t.Fatal("missing staff change")
			}
		}
	}
	g, err = svc.Get(ctx, g.ID)
	if err != nil || len(g.History) != 3 {
		t.Fatalf("history count %d: %v", len(g.History), err)
	}
	for date, want := range map[string]value.ID{"2027-01-31": a, "2027-02-01": b, "2027-04-01": {}} {
		h, ok := g.Homeroom(day(t, date))
		if ok != (want != value.ID{}) || ok && *h.StaffID != want {
			t.Errorf("wrong teacher on %s", date)
		}
	}
	var count int
	if err := owner.QueryRow(ctx, "SELECT count(*) FROM roster.outbox WHERE name=$1", roster.HomeroomAssigned).Scan(&count); err != nil || count != 2 {
		t.Fatalf("events %d: %v", count, err)
	}

	var api roster.Service
	cfg := config.Config{Env: config.Local, DatabaseURL: pool.Config().ConnString(), DBMaxConns: 2}
	container := fx.New(app.Kernel(t.Context(), cfg, slog.New(slog.DiscardHandler)), roster.Module, fx.Populate(&api))
	if err := container.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := container.Stop(t.Context()); err != nil {
			t.Error(err)
		}
	}()
	read := scope(unit, false)
	feb := day(t, "2027-02-01")
	if staff, err := api.HomeroomOf(read, g.ID, feb); err != nil || staff != b {
		t.Fatalf("service teacher: %v", err)
	}
	if _, err := api.HomeroomOf(read, g.ID, day(t, "2027-04-01")); !errors.Is(err, roster.ErrNotFound) {
		t.Fatalf("cleared teacher: %v", err)
	}
	if ids, err := api.ClassGroupsLedBy(read, b, feb); err != nil || len(ids) != 1 || ids[0] != g.ID {
		t.Fatalf("groups led: %v", err)
	}
	t.Run("future assignment cannot restore access", func(t *testing.T) {
		for _, d := range []string{"2027-05-01", "2027-05-12"} {
			if _, err := svc.Change(ctx, application.GroupChange{ID: g.ID, Key: "schedule-" + d, Staff: a, From: day(t, d)}); err != nil {
				t.Fatal(err)
			}
		}
		departure, err := event.New(people.StaffAssignmentEnded, unit, clock.Now(), people.StaffAssignmentEndedV1{UnitID: unit, StaffID: a, EndsOn: day(t, "2027-04-10")})
		if err != nil {
			t.Fatal(err)
		}
		for range 2 {
			if err := store.StaffEnded(ctx, departure); err != nil {
				t.Fatal(err)
			}
		}
		for _, d := range []string{"2027-04-11", "2027-05-01", "2027-05-11", "2027-05-12", "2027-06-01"} {
			on := day(t, d)
			if _, err := api.HomeroomOf(read, g.ID, on); !errors.Is(err, roster.ErrNotFound) {
				t.Errorf("homeroom on %s: %v", d, err)
			}
			if ids, err := api.ClassGroupsLedBy(read, a, on); err != nil || len(ids) != 0 {
				t.Errorf("departed teacher has access on %s: %v", d, err)
			}
		}
	})
	g, err = svc.Get(ctx, g.ID)
	if err != nil {
		t.Fatal(err)
	}
	student := value.NewID()
	if ids, err := api.StudentsIn(read, g.ID, feb); err != nil || len(ids) != 0 {
		t.Fatalf("empty group: %v", err)
	}
	if _, err := api.ClassGroupOf(read, student, feb); !errors.Is(err, roster.ErrNotFound) {
		t.Fatalf("missing placement: %v", err)
	}
	enrolment := value.NewID()
	_, err = owner.Exec(ctx, `INSERT INTO roster.enrolment(id,unit_id,student_id,semester_id,status,ended_on,end_reason) VALUES ($1,$2,$3,$4,'ended','2027-03-01','withdrawn')`, enrolment, unit, student, y.Semesters[1].ID)
	if err != nil {
		t.Fatal(err)
	}
	_, err = owner.Exec(ctx, `INSERT INTO roster.placement(id,enrolment_id,unit_id,class_group_id,effective_from,recorded_by) VALUES ($4,$1,$2,$3,'2027-02-01','operator')`, enrolment, unit, g.ID, value.NewID())
	if err != nil {
		t.Fatal(err)
	}
	var seen int
	if err := store.VisitSpans(read, feb, feb, func(id, class, grade value.ID, name string, _ int16, start, end value.Date) {
		seen++
		if id != student || class != g.ID || grade != grades[0].ID || name == "" || start.After(feb) || end.Before(feb) {
			t.Error("invalid reporting span")
		}
	}); err != nil || seen != 1 {
		t.Fatalf("report placements: %d %v", seen, err)
	}
	if ids, err := api.StudentsIn(read, g.ID, feb); err != nil || len(ids) != 1 || ids[0] != student {
		t.Fatal("dated class membership", err)
	}
	if ids, err := api.StudentsIn(other, g.ID, feb); err == nil && len(ids) != 0 {
		t.Fatal("foreign class membership")
	}
	start := day(t, "2027-02-02")
	if _, _, err := years.ChangeSemesterDates(ctx, y.Semesters[1].ID, 1, &start, nil); !errors.Is(err, domain.ErrOutsideDates) {
		t.Errorf("semester excluded a placement: %v", err)
	}
	febStore := postgres.NewGroupStore(pool, value.FixedClock{T: feb.MidnightUTC()}, trail)
	state, err := febStore.Read(read)
	if err != nil || len(state.Groups) != 1 || state.Groups[0].EnrolledCount != 1 {
		t.Fatalf("enrolled count: %v", err)
	}
	if id, err := api.ClassGroupOf(read, student, feb); err != nil || id != g.ID {
		t.Fatalf("placement: %v", err)
	}
	if groups, err := api.ClassGroupsOf(read, []value.ID{student, value.NewID()}, feb); err != nil || len(groups) != 1 || groups[student] != g.ID {
		t.Fatalf("classes of a list: %v %v", groups, err)
	}
	if groups, err := api.ClassGroupsOf(other, []value.ID{student}, feb); err == nil && len(groups) != 0 {
		t.Fatal("another unit read a placement")
	}
	if _, err := api.ClassGroupOf(other, student, feb); !errors.Is(err, roster.ErrNotFound) {
		t.Fatalf("other placement: %v", err)
	}
	if _, err := api.ClassGroupOf(read, student, day(t, "2027-03-01")); !errors.Is(err, roster.ErrNotFound) {
		t.Fatalf("ended placement: %v", err)
	}
	if _, err := svc.Change(ctx, application.GroupChange{ID: g.ID, Version: g.Version, Archive: true}); !errors.Is(err, domain.ErrClassGroupNotEmpty) {
		t.Fatalf("future placement: %v", err)
	}
}

func TestMismatchedDeparture(t *testing.T) {
	t.Parallel()
	pool, owner := migrate(t)
	unit := value.NewID()
	store := postgres.NewGroupStore(pool, value.SystemClock{}, noTrail{})
	e, err := event.New(people.StaffAssignmentEnded, unit, value.SystemClock{}.Now(), people.StaffAssignmentEndedV1{UnitID: value.NewID(), StaffID: value.NewID(), EndsOn: day(t, "2027-03-01")})
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := store.StaffEnded(scope(unit, true), e); err != nil {
			t.Fatal(err)
		}
	}
	var n int
	if err := owner.QueryRow(t.Context(), "SELECT count(*) FROM roster.inbox WHERE event_id=$1 AND unit_id=$2 AND handler='roster.staff_ended.unit_mismatch'", e.ID, unit).Scan(&n); err != nil || n != 1 {
		t.Fatalf("discarded events: %d, %v", n, err)
	}
}
