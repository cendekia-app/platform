// Package domain holds roster's entities, rules and errors. It is plain Go: no
// HTTP, no SQL and no framework, so every rule here is tested without I/O.
package domain

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Status is where a school year is in its life.
type Status string

// Statuses of a school year (FR-001, FR-003).
const (
	Planned Status = "planned"
	Active  Status = "active"
	Closed  Status = "closed"
)

var (
	// ErrNotFound means the school year or semester is not in this unit.
	ErrNotFound = errors.New("tahun ajaran atau semester tidak ditemukan")
	// ErrVersionMismatch means the caller's If-Match version is not the stored one.
	ErrVersionMismatch = errors.New("data sudah diubah orang lain, muat ulang lalu coba lagi")
	// ErrSchoolYearOverlap means the dates overlap another school year of the unit (FR-002).
	ErrSchoolYearOverlap = errors.New("tanggal tahun ajaran bertumpuk dengan tahun ajaran lain")
	// ErrSemesterDatesInvalid means a semester lies outside its year or overlaps the other (FR-002).
	ErrSemesterDatesInvalid = errors.New("tanggal semester tidak valid")
	// ErrActiveYearExists means the unit already has an active school year (FR-003, BR-008).
	ErrActiveYearExists = errors.New("sudah ada tahun ajaran aktif")
	// ErrSchoolYearClosed means the school year is closed and cannot change.
	ErrSchoolYearClosed = errors.New("tahun ajaran sudah ditutup")
	// ErrNoCurrentSemester means no semester of the active year contains the date (FR-004).
	ErrNoCurrentSemester = errors.New("belum ada semester berjalan")
	// ErrIdempotencyKeyReused means the key was used before for a different request.
	ErrIdempotencyKeyReused = errors.New("kunci idempotensi sudah dipakai untuk permintaan lain")
)

// FieldError is a validation-failed problem on one request field.
type FieldError struct {
	Location string // for example "body.name"
	Message  string
}

func (e *FieldError) Error() string { return e.Location + ": " + e.Message }

// Jakarta is the unit's calendar zone. Indonesia keeps no daylight saving time,
// so a fixed UTC+7 offset is exact and needs no time zone database.
var Jakarta = time.FixedZone("WIB", 7*60*60)

// Day is a calendar date at midnight UTC. It never carries a time of day.
type Day struct{ t time.Time }

// ParseDay reads a wire date; the zero date is missing. location names the
// field in an error.
func ParseDay(d value.Date, location string) (Day, error) {
	t, err := time.Parse(time.DateOnly, d.String())
	if err != nil {
		return Day{}, &FieldError{Location: location, Message: "Tanggal harus berformat TTTT-BB-HH"}
	}
	return Day{t: t}, nil
}

// DayOf is the calendar date of instant t in Asia/Jakarta.
func DayOf(t time.Time) Day {
	y, m, d := t.In(Jakarta).Date()
	return Day{t: time.Date(y, m, d, 0, 0, 0, 0, time.UTC)}
}

// DayFromTime is the date part of t, read in UTC.
func DayFromTime(t time.Time) Day {
	y, m, d := t.UTC().Date()
	return Day{t: time.Date(y, m, d, 0, 0, 0, 0, time.UTC)}
}

// Time is the day at midnight UTC.
func (d Day) Time() time.Time { return d.t }

// Value is the day on the wire. A Day always lies within value.Date's range.
func (d Day) Value() value.Date {
	v, err := value.ParseDate(d.t.Format(time.DateOnly))
	if err != nil {
		panic(fmt.Sprintf("roster: day %s outside the date range: %v", d.t.Format(time.DateOnly), err))
	}
	return v
}

// Before reports whether d is earlier than o.
func (d Day) Before(o Day) bool { return d.t.Before(o.t) }

// After reports whether d is later than o.
func (d Day) After(o Day) bool { return d.t.After(o.t) }

func (d Day) String() string { return d.t.Format(time.DateOnly) }

// Period is an inclusive range of days.
type Period struct{ Start, End Day }

// Contains reports whether d is inside p, both ends included.
func (p Period) Contains(d Day) bool { return !d.Before(p.Start) && !d.After(p.End) }

// Covers reports whether o lies wholly inside p.
func (p Period) Covers(o Period) bool { return p.Contains(o.Start) && p.Contains(o.End) }

// Overlaps reports whether p and o share at least one day.
func (p Period) Overlaps(o Period) bool { return !p.End.Before(o.Start) && !o.End.Before(p.Start) }

// Semester is one half of a school year.
type Semester struct {
	ID      value.ID
	Number  int32 // 1 or 2
	Period  Period
	Version int32
}

// SchoolYear is a unit's school year, July to June, with its two semesters.
type SchoolYear struct {
	ID        value.ID
	Name      string // "2026/2027"
	Period    Period
	Status    Status
	Semesters [2]Semester // index 0 is semester 1
	Version   int32
}

// SemesterInput is one semester as the operator gives it.
type SemesterInput struct {
	Number int32
	Period Period
}

var namePattern = regexp.MustCompile(`^([0-9]{4})/([0-9]{4})$`)

// NewSchoolYear checks a new school year against FR-002 and returns it planned
// with version 1. Overlap with other years is checked by CheckNoOverlap.
func NewSchoolYear(name string, period Period, semesters []SemesterInput) (SchoolYear, error) {
	if err := checkName(name); err != nil {
		return SchoolYear{}, err
	}
	if !period.Start.Before(period.End) {
		return SchoolYear{}, &FieldError{Location: "body.endsOn", Message: "Tanggal selesai harus setelah tanggal mulai"}
	}
	y := SchoolYear{ID: value.NewID(), Name: name, Period: period, Status: Planned, Version: 1}
	if len(semesters) != 2 {
		return SchoolYear{}, &FieldError{Location: "body.semesters", Message: "Isi semester 1 dan semester 2"}
	}
	seen := [2]bool{}
	for i, s := range semesters {
		if s.Number != 1 && s.Number != 2 || seen[s.Number-1] {
			return SchoolYear{}, &FieldError{
				Location: fmt.Sprintf("body.semesters[%d].number", i),
				Message:  "Isi semester 1 dan semester 2, masing-masing sekali",
			}
		}
		seen[s.Number-1] = true
		y.Semesters[s.Number-1] = Semester{ID: value.NewID(), Number: s.Number, Period: s.Period, Version: 1}
	}
	if err := y.checkSemesters(); err != nil {
		return SchoolYear{}, err
	}
	return y, nil
}

// checkName requires "YYYY/YYYY" with consecutive years.
func checkName(name string) error {
	m := namePattern.FindStringSubmatch(name)
	if m != nil {
		first, _ := strconv.Atoi(m[1])
		second, _ := strconv.Atoi(m[2])
		if second == first+1 {
			return nil
		}
	}
	return &FieldError{Location: "body.name", Message: "Nama tahun ajaran harus dua tahun berurutan, misalnya 2026/2027"}
}

// checkSemesters keeps both semesters inside the year, in order, without
// overlap (BR-008).
func (y SchoolYear) checkSemesters() error {
	s1, s2 := y.Semesters[0].Period, y.Semesters[1].Period
	switch {
	case s1.End.Before(s1.Start), s2.End.Before(s2.Start):
		return ErrSemesterDatesInvalid
	case !y.Period.Covers(s1), !y.Period.Covers(s2):
		return ErrSemesterDatesInvalid
	case !s1.End.Before(s2.Start):
		return ErrSemesterDatesInvalid
	}
	return nil
}

// CheckNoOverlap refuses y when its dates overlap, or its name repeats, another
// year of the unit (FR-002). others may include y itself, which is skipped.
func CheckNoOverlap(y SchoolYear, others []SchoolYear) error {
	for _, o := range others {
		if o.ID != y.ID && (o.Period.Overlaps(y.Period) || o.Name == y.Name) {
			return ErrSchoolYearOverlap
		}
	}
	return nil
}

// checkVersion compares the caller's If-Match version with the stored one.
func (y SchoolYear) checkVersion(version int32) error {
	if version != y.Version {
		return ErrVersionMismatch
	}
	return nil
}

// Activate makes a planned year active when the unit has no active year
// (FR-003, BR-008). others are the unit's other years.
func (y SchoolYear) Activate(version int32, others []SchoolYear) (SchoolYear, error) {
	if err := y.checkVersion(version); err != nil {
		return SchoolYear{}, err
	}
	switch y.Status {
	case Closed:
		return SchoolYear{}, ErrSchoolYearClosed
	case Active:
		return SchoolYear{}, ErrActiveYearExists
	case Planned:
	}
	for _, o := range others {
		if o.ID != y.ID && o.Status == Active {
			return SchoolYear{}, ErrActiveYearExists
		}
	}
	y.Status = Active
	y.Version++
	return y, nil
}

// ChangeDates moves the year's start or end (FR-005); a nil day keeps the old
// one. The semesters must stay inside the new dates and the year must not
// overlap another (checked with CheckNoOverlap).
func (y SchoolYear) ChangeDates(version int32, start, end *Day) (SchoolYear, error) {
	if err := y.checkVersion(version); err != nil {
		return SchoolYear{}, err
	}
	if y.Status == Closed {
		return SchoolYear{}, ErrSchoolYearClosed
	}
	if start != nil {
		y.Period.Start = *start
	}
	if end != nil {
		y.Period.End = *end
	}
	if !y.Period.Start.Before(y.Period.End) {
		return SchoolYear{}, &FieldError{Location: "body.endsOn", Message: "Tanggal selesai harus setelah tanggal mulai"}
	}
	if err := y.checkSemesters(); err != nil {
		return SchoolYear{}, err
	}
	y.Version++
	return y, nil
}

// ChangeSemesterDates moves one semester's start or end inside the year
// (FR-005); a nil day keeps the old one. It returns the year with the changed
// semester and that semester's index.
func (y SchoolYear) ChangeSemesterDates(id value.ID, version int32, start, end *Day) (SchoolYear, int, error) {
	i := y.semesterIndex(id)
	if i < 0 {
		return SchoolYear{}, 0, ErrNotFound
	}
	if version != y.Semesters[i].Version {
		return SchoolYear{}, 0, ErrVersionMismatch
	}
	if y.Status == Closed {
		return SchoolYear{}, 0, ErrSchoolYearClosed
	}
	s := &y.Semesters[i]
	if start != nil {
		s.Period.Start = *start
	}
	if end != nil {
		s.Period.End = *end
	}
	if err := y.checkSemesters(); err != nil {
		return SchoolYear{}, 0, err
	}
	s.Version++
	return y, i, nil
}

func (y SchoolYear) semesterIndex(id value.ID) int {
	for i, s := range y.Semesters {
		if s.ID == id {
			return i
		}
	}
	return -1
}

// CurrentSemester returns the semester of the active year that contains day
// (FR-004). years are the unit's years.
func CurrentSemester(years []SchoolYear, day Day) (SchoolYear, Semester, error) {
	for _, y := range years {
		if y.Status != Active {
			continue
		}
		for _, s := range y.Semesters {
			if s.Period.Contains(day) {
				return y, s, nil
			}
		}
	}
	return SchoolYear{}, Semester{}, ErrNoCurrentSemester
}
