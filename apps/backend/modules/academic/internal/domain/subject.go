// Package domain holds what a unit teaches and who teaches it.
package domain

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	ErrOff         = errors.New("academic: not switched on for this unit")
	ErrNotFound    = errors.New("academic: not found")
	ErrTaken       = errors.New("academic: subject code already used")
	ErrTeaching    = errors.New("academic: subject or teacher is not in the unit")
	ErrNoPreset    = errors.New("academic: no subject list for this level")
	ErrUnavailable = errors.New("academic: source unavailable")
)

// VersionError refuses a write from an old version.
type VersionError struct{ Current int32 }

func (e *VersionError) Error() string {
	return fmt.Sprintf("academic: record is at version %d", e.Current)
}

// FieldError names the field a person has to change.
type FieldError struct{ Field, Message string }

func (e *FieldError) Error() string { return e.Field + ": " + e.Message }

// How a subject appears in a report.
const (
	Score     = "score"
	Narrative = "narrative"
)

type Subject struct {
	ID                              value.ID
	Code, Name, Category, Reporting string
	Position                        int32
	Archived                        bool
	Version                         int32
}

var codePattern = regexp.MustCompile(`^[A-Z0-9-]{2,12}$`)

// Clean trims and checks a subject a person typed.
func (s Subject) Clean() (Subject, error) {
	s.Code, s.Name = strings.ToUpper(strings.TrimSpace(s.Code)), strings.Join(strings.Fields(s.Name), " ")
	switch {
	case !codePattern.MatchString(s.Code):
		return s, &FieldError{"body.code", "Kode berisi 2 sampai 12 huruf, angka atau tanda hubung"}
	case len([]rune(s.Name)) < 2 || len([]rune(s.Name)) > 100:
		return s, &FieldError{"body.name", "Nama berisi 2 sampai 100 karakter"}
	case s.Position < 1 || s.Position > 200:
		return s, &FieldError{"body.position", "Urutan antara 1 dan 200"}
	}
	return s, nil
}

// Teaching is one subject of a class with its teacher.
type Teaching struct {
	ID, SchoolYear, Class value.ID
	Subject               Subject
	Staff                 value.ID
}

// Post is one row of a class's list as a person saves it.
type Post struct{ Subject, Staff value.ID }

// CheckPosts refuses a subject that appears twice.
func CheckPosts(posts []Post) error {
	seen := map[value.ID]bool{}
	for _, p := range posts {
		if p.Subject == (value.ID{}) || p.Staff == (value.ID{}) || seen[p.Subject] {
			return ErrTeaching
		}
		seen[p.Subject] = true
	}
	return nil
}

type entry struct{ code, name, category string }

// The subjects of the national structure per level: Permendikdasmen 13/2025 for schools, KMA 1503/2025 for madrasah.
var (
	early = []entry{
		{"NAB", "Nilai Agama dan Budi Pekerti", "general"},
		{"JD", "Jati Diri", "general"},
		{"LMS", "Dasar-dasar Literasi, Matematika, Sains, Rekayasa, Teknologi, dan Seni", "general"},
	}
	religion = []entry{{"PAI", "Pendidikan Agama dan Budi Pekerti", "religion"}}
	madrasah = []entry{
		{"QH", "Al-Qur'an Hadis", "religion"},
		{"AA", "Akidah Akhlak", "religion"},
		{"FIK", "Fikih", "religion"},
		{"SKI", "Sejarah Kebudayaan Islam", "religion"},
		{"BAR", "Bahasa Arab", "religion"},
	}
	civics  = []entry{{"PP", "Pendidikan Pancasila", "general"}, {"BIN", "Bahasa Indonesia", "general"}, {"MTK", "Matematika", "general"}}
	primary = []entry{
		{"IPAS", "Ilmu Pengetahuan Alam dan Sosial", "general"},
		{"PJOK", "Pendidikan Jasmani, Olahraga, dan Kesehatan", "general"},
		{"SB", "Seni dan Budaya", "general"},
		{"BIG", "Bahasa Inggris", "general"},
		{"KKA", "Koding dan Kecerdasan Artifisial", "elective"},
		{"MULOK", "Muatan Lokal", "local"},
	}
	junior = []entry{
		{"IPA", "Ilmu Pengetahuan Alam", "general"},
		{"IPS", "Ilmu Pengetahuan Sosial", "general"},
		{"BIG", "Bahasa Inggris", "general"},
		{"PJOK", "Pendidikan Jasmani, Olahraga, dan Kesehatan", "general"},
		{"INF", "Informatika", "general"},
		{"SBP", "Seni dan Prakarya", "general"},
		{"KKA", "Koding dan Kecerdasan Artifisial", "elective"},
		{"MULOK", "Muatan Lokal", "local"},
	}
	senior = []entry{
		{"BIG", "Bahasa Inggris", "general"},
		{"PJOK", "Pendidikan Jasmani, Olahraga, dan Kesehatan", "general"},
		{"SEJ", "Sejarah", "general"},
		{"SB", "Seni dan Budaya", "general"},
		{"FIS", "Fisika", "general"},
		{"KIM", "Kimia", "general"},
		{"BIO", "Biologi", "general"},
		{"EKO", "Ekonomi", "general"},
		{"SOS", "Sosiologi", "general"},
		{"GEO", "Geografi", "general"},
		{"INF", "Informatika", "general"},
		{"MTKL", "Matematika Tingkat Lanjut", "elective"},
		{"KKA", "Koding dan Kecerdasan Artifisial", "elective"},
		{"MULOK", "Muatan Lokal", "local"},
	}
	vocational = []entry{
		{"BIG", "Bahasa Inggris", "general"},
		{"PJOK", "Pendidikan Jasmani, Olahraga, dan Kesehatan", "general"},
		{"SEJ", "Sejarah", "general"},
		{"SB", "Seni dan Budaya", "general"},
		{"INF", "Informatika", "general"},
		{"IPAS", "Projek Ilmu Pengetahuan Alam dan Sosial", "general"},
		{"DPK", "Dasar-dasar Program Keahlian", "general"},
		{"KK", "Konsentrasi Keahlian", "general"},
		{"PKK", "Projek Kreatif dan Kewirausahaan", "general"},
		{"PKL", "Praktik Kerja Lapangan", "general"},
		{"MULOK", "Muatan Lokal", "local"},
	}
)

var presets = map[string][]entry{
	"tk": early, "ra": early,
	"sd":  slices.Concat(religion, civics, primary),
	"mi":  slices.Concat(madrasah, civics, primary),
	"smp": slices.Concat(religion, civics, junior),
	"mts": slices.Concat(madrasah, civics, junior),
	"sma": slices.Concat(religion, civics, senior),
	"ma":  slices.Concat(madrasah, civics, senior),
	"smk": slices.Concat(religion, civics, vocational),
}

// Missing returns the subjects of level's structure that existing lacks, after the last place in use.
func Missing(level string, existing []Subject) ([]Subject, error) {
	list, ok := presets[level]
	if !ok {
		return nil, ErrNoPreset
	}
	reporting := Score
	if level == "tk" || level == "ra" {
		reporting = Narrative
	}
	last := int32(0)
	have := map[string]bool{}
	for _, s := range existing {
		have[s.Code] = true
		last = max(last, s.Position)
	}
	var out []Subject
	for _, e := range list {
		if have[e.code] {
			continue
		}
		last = min(last+1, 200)
		out = append(out, Subject{ID: value.NewID(), Code: e.code, Name: e.name, Category: e.category, Reporting: reporting, Position: last, Version: 1})
	}
	return out, nil
}
