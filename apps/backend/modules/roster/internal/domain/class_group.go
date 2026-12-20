package domain

import (
	"errors"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	ErrClassGroupNameTaken = errors.New("nama rombel sudah dipakai di tahun ajaran ini")
	ErrClassGroupArchived  = errors.New("rombel sudah diarsipkan")
	ErrClassGroupNotEmpty  = errors.New("rombel masih berisi siswa")
	ErrStaffNotAssignable  = errors.New("pegawai tidak bertugas di unit ini")
	ErrHomeroomDateInvalid = errors.New("tanggal mulai wali kelas tidak valid")
)

// ClassGroup keeps homeroom history in recording order, oldest first.
type ClassGroup struct {
	ID, SchoolYearID, GradeLevelID value.ID
	Name                           string
	Capacity                       *int32
	Archived                       bool
	Version                        int32
	EnrolledCount                  int32
	History                        []HomeroomAssignment
}

type HomeroomAssignment struct {
	ID            value.ID
	StaffID       *value.ID // nil when the last staff assignment ended
	EffectiveFrom Day
	CreatedAt     time.Time
}

// GroupDetails describes the editable fields after applying a patch.
type GroupDetails struct {
	Grade    GradeLevel
	Name     string
	Capacity *int32
}

// NewClassGroup records the first assignment from the later of today and
// the year's start. The caller checks staff eligibility on that date.
func NewClassGroup(year SchoolYear, details GroupDetails, staff value.ID, today Day, existing []ClassGroup) (ClassGroup, error) {
	if year.Status == Closed {
		return ClassGroup{}, ErrSchoolYearClosed
	}
	g := ClassGroup{ID: value.NewID(), SchoolYearID: year.ID}
	if err := g.set(details, existing); err != nil {
		return ClassGroup{}, err
	}
	from := today
	if from.Before(year.Period.Start) {
		from = year.Period.Start
	}
	return g.Assign(year.Period, staff, from)
}

func (g *ClassGroup) set(d GroupDetails, existing []ClassGroup) error {
	if d.Grade.Archived {
		return ErrGradeLevelArchived
	}
	name := strings.TrimSpace(d.Name)
	if n := utf8.RuneCountInString(name); n == 0 || n > 50 || !utf8.ValidString(name) || strings.IndexFunc(d.Name, unicode.IsControl) >= 0 {
		return &FieldError{Location: "body.name", Message: "Nama rombel harus 1 sampai 50 karakter tanpa karakter kontrol"}
	}
	if d.Capacity != nil && (*d.Capacity < 1 || *d.Capacity > 100) {
		return &FieldError{Location: "body.capacity", Message: "Kapasitas harus antara 1 dan 100"}
	}
	// Archived groups still reserve their name for the year.
	for _, other := range existing {
		if other.ID != g.ID && other.SchoolYearID == g.SchoolYearID && strings.EqualFold(other.Name, name) {
			return ErrClassGroupNameTaken
		}
	}
	g.GradeLevelID, g.Name, g.Capacity = d.Grade.ID, name, d.Capacity
	return nil
}

func (g ClassGroup) Change(version int32, d GroupDetails, existing []ClassGroup) (ClassGroup, error) {
	if version != g.Version {
		return ClassGroup{}, ErrVersionMismatch
	}
	if g.Archived {
		return ClassGroup{}, ErrClassGroupArchived
	}
	if err := g.set(d, existing); err != nil {
		return ClassGroup{}, err
	}
	g.Version++
	return g, nil
}

// Homeroom returns the latest assignment effective on the date. A later
// recording on the same day takes precedence, including a clearance.
func (g ClassGroup) Homeroom(on Day) (HomeroomAssignment, bool) {
	var current HomeroomAssignment
	for _, h := range g.History {
		if !h.EffectiveFrom.After(on) && !h.EffectiveFrom.Before(current.EffectiveFrom) {
			current = h
		}
	}
	return current, current.StaffID != nil
}

func (g ClassGroup) Assign(year Period, staff value.ID, from Day) (ClassGroup, error) {
	if g.Archived {
		return ClassGroup{}, ErrClassGroupArchived
	}
	if staff == (value.ID{}) {
		return ClassGroup{}, ErrStaffNotAssignable
	}
	if !year.Contains(from) {
		return ClassGroup{}, ErrHomeroomDateInvalid
	}
	for _, h := range g.History {
		if from.Before(h.EffectiveFrom) {
			return ClassGroup{}, ErrHomeroomDateInvalid
		}
	}
	return g.appendAssignment(&staff, from), nil
}

// ClearHomeroom cancels each period the departing teacher would still lead.
// Resolve the winner on each date so a later replacement is never cleared.
func (g ClassGroup) ClearHomeroom(staff value.ID, ended Day) (ClassGroup, bool) {
	next := ended.AddDays(1)
	dates := []Day{next}
	for _, h := range g.History {
		if h.EffectiveFrom.After(next) && h.StaffID != nil && *h.StaffID == staff {
			dates = append(dates, h.EffectiveFrom)
		}
	}
	previous := g.Version
	for _, date := range dates {
		if h, ok := g.Homeroom(date); ok && *h.StaffID == staff {
			g = g.appendAssignment(nil, date)
		}
	}
	return g, g.Version != previous
}

func (g ClassGroup) appendAssignment(staff *value.ID, from Day) ClassGroup {
	g.History = append(slices.Clip(g.History), HomeroomAssignment{ID: value.NewID(), StaffID: staff, EffectiveFrom: from})
	g.Version++
	return g
}

// Archive requires the caller to check placements on or after today.
func (g ClassGroup) Archive(version int32, hasPlacements bool) (ClassGroup, error) {
	if version != g.Version {
		return ClassGroup{}, ErrVersionMismatch
	}
	if g.Archived {
		return ClassGroup{}, ErrClassGroupArchived
	}
	if hasPlacements {
		return ClassGroup{}, ErrClassGroupNotEmpty
	}
	g.Archived = true
	g.Version++
	return g, nil
}
