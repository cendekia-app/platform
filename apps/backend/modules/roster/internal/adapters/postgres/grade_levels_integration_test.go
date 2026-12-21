//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

type unitLevel string

func (u unitLevel) Level(context.Context) (string, error) { return string(u), nil }

// gradeSetup returns the grade level and school year use cases on one
// migrated database, plus the owner's pool.
func gradeSetup(t *testing.T) (*application.GradeLevels, *application.SchoolYears, *pgxpool.Pool) {
	t.Helper()
	pool, owner := migrate(t)
	clock := value.FixedClock{T: time.Date(2027, 1, 11, 2, 0, 0, 0, time.UTC)}
	return application.NewGradeLevels(postgres.NewGradeLevelStore(pool, noTrail{}), unitLevel("mts")),
		application.NewSchoolYears(postgres.NewSchoolYearStore(pool, noTrail{}), clock), owner
}

// classGroup stands in for the class group store, which comes with FR-008.
func classGroup(t *testing.T, owner *pgxpool.Pool, unit, year, grade value.ID, name string) value.ID {
	t.Helper()
	id := value.NewID()
	_, err := owner.Exec(t.Context(), `INSERT INTO roster.class_group (id, unit_id, school_year_id, grade_level_id, name)
		VALUES ($1, $2, $3, $4, $5)`, id, unit, year, grade, name)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// TestGradeLevelLifecycle covers AC-006 and AC-007 against PostgreSQL.
func TestGradeLevelLifecycle(t *testing.T) {
	t.Parallel()
	grades, years, owner := gradeSetup(t)
	unit := value.NewID()
	ctx := scope(unit, true)

	seeded, err := grades.Seed(ctx, "s1")
	if err != nil {
		t.Fatal(err)
	}
	listed, err := grades.List(ctx, false)
	if err != nil || len(listed) != 3 || listed[0] != seeded[0] || listed[2].Name != "9" || listed[2].Position != 3 {
		t.Fatalf("AC-006 list = %+v (%v), want 7, 8, 9 at positions 1–3", listed, err)
	}
	if replay, err := grades.Seed(ctx, "s1"); err != nil || len(replay) != 3 || replay[1] != seeded[1] {
		t.Errorf("replayed seed: %+v, %v", replay, err)
	}
	if _, err := grades.Seed(ctx, "s2"); !errors.Is(err, domain.ErrGradeLevelsExist) {
		t.Errorf("AC-006 seed again: err = %v, want ErrGradeLevelsExist", err)
	}

	seven, eight := seeded[0], seeded[1]
	renamed, err := grades.Change(ctx, eight.ID, 1, new("VIII"), new(int32(5)))
	if err != nil || renamed.Name != "VIII" || renamed.Version != 2 {
		t.Fatalf("rename: %+v, %v", renamed, err)
	}
	if _, err := grades.Change(ctx, eight.ID, 1, new("Delapan"), nil); !errors.Is(err, domain.ErrVersionMismatch) {
		t.Errorf("stale version: err = %v", err)
	}
	if replay, _ := grades.Seed(ctx, "s1"); replay[1].Name != "8" {
		t.Errorf("a replay must answer as the first response did, got %q", replay[1].Name)
	}

	// AC-007: "7A" of the active year uses grade 7.
	year, err := years.Create(ctx, y2026(t, "y1"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := years.Activate(ctx, year.ID, 1); err != nil {
		t.Fatal(err)
	}
	classGroup(t, owner, unit, year.ID, seven.ID, "7A")
	if _, err := grades.Archive(ctx, seven.ID, 1); !errors.Is(err, domain.ErrGradeLevelInUse) {
		t.Errorf("AC-007 archive grade 7: err = %v, want ErrGradeLevelInUse", err)
	}
	if _, err := owner.Exec(t.Context(), `UPDATE roster.school_year SET status = 'closed' WHERE id = $1`, year.ID); err != nil {
		t.Fatal(err)
	}
	archived, err := grades.Archive(ctx, seven.ID, 1)
	if err != nil || !archived.Archived || archived.Version != 2 {
		t.Fatalf("archive once the year is closed: %+v, %v", archived, err)
	}
	if active, _ := grades.List(ctx, false); len(active) != 2 {
		t.Errorf("list without archived: %d grade levels, want 2", len(active))
	}

	// An archived grade level's name is free again, its code is not.
	if _, err := grades.Create(ctx, application.CreateGradeLevel{Key: "c1", Code: "7b", Name: "7", Position: 1}); err != nil {
		t.Errorf("reuse an archived name: %v", err)
	}
	_, err = grades.Create(ctx, application.CreateGradeLevel{Key: "c2", Code: "7", Name: "Tujuh", Position: 1})
	var fe *domain.FieldError
	if !errors.As(err, &fe) || fe.Location != "body.code" {
		t.Errorf("reuse an archived code: err = %v, want a field error on body.code", err)
	}
}

// TestConcurrentGradeLevelCreates: the lock and the name index keep one of two
// racing creates with the same name.
func TestConcurrentGradeLevelCreates(t *testing.T) {
	t.Parallel()
	grades, _, _ := gradeSetup(t)
	ctx := scope(value.NewID(), true)
	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i, code := range []string{"tahfidz_a", "tahfidz_b"} {
		wg.Go(func() {
			_, errs[i] = grades.Create(ctx, application.CreateGradeLevel{
				Key: code, Code: code, Name: "Tahfidz", Position: 1,
			})
		})
	}
	wg.Wait()
	taken := 0
	for _, err := range errs {
		switch {
		case errors.Is(err, domain.ErrGradeLevelNameTaken):
			taken++
		case err != nil:
			t.Errorf("unexpected error: %v", err)
		}
	}
	if taken != 1 {
		t.Errorf("%d creates refused, want exactly 1", taken)
	}
}

// TestGradeLevelIsolation: a unit never sees or changes another unit's grade levels.
func TestGradeLevelIsolation(t *testing.T) {
	t.Parallel()
	grades, _, _ := gradeSetup(t)
	a, b := scope(value.NewID(), true), scope(value.NewID(), true)
	seeded, err := grades.Seed(a, "k")
	if err != nil {
		t.Fatal(err)
	}
	if other, err := grades.List(b, true); err != nil || len(other) != 0 {
		t.Errorf("unit B lists %d of A's grade levels (%v)", len(other), err)
	}
	if _, err := grades.Change(b, seeded[0].ID, 1, new("X"), nil); !errors.Is(err, domain.ErrGradeLevelNotFound) {
		t.Errorf("unit B changes A's grade level: err = %v, want ErrGradeLevelNotFound", err)
	}
	if _, err := grades.Seed(b, "k"); err != nil {
		t.Errorf("unit B seeds its own with the same key: %v", err)
	}
}

// TestDownDropsGradeReplays: rolling 0002 back forgets the grade level
// replays and keeps the school year ones.
func TestDownDropsGradeReplays(t *testing.T) {
	t.Parallel()
	grades, years, owner := gradeSetup(t)
	unit := value.NewID()
	ctx := scope(unit, true)
	if _, err := years.Create(ctx, y2026(t, "year-1")); err != nil {
		t.Fatal(err)
	}
	if _, err := grades.Seed(ctx, "seed-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := grades.Create(ctx, application.CreateGradeLevel{Key: "create-1", Code: "tahfiz", Name: "Tahfiz", Position: 10}); err != nil {
		t.Fatal(err)
	}
	migration, err := os.ReadFile("../../../migrations/0002_class_structure.sql")
	if err != nil {
		t.Fatal(err)
	}
	_, down, ok := strings.Cut(string(migration), "-- +goose Down")
	if !ok {
		t.Fatal("0002 has no Down section")
	}
	// Later migrations hold foreign keys to class_group, so the table drops at the
	// end of Down cannot run on the full schema; this test covers the replay delete.
	down, _, _ = strings.Cut(down, "DROP TABLE outbox;")
	if _, err := owner.Exec(t.Context(), "SET search_path TO roster;\n"+down); err != nil {
		t.Fatal(err)
	}
	rows, err := owner.Query(t.Context(), "SELECT key FROM roster.idempotency WHERE unit_id = $1 ORDER BY key", unit)
	if err != nil {
		t.Fatal(err)
	}
	keys, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(keys, []string{"year-1"}) {
		t.Errorf("replays after Down: %v, want only the school year", keys)
	}
}
