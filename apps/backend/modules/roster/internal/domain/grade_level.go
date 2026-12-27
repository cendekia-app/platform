package domain

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	// ErrGradeLevelNotFound means the grade level is not in this unit.
	ErrGradeLevelNotFound = errors.New("tingkat kelas tidak ditemukan")
	// ErrGradeLevelsExist means the unit already has grade levels, so seeding is refused (FR-006).
	ErrGradeLevelsExist = errors.New("tingkat kelas sudah dibuat")
	// ErrGradeLevelNameTaken means another grade level of the unit that is not archived has the name (FR-007).
	ErrGradeLevelNameTaken = errors.New("nama tingkat kelas sudah dipakai")
	// ErrGradeLevelInUse means a class group of a planned or active year still uses the grade level (FR-007).
	ErrGradeLevelInUse = errors.New("tingkat kelas masih dipakai rombel")
	// ErrGradeLevelArchived means the grade level is archived and cannot change or take class groups (FR-009).
	ErrGradeLevelArchived = errors.New("tingkat kelas sudah diarsipkan")
)

// defaultGrades are the grade names of each unit level, in order. TK and RA
// use groups A and B; a pesantren sets its own. packages/core keeps the same
// table in src/organization/levels.ts.
var defaultGrades = map[string][]string{
	"tk":        {"A", "B"},
	"ra":        {"A", "B"},
	"sd":        gradeRange(1, 6),
	"mi":        gradeRange(1, 6),
	"smp":       gradeRange(7, 9),
	"mts":       gradeRange(7, 9),
	"sma":       gradeRange(10, 12),
	"ma":        gradeRange(10, 12),
	"smk":       gradeRange(10, 13),
	"pesantren": nil,
	// The shorter course of the ministry's guide; a school with the longer one adds a year.
	"mdt_ula":    gradeRange(1, 4),
	"mdt_wustha": gradeRange(1, 2),
	"mdt_ulya":   gradeRange(1, 2),
	// Paket A, B and C. A course provider has groups in place of grades.
	"pkbm": gradeRange(1, 12),
	"lkp":  nil,
}

func gradeRange(from, to int) []string {
	grades := make([]string, 0, to-from+1)
	for g := from; g <= to; g++ {
		grades = append(grades, strconv.Itoa(g))
	}
	return grades
}

// DefaultGrades returns the grade names of a unit level in order, or nil for a
// level that has none or that roster does not know.
func DefaultGrades(level string) []string {
	return append([]string(nil), defaultGrades[level]...)
}

// GradeLevel is one grade (tingkat) of a unit, such as "7" in an MTs.
type GradeLevel struct {
	ID       value.ID
	Code     string // stable key, for example "7" or "a"
	Name     string // what the school calls it
	Position int32  // 1–99, the order lists use
	Archived bool
	Version  int32
}

var gradeCodePattern = regexp.MustCompile(`^[a-z0-9_]{1,20}$`)

// SeedGradeLevels returns one grade level per default grade of level, in order
// at positions 1, 2, … (FR-006). existing are the unit's grade levels, archived
// ones included: a unit that has any is refused with ErrGradeLevelsExist.
func SeedGradeLevels(level string, existing []GradeLevel) ([]GradeLevel, error) {
	if len(existing) > 0 {
		return nil, ErrGradeLevelsExist
	}
	grades := DefaultGrades(level)
	if len(grades) == 0 {
		return nil, &FieldError{
			Location: "unit.level",
			Message:  "Jenjang unit ini tidak punya tingkat kelas bawaan, tambahkan tingkat kelas satu per satu",
		}
	}
	seeded := make([]GradeLevel, len(grades))
	for i, g := range grades {
		seeded[i] = GradeLevel{
			ID: value.NewID(), Code: strings.ToLower(g), Name: g, Position: int32(i + 1), Version: 1,
		}
	}
	return seeded, nil
}

// NewGradeLevel checks a new grade level against FR-007 and returns it with
// version 1. existing are the unit's grade levels, archived ones included.
func NewGradeLevel(code, name string, position int32, existing []GradeLevel) (GradeLevel, error) {
	if !gradeCodePattern.MatchString(code) {
		return GradeLevel{}, &FieldError{
			Location: "body.code",
			Message:  "Kode hanya boleh huruf kecil, angka dan garis bawah, paling banyak 20 karakter",
		}
	}
	for _, o := range existing {
		if o.Code == code {
			return GradeLevel{}, &FieldError{Location: "body.code", Message: "Kode tingkat kelas sudah dipakai"}
		}
	}
	g := GradeLevel{ID: value.NewID(), Code: code, Version: 1}
	if err := g.set(name, position, existing); err != nil {
		return GradeLevel{}, err
	}
	return g, nil
}

// Change renames or reorders the grade level (FR-007); nil keeps a field.
// others are the unit's grade levels.
func (g GradeLevel) Change(version int32, name *string, position *int32, others []GradeLevel) (GradeLevel, error) {
	if version != g.Version {
		return GradeLevel{}, ErrVersionMismatch
	}
	if g.Archived {
		return GradeLevel{}, ErrGradeLevelArchived
	}
	newName, newPosition := g.Name, g.Position
	if name != nil {
		newName = *name
	}
	if position != nil {
		newPosition = *position
	}
	if err := g.set(newName, newPosition, others); err != nil {
		return GradeLevel{}, err
	}
	g.Version++
	return g, nil
}

// Archive retires the grade level (FR-007). inUse reports whether a class
// group that is not archived, of a planned or active year, uses it.
func (g GradeLevel) Archive(version int32, inUse bool) (GradeLevel, error) {
	if version != g.Version {
		return GradeLevel{}, ErrVersionMismatch
	}
	if g.Archived {
		return GradeLevel{}, ErrGradeLevelArchived
	}
	if inUse {
		return GradeLevel{}, ErrGradeLevelInUse
	}
	g.Archived = true
	g.Version++
	return g, nil
}

// set validates and stores the editable fields. The name is trimmed, and must
// differ, ignoring case, from every other grade level that is not archived.
func (g *GradeLevel) set(name string, position int32, others []GradeLevel) error {
	name = strings.TrimSpace(name)
	switch n := utf8.RuneCountInString(name); {
	case n == 0 || n > 50:
		return &FieldError{Location: "body.name", Message: "Nama tingkat kelas harus 1 sampai 50 karakter"}
	case strings.IndexFunc(name, unicode.IsControl) >= 0:
		return &FieldError{Location: "body.name", Message: "Nama tingkat kelas tidak boleh berisi karakter kontrol"}
	}
	if position < 1 || position > 99 {
		return &FieldError{Location: "body.position", Message: "Urutan harus antara 1 dan 99"}
	}
	for _, o := range others {
		if o.ID != g.ID && !o.Archived && strings.EqualFold(o.Name, name) {
			return ErrGradeLevelNameTaken
		}
	}
	g.Name, g.Position = name, position
	return nil
}
