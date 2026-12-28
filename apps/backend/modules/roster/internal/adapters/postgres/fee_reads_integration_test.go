//go:build integration

package postgres_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

func TestFeePlacement(t *testing.T) {
	t.Parallel()
	pool, owner := migrate(t)
	unit := value.NewID()
	ctx := scope(unit, true)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := owner.Exec(t.Context(), sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	last, year, grade := value.NewID(), value.NewID(), value.NewID()
	old, first, second := value.NewID(), value.NewID(), value.NewID()
	oldClass, a, b := value.NewID(), value.NewID(), value.NewID()
	exec("INSERT INTO roster.school_year(id,unit_id,name,starts_on,ends_on,status) VALUES($1,$3,'2025/2026','2025-07-01','2026-06-30','closed'),($2,$3,'2026/2027','2026-07-01','2027-06-30','active')", last, year, unit)
	exec(`INSERT INTO roster.semester(id,unit_id,school_year_id,number,starts_on,ends_on) VALUES($1,$2,$3,1,'2025-07-14','2025-12-19'),
 ($4,$2,$5,1,'2026-07-13','2026-12-18'),($6,$2,$5,2,'2027-01-04','2027-06-18')`, old, unit, last, first, year, second)
	exec("INSERT INTO roster.grade_level(id,unit_id,code,name,position) VALUES($1,$2,'seven','Kelas 7',7)", grade, unit)
	exec("INSERT INTO roster.class_group(id,unit_id,school_year_id,grade_level_id,name) VALUES($1,$2,$3,$4,'7Z'),($5,$2,$6,$4,'7A'),($7,$2,$6,$4,'7B')", oldClass, unit, last, grade, a, year, b)
	place := func(student, semester, class value.ID, from string, ended any) {
		t.Helper()
		id := value.NewID()
		status, reason := "active", any(nil)
		if ended != nil {
			status, reason = "ended", "withdrawn"
		}
		exec("INSERT INTO roster.enrolment(id,unit_id,student_id,semester_id,status,ended_on,end_reason) VALUES($1,$2,$3,$4,$5,$6::date,$7)", id, unit, student, semester, status, ended, reason)
		exec("INSERT INTO roster.placement(id,unit_id,enrolment_id,class_group_id,effective_from,recorded_by) VALUES($1,$2,$3,$4,$5::date,'operator')", value.NewID(), unit, id, class, from)
	}
	returning, fresh, left, dropped := value.NewID(), value.NewID(), value.NewID(), value.NewID()
	place(returning, old, oldClass, "2025-07-14", nil)
	place(returning, first, a, "2026-07-13", nil)
	place(returning, second, b, "2027-01-04", nil)
	place(fresh, first, a, "2026-08-15", nil)
	place(left, first, a, "2026-07-13", "2026-10-01")
	place(dropped, first, a, "2026-07-13", nil)
	lastDay, breakStart := value.NewID(), value.NewID()
	place(lastDay, first, a, "2026-07-13", "2026-12-18")
	place(breakStart, first, a, "2026-07-13", "2026-12-19")

	read := func(student value.ID, on string) (p application.FeePlacement, err error) {
		t.Helper()
		err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			if err := db.ScopeTx(ctx, tx); err != nil {
				return err
			}
			var e error
			p, e = postgres.FeePlacement(ctx, tx, year, student, day(t, on))
			return e
		})
		return p, err
	}
	for _, c := range []struct {
		name      string
		student   value.ID
		on        string
		active    bool
		class     string
		admission string
	}{
		{"before the semester starts", returning, "2026-07-01", false, "", "returning"},
		{"in class", returning, "2026-09-01", true, "7A", "returning"},
		{"break between semesters", returning, "2027-01-01", true, "7A", "returning"},
		{"second semester", returning, "2027-02-01", true, "7B", "returning"},
		{"after the last semester, still in the year", returning, "2027-06-25", true, "7B", "returning"},
		{"before joining", fresh, "2026-08-01", false, "", "first_admission"},
		{"late joiner in class", fresh, "2026-08-15", true, "7A", "first_admission"},
		{"day before leaving", left, "2026-09-30", true, "7A", "first_admission"},
		{"day of leaving", left, "2026-10-01", false, "7A", "first_admission"},
		{"left, during the break", left, "2027-01-01", false, "7A", "first_admission"},
		{"left on final teaching day", lastDay, "2026-12-25", false, "7A", "first_admission"},
		{"attended through final teaching day", breakStart, "2026-12-18", true, "7A", "first_admission"},
		{"left as the break began", breakStart, "2026-12-25", false, "7A", "first_admission"},
		{"not carried into the second semester", dropped, "2027-02-01", false, "7A", "first_admission"},
	} {
		p, err := read(c.student, c.on)
		if err != nil || p.Active != c.active || p.ClassGroupName != c.class || p.Admission != c.admission {
			t.Errorf("%s: %+v, %v", c.name, p, err)
		}
	}
	if p, _ := read(fresh, "2026-09-01"); p.EnrolledOn != day(t, "2026-08-15") || p.GradeLevelID != grade || p.AdmissionYearID != year {
		t.Errorf("late joiner facts: %+v", p)
	}
	if _, err := read(value.NewID(), "2026-09-01"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("unknown student: %v", err)
	}

	// Without last year's roster nobody can tell new pupils from the ones already there.
	exec("DELETE FROM roster.placement p USING roster.enrolment e WHERE e.id=p.enrolment_id AND e.semester_id=$1", old)
	exec("DELETE FROM roster.enrolment WHERE semester_id=$1", old)
	if p, err := read(fresh, "2026-09-01"); err != nil || p.Admission != "unknown" || p.AdmissionYearID != (value.ID{}) {
		t.Errorf("first recorded year: %+v, %v", p, err)
	}

	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		all, err := postgres.FeeCandidates(ctx, tx, year, nil, 10)
		if err != nil || len(all) != 6 || !slices.Contains(all, lastDay) || !slices.Contains(all, breakStart) {
			t.Errorf("all candidates: %d, %v", len(all), err)
		}
		only, err := postgres.FeeCandidates(ctx, tx, year, []value.ID{b}, 10)
		if err != nil || len(only) != 1 || only[0] != returning {
			t.Errorf("class candidates: %v, %v", only, err)
		}
		y, err := postgres.FeeYear(ctx, tx, year)
		if err != nil || y.Name != "2026/2027" || len(y.Semesters) != 2 || y.Status != "active" {
			t.Errorf("year: %+v, %v", y, err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	// Another unit's transaction sees none of it.
	other := scope(value.NewID(), true)
	err = pgx.BeginFunc(other, pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(other, tx); err != nil {
			return err
		}
		_, err := postgres.FeeYear(other, tx, year)
		return err
	})
	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("another unit: %v", err)
	}
}
