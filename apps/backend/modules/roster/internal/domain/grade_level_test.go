package domain_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

func seed(t *testing.T, level string) []domain.GradeLevel {
	t.Helper()
	grades, err := domain.SeedGradeLevels(level, nil)
	if err != nil {
		t.Fatal(err)
	}
	return grades
}

func ptr[T any](v T) *T { return &v }

func TestDefaultGrades(t *testing.T) {
	t.Parallel()
	cases := map[string][]string{
		"tk": {"A", "B"}, "ra": {"A", "B"},
		"sd": {"1", "2", "3", "4", "5", "6"}, "mi": {"1", "2", "3", "4", "5", "6"},
		"smp": {"7", "8", "9"}, "mts": {"7", "8", "9"},
		"sma": {"10", "11", "12"}, "ma": {"10", "11", "12"},
		"smk":     {"10", "11", "12", "13"},
		"mdt_ula": {"1", "2", "3", "4"}, "mdt_wustha": {"1", "2"}, "mdt_ulya": {"1", "2"},
		"pkbm":      {"1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12"},
		"pesantren": nil, "lkp": nil, "unknown": nil,
	}
	for level, want := range cases {
		if got := domain.DefaultGrades(level); !slices.Equal(got, want) {
			t.Errorf("DefaultGrades(%q) = %v, want %v", level, got, want)
		}
	}
	domain.DefaultGrades("mts")[0] = "x"
	if domain.DefaultGrades("mts")[0] != "7" {
		t.Error("DefaultGrades must return a copy")
	}
}

// AC-006: seeding an MTs makes "7", "8", "9" at positions 1–3; seeding again is refused.
func TestSeedGradeLevels(t *testing.T) {
	t.Parallel()
	grades := seed(t, "mts")
	if len(grades) != 3 {
		t.Fatalf("got %d grade levels, want 3", len(grades))
	}
	for i, g := range grades {
		want := []string{"7", "8", "9"}[i]
		if g.Code != want || g.Name != want || g.Position != int32(i+1) || g.Version != 1 || g.Archived {
			t.Errorf("grade %d = %+v, want %s at position %d, version 1", i, g, want, i+1)
		}
	}
	if tk := seed(t, "tk"); tk[0].Code != "a" || tk[0].Name != "A" {
		t.Errorf("TK grade = %+v, want code a named A", tk[0])
	}
	if _, err := domain.SeedGradeLevels("mts", grades); !errors.Is(err, domain.ErrGradeLevelsExist) {
		t.Errorf("seed again: err = %v, want ErrGradeLevelsExist", err)
	}
	archived := grades[0]
	archived.Archived = true
	if _, err := domain.SeedGradeLevels("mts", []domain.GradeLevel{archived}); !errors.Is(err, domain.ErrGradeLevelsExist) {
		t.Errorf("seed with only archived grades: err = %v, want ErrGradeLevelsExist", err)
	}
	_, err := domain.SeedGradeLevels("pesantren", nil)
	wantField(t, err, "unit.level")
}

func TestNewGradeLevel(t *testing.T) {
	t.Parallel()
	existing := seed(t, "mts")
	g, err := domain.NewGradeLevel("tahfidz", "  Kelas Tahfidz ", 4, existing)
	if err != nil {
		t.Fatal(err)
	}
	if g.Name != "Kelas Tahfidz" || g.Position != 4 || g.Version != 1 {
		t.Errorf("got %+v, want the trimmed name at position 4, version 1", g)
	}

	for _, code := range []string{"", "Kelas7", "kelas-7", "abcdefghijklmnopqrstu"} {
		_, err := domain.NewGradeLevel(code, "Kelas", 4, existing)
		wantField(t, err, "body.code")
	}
	_, err = domain.NewGradeLevel("7", "Tujuh", 4, existing)
	wantField(t, err, "body.code")
	for _, name := range []string{"", "   ", "nama\x07", strings.Repeat("a", 51)} {
		_, err := domain.NewGradeLevel("x", name, 4, existing)
		wantField(t, err, "body.name")
	}
	for _, position := range []int32{0, 100} {
		_, err := domain.NewGradeLevel("x", "X", position, existing)
		wantField(t, err, "body.position")
	}
	if _, err := domain.NewGradeLevel("tujuh", " 7 ", 4, existing); !errors.Is(err, domain.ErrGradeLevelNameTaken) {
		t.Errorf("duplicate name: err = %v, want ErrGradeLevelNameTaken", err)
	}
}

func TestChangeGradeLevel(t *testing.T) {
	t.Parallel()
	grades := seed(t, "mts")
	g := grades[0]
	renamed, err := g.Change(1, ptr("VII"), ptr(int32(5)), grades)
	if err != nil {
		t.Fatal(err)
	}
	if renamed.Name != "VII" || renamed.Position != 5 || renamed.Version != 2 || renamed.Code != "7" {
		t.Errorf("got %+v, want VII at position 5, version 2, code kept", renamed)
	}
	if same, err := g.Change(1, ptr("7"), nil, grades); err != nil || same.Name != "7" {
		t.Errorf("keeping its own name: got %+v, %v", same, err)
	}
	if _, err := g.Change(2, ptr("VII"), nil, grades); !errors.Is(err, domain.ErrVersionMismatch) {
		t.Errorf("stale version: err = %v, want ErrVersionMismatch", err)
	}
	if _, err := g.Change(1, ptr("8"), nil, grades); !errors.Is(err, domain.ErrGradeLevelNameTaken) {
		t.Errorf("another grade's name: err = %v, want ErrGradeLevelNameTaken", err)
	}

	archived, err := grades[1].Archive(1, false)
	if err != nil {
		t.Fatal(err)
	}
	others := []domain.GradeLevel{g, archived, grades[2]}
	if _, err := g.Change(1, ptr("8"), nil, others); err != nil {
		t.Errorf("an archived grade's name is free: %v", err)
	}
	if _, err := archived.Change(2, ptr("Delapan"), nil, others); !errors.Is(err, domain.ErrGradeLevelArchived) {
		t.Errorf("changing an archived grade: err = %v, want ErrGradeLevelArchived", err)
	}
	_, err = g.Change(1, nil, ptr(int32(0)), grades)
	wantField(t, err, "body.position")
}

// AC-007: a grade level that a class group uses cannot be archived.
func TestArchiveGradeLevel(t *testing.T) {
	t.Parallel()
	g := seed(t, "mts")[0]
	if _, err := g.Archive(1, true); !errors.Is(err, domain.ErrGradeLevelInUse) {
		t.Errorf("in use: err = %v, want ErrGradeLevelInUse", err)
	}
	if _, err := g.Archive(3, false); !errors.Is(err, domain.ErrVersionMismatch) {
		t.Errorf("stale version: err = %v, want ErrVersionMismatch", err)
	}
	archived, err := g.Archive(1, false)
	if err != nil {
		t.Fatal(err)
	}
	if !archived.Archived || archived.Version != 2 {
		t.Errorf("got %+v, want archived at version 2", archived)
	}
	if _, err := archived.Archive(2, false); !errors.Is(err, domain.ErrGradeLevelArchived) {
		t.Errorf("archiving twice: err = %v, want ErrGradeLevelArchived", err)
	}
}
