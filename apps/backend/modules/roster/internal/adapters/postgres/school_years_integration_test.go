//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

var pg *testpg.Server

func TestMain(m *testing.M) { os.Exit(testpg.Main(m, &pg)) }

// noTrail accepts every entry. tests/integration checks what is recorded.
type noTrail struct{ audit.Service }

func (noTrail) Record(context.Context, pgx.Tx, audit.Entry) error { return nil }

// setup migrates a fresh database as `api migrate` does and returns the use
// cases on the application role, plus the owner's pool.
func setup(t *testing.T) (*application.SchoolYears, *pgxpool.Pool) {
	t.Helper()
	pool, owner := migrate(t)
	clock := value.FixedClock{T: time.Date(2027, 1, 11, 2, 0, 0, 0, time.UTC)}
	return application.NewSchoolYears(postgres.NewSchoolYearStore(pool, noTrail{}), clock), owner
}

// migrate migrates a fresh database and returns a pool on the application
// role, searching roster's schema, and the owner's pool.
func migrate(t *testing.T) (*pgxpool.Pool, *pgxpool.Pool) {
	t.Helper()
	d := pg.NewDatabase(t)
	cfg := config.Config{Env: config.Local, DatabaseURL: d.OwnerURL, DBMaxConns: 1}
	if err := fx.New(app.Kernel(t.Context(), cfg, slog.New(slog.DiscardHandler)), roster.Module, app.Migrate).Err(); err != nil {
		t.Fatal(err)
	}
	pc, err := pgxpool.ParseConfig(d.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	pc.ConnConfig.RuntimeParams["search_path"] = roster.Name
	pool, err := pgxpool.NewWithConfig(t.Context(), pc)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool, d.Owner
}

func scope(unit value.ID, write bool) context.Context {
	return tenancy.With(context.Background(), tenancy.Scope{Subject: "operator", Unit: unit, Write: write})
}

func day(t *testing.T, s string) domain.Day {
	t.Helper()
	v, err := value.ParseDate(s)
	if err != nil {
		t.Fatal(err)
	}
	d, err := domain.ParseDay(v, "test")
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func year(t *testing.T, key, name, start, end string, semesters ...string) application.CreateSchoolYear {
	t.Helper()
	return application.CreateSchoolYear{Key: key, Name: name,
		Period: domain.Period{Start: day(t, start), End: day(t, end)},
		Semesters: []domain.SemesterInput{
			{Number: 1, Period: domain.Period{Start: day(t, semesters[0]), End: day(t, semesters[1])}},
			{Number: 2, Period: domain.Period{Start: day(t, semesters[2]), End: day(t, semesters[3])}},
		}}
}

func y2026(t *testing.T, key string) application.CreateSchoolYear {
	t.Helper()
	return year(t, key, "2026/2027", "2026-07-01", "2027-06-30", "2026-07-01", "2026-12-31", "2027-01-01", "2027-06-30")
}

func y2027(t *testing.T, key, start string) application.CreateSchoolYear {
	t.Helper()
	return year(t, key, "2027/2028", start, "2028-06-30", "2027-07-01", "2027-12-31", "2028-01-01", "2028-06-30")
}

// TestSchoolYearLifecycle covers AC-001 to AC-004 against PostgreSQL.
func TestSchoolYearLifecycle(t *testing.T) {
	t.Parallel()
	uc, _ := setup(t)
	ctx := scope(value.NewID(), true)

	created, err := uc.Create(ctx, y2026(t, "k1"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := uc.Get(ctx, created.ID)
	if err != nil || got != created || got.Status != domain.Planned || got.Version != 1 {
		t.Fatalf("AC-001 stored %+v (%v), want %+v", got, err, created)
	}
	if replay, err := uc.Create(ctx, y2026(t, "k1")); err != nil || replay.ID != created.ID {
		t.Fatalf("replayed key: %v, id %s want %s", err, replay.ID, created.ID)
	}
	if _, err := uc.Create(ctx, y2027(t, "k1", "2027-07-01")); !errors.Is(err, domain.ErrIdempotencyKeyReused) {
		t.Errorf("key reused for another year: err = %v", err)
	}
	if _, err := uc.Create(ctx, y2027(t, "k2", "2027-06-01")); !errors.Is(err, domain.ErrSchoolYearOverlap) {
		t.Errorf("AC-002 overlap: err = %v", err)
	}
	next, err := uc.Create(ctx, y2027(t, "k3", "2027-07-01"))
	if err != nil {
		t.Fatal(err)
	}
	years, err := uc.List(ctx)
	if err != nil || len(years) != 2 || years[0].ID != next.ID {
		t.Fatalf("list: %d years (%v), want 2 newest first", len(years), err)
	}

	if _, _, err := uc.CurrentSemester(ctx, nil); !errors.Is(err, domain.ErrNoCurrentSemester) {
		t.Errorf("no active year: err = %v", err)
	}
	active, err := uc.Activate(ctx, created.ID, 1)
	if err != nil || active.Status != domain.Active || active.Version != 2 {
		t.Fatalf("activate: %+v, %v", active, err)
	}
	if _, err := uc.Activate(ctx, created.ID, 1); !errors.Is(err, domain.ErrVersionMismatch) {
		t.Errorf("stale If-Match: err = %v", err)
	}
	if _, err := uc.Activate(ctx, next.ID, 1); !errors.Is(err, domain.ErrActiveYearExists) {
		t.Errorf("AC-003 second active year: err = %v", err)
	}
	if _, s, err := uc.CurrentSemester(ctx, nil); err != nil || s.Number != 2 {
		t.Errorf("AC-004 today (2027-01-11): semester %d, %v", s.Number, err)
	}
	july := day(t, "2027-07-15")
	if _, _, err := uc.CurrentSemester(ctx, &july); !errors.Is(err, domain.ErrNoCurrentSemester) {
		t.Errorf("AC-004 2027-07-15: err = %v", err)
	}

	start := day(t, "2027-01-06")
	if _, sem, err := uc.ChangeSemesterDates(ctx, created.Semesters[1].ID, 1, &start, nil); err != nil || sem.Version != 2 {
		t.Fatalf("move semester 2: %+v, %v", sem, err)
	}
	if _, _, err := uc.ChangeSemesterDates(ctx, created.Semesters[1].ID, 1, &start, nil); !errors.Is(err, domain.ErrVersionMismatch) {
		t.Errorf("stale semester version: err = %v", err)
	}
	into := day(t, "2027-07-02")
	if _, err := uc.ChangeDates(ctx, created.ID, 2, nil, &into); !errors.Is(err, domain.ErrSchoolYearOverlap) {
		t.Errorf("end inside the next year: err = %v", err)
	}
	if got, _ := uc.Get(ctx, created.ID); got.Semesters[1].Period.Start != start || got.Period.End != day(t, "2027-06-30") {
		t.Errorf("stored year %+v", got)
	}
	replay, err := uc.Create(ctx, y2026(t, "k1"))
	if err != nil || replay.ID != created.ID || replay.Status != domain.Planned || replay.Version != 1 ||
		replay.Semesters[1].Version != 1 || replay.Semesters[1].Period.Start != created.Semesters[1].Period.Start {
		t.Errorf("replay after changes must return the first response: %+v, %v", replay, err)
	}
}

// TestExpiredKey checks the seven-day key lifetime: an older key is free
// again, though no cleanup job has removed its row.
func TestExpiredKey(t *testing.T) {
	t.Parallel()
	uc, owner := setup(t)
	ctx := scope(value.NewID(), true)
	first, err := uc.Create(ctx, y2026(t, "k1"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := owner.Exec(t.Context(), `UPDATE roster.idempotency SET created_at = now() - interval '7 days 1 minute'`); err != nil {
		t.Fatal(err)
	}
	second, err := uc.Create(ctx, y2027(t, "k1", "2027-07-01"))
	if err != nil || second.ID == first.ID {
		t.Fatalf("expired key must read as new: %+v, %v", second, err)
	}
	if again, err := uc.Create(ctx, y2027(t, "k1", "2027-07-01")); err != nil || again.ID != second.ID {
		t.Errorf("replay of the reused key: %+v, %v", again, err)
	}
	if _, err := uc.Create(ctx, y2026(t, "k1")); !errors.Is(err, domain.ErrIdempotencyKeyReused) {
		t.Errorf("the old request no longer owns the key: err = %v", err)
	}
}

// TestConcurrentOverlappingCreates is AC-003's race: of many operators creating
// overlapping years at once, exactly one succeeds.
func TestConcurrentOverlappingCreates(t *testing.T) {
	t.Parallel()
	uc, owner := setup(t)
	unit := value.NewID()
	ctx := scope(unit, true)
	// Different names with the same dates: only the lock, not a unique key, can refuse the overlap.
	names := []string{"2026/2027", "2030/2031", "2031/2032", "2032/2033", "2033/2034", "2034/2035"}
	var (
		wg               sync.WaitGroup
		mu               sync.Mutex
		ok, overlap, bad int
	)
	for i, name := range names {
		wg.Go(func() {
			c := year(t, "race-"+string(rune('a'+i)), name, "2026-07-01", "2027-06-30",
				"2026-07-01", "2026-12-31", "2027-01-01", "2027-06-30")
			_, err := uc.Create(ctx, c)
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				ok++
			case errors.Is(err, domain.ErrSchoolYearOverlap):
				overlap++
			default:
				bad++
				t.Errorf("create: %v", err)
			}
		})
	}
	wg.Wait()
	if ok != 1 || overlap != len(names)-1 || bad != 0 {
		t.Fatalf("%d created, %d refused as overlapping, %d failed; want 1, %d, 0", ok, overlap, bad, len(names)-1)
	}
	var rows int
	if err := owner.QueryRow(t.Context(), `SELECT count(*) FROM roster.school_year WHERE unit_id = $1`, unit).Scan(&rows); err != nil || rows != 1 {
		t.Fatalf("stored years = %d (%v), want 1", rows, err)
	}
}

// TestOneActiveYearConstraint proves BR-008 holds below the use case: the
// database refuses a second active year of the same unit.
func TestOneActiveYearConstraint(t *testing.T) {
	t.Parallel()
	uc, owner := setup(t)
	unit := value.NewID()
	ctx := scope(unit, true)
	a, err := uc.Create(ctx, y2026(t, "k1"))
	if err != nil {
		t.Fatal(err)
	}
	b, err := uc.Create(ctx, y2027(t, "k2", "2027-07-01"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := owner.Exec(t.Context(), `UPDATE roster.school_year SET status = 'active' WHERE id = $1`, a.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := owner.Exec(t.Context(), `UPDATE roster.school_year SET status = 'active' WHERE id = $1`, b.ID); err == nil {
		t.Fatal("a second active year of one unit was stored")
	}
}

// TestSchoolYearIsolation proves one unit never sees or changes another unit's
// years, and a read-only scope writes nothing.
func TestSchoolYearIsolation(t *testing.T) {
	t.Parallel()
	uc, _ := setup(t)
	unitA, unitB := value.NewID(), value.NewID()
	a, err := uc.Create(scope(unitA, true), y2026(t, "k1"))
	if err != nil {
		t.Fatal(err)
	}
	ctxB := scope(unitB, true)
	if years, err := uc.List(ctxB); err != nil || len(years) != 0 {
		t.Errorf("B lists %d years (%v), want 0", len(years), err)
	}
	if _, err := uc.Get(ctxB, a.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("B reading A's year: err = %v", err)
	}
	if _, err := uc.Activate(ctxB, a.ID, 1); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("B activating A's year: err = %v", err)
	}
	if _, err := uc.Create(ctxB, y2026(t, "k1")); err != nil {
		t.Errorf("B creating its own 2026/2027 with the same key: %v", err)
	}
	if _, err := uc.Create(scope(value.NewID(), false), y2026(t, "k1")); err == nil {
		t.Error("a read-only scope created a school year")
	}
	if got, err := uc.Get(scope(unitA, false), a.ID); err != nil || got.Status != domain.Planned {
		t.Errorf("A reading its own year read-only: %+v, %v", got, err)
	}
}

func TestConcurrentYearActivation(t *testing.T) {
	t.Parallel()
	uc, _ := setup(t)
	ctx := scope(value.NewID(), true)
	start := make(chan struct{})
	results := make(chan error, 2)
	for _, input := range []application.CreateSchoolYear{y2026(t, "activate-first"), y2027(t, "activate-second", "2027-07-01")} {
		y, err := uc.Create(ctx, input)
		if err != nil {
			t.Fatal(err)
		}
		go func() { <-start; _, err := uc.Activate(ctx, y.ID, y.Version); results <- err }()
	}
	close(start)
	a, b := <-results, <-results
	if a == nil {
		a, b = b, a
	}
	if b != nil || !errors.Is(a, domain.ErrActiveYearExists) {
		t.Fatalf("expected one active year, got %v and %v", a, b)
	}
	years, err := uc.List(ctx)
	if err != nil || len(years) != 2 || (years[0].Status == domain.Active) == (years[1].Status == domain.Active) {
		t.Fatalf("active year invariant: %v, %v", years, err)
	}
}
