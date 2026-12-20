package domain_test

import (
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

func groupDetails() domain.GroupDetails {
	return domain.GroupDetails{Grade: domain.GradeLevel{ID: value.NewID()}, Name: " 7A "}
}

func TestCreateClassGroup(t *testing.T) {
	y := ac001Year(t)
	teacher := value.NewID()
	for _, tc := range []struct{ today, from string }{
		{"2026-06-30", "2026-07-01"}, {"2027-01-02", "2027-01-02"},
	} {
		g, err := domain.NewClassGroup(y, groupDetails(), teacher, day(t, tc.today), nil)
		if err != nil {
			t.Fatal(err)
		}
		if g.Name != "7A" || g.Version != 1 || len(g.History) != 1 {
			t.Fatal("unexpected initial group")
		}
		h, ok := g.Homeroom(day(t, tc.from))
		if !ok || *h.StaffID != teacher || h.EffectiveFrom != day(t, tc.from) {
			t.Error("wrong first assignment")
		}
		if _, ok := g.Homeroom(day(t, "2026-06-29")); ok {
			t.Error("teacher visible before first assignment")
		}
	}
}

func TestClassGroupStructure(t *testing.T) {
	y := ac001Year(t)
	d := groupDetails()
	staff := value.NewID()
	existing := []domain.ClassGroup{{ID: value.NewID(), SchoolYearID: y.ID, Name: "7a", Archived: true}}
	create := func() error { _, err := domain.NewClassGroup(y, d, staff, y.Period.Start, existing); return err }
	if !errors.Is(create(), domain.ErrClassGroupNameTaken) {
		t.Fatal("accepted a duplicate in the same year")
	}
	existing[0].SchoolYearID = value.NewID()
	if err := create(); err != nil {
		t.Fatal(err)
	}
	d.Grade.Archived = true
	if !errors.Is(create(), domain.ErrGradeLevelArchived) {
		t.Fatal("accepted an archived grade")
	}
	d.Grade.Archived = false
	staff = value.ID{}
	if !errors.Is(create(), domain.ErrStaffNotAssignable) {
		t.Fatal("accepted missing staff")
	}
	staff = value.NewID()
	for _, name := range []string{"  ", "7\nA"} {
		d.Name = name
		if !errors.As(create(), new(*domain.FieldError)) {
			t.Error("accepted invalid name")
		}
	}
	d = groupDetails()
	capacity := int32(101)
	d.Capacity = &capacity
	if !errors.As(create(), new(*domain.FieldError)) {
		t.Error("accepted excessive capacity")
	}
	d.Capacity = nil
	y.Status = domain.Closed
	if !errors.Is(create(), domain.ErrSchoolYearClosed) {
		t.Fatal("accepted closed year")
	}
}

func TestHomeroomEffectiveDate(t *testing.T) {
	y := ac001Year(t)
	first, second := value.NewID(), value.NewID()
	g, err := domain.NewClassGroup(y, groupDetails(), first, y.Period.Start, nil)
	if err != nil {
		t.Fatal(err)
	}
	from := day(t, "2027-02-01")
	changed, err := g.Assign(y.Period, second, from)
	if err != nil {
		t.Fatal(err)
	}
	if len(g.History) != 1 || len(changed.History) != 2 || changed.Version != 2 {
		t.Fatal("history or version changed incorrectly")
	}
	before, ok := changed.Homeroom(day(t, "2027-01-31"))
	if !ok || *before.StaffID != first {
		t.Fatal("lost previous assignment")
	}
	after, ok := changed.Homeroom(from)
	if !ok || *after.StaffID != second {
		t.Fatal("replacement missing on effective date")
	}
	for _, date := range []string{"2026-06-30", "2027-01-15", "2027-07-01"} {
		if _, err := changed.Assign(y.Period, first, day(t, date)); !errors.Is(err, domain.ErrHomeroomDateInvalid) {
			t.Errorf("date %s: %v", date, err)
		}
	}
	if _, cleared := changed.ClearHomeroom(first, day(t, "2027-01-31")); cleared {
		t.Error("cleared replacement")
	}
	ended := day(t, "2027-03-31")
	cleared, ok := changed.ClearHomeroom(second, ended)
	if !ok || len(cleared.History) != 3 {
		t.Fatal("missing clearance")
	}
	if _, ok := cleared.Homeroom(ended); !ok {
		t.Error("cleared too early")
	}
	if _, ok := cleared.Homeroom(day(t, "2027-04-01")); ok {
		t.Error("still assigned")
	}
	if _, ok := cleared.ClearHomeroom(second, ended); ok {
		t.Error("duplicate clearance")
	}
}

func TestClassGroupChangeAndArchive(t *testing.T) {
	y := ac001Year(t)
	d := groupDetails()
	g, err := domain.NewClassGroup(y, d, value.NewID(), y.Period.Start, nil)
	if err != nil {
		t.Fatal(err)
	}
	d.Name = "7B"
	changed, err := g.Change(1, d, []domain.ClassGroup{g})
	if err != nil || changed.Name != "7B" || changed.Version != 2 {
		t.Fatalf("change: %v", err)
	}
	if _, err := changed.Archive(1, false); !errors.Is(err, domain.ErrVersionMismatch) {
		t.Error("accepted stale version")
	}
	if _, err := changed.Archive(2, true); !errors.Is(err, domain.ErrClassGroupNotEmpty) {
		t.Error("archived occupied group")
	}
	archived, err := changed.Archive(2, false)
	if err != nil || !archived.Archived || archived.Version != 3 {
		t.Fatalf("archive: %v", err)
	}
	if _, err := archived.Change(3, d, nil); !errors.Is(err, domain.ErrClassGroupArchived) {
		t.Error("changed archived group")
	}
}

func TestDeparturePreservesLaterReplacement(t *testing.T) {
	y := ac001Year(t)
	a, b := value.NewID(), value.NewID()
	g, err := domain.NewClassGroup(y, groupDetails(), a, y.Period.Start, nil)
	if err != nil {
		t.Fatal(err)
	}
	future := day(t, "2027-04-15")
	for _, staff := range []value.ID{a, b} {
		g, err = g.Assign(y.Period, staff, future)
		if err != nil {
			t.Fatal(err)
		}
	}
	cleared, ok := g.ClearHomeroom(a, day(t, "2027-03-31"))
	if !ok {
		t.Fatal("expected clearance")
	}
	if h, ok := cleared.Homeroom(future); !ok || *h.StaffID != b {
		t.Fatal("lost same-day replacement")
	}
}
