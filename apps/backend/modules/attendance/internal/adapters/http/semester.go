package http

import (
	"context"
	"errors"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/domain"
)

// DayTotals are the school days of one pupil in a period.
type DayTotals struct {
	Expected  int `json:"expected" minimum:"0" maximum:"366"`
	Recorded  int `json:"recorded" minimum:"0" maximum:"366"`
	Present   int `json:"hadir" minimum:"0" maximum:"366"`
	Sick      int `json:"sakit" minimum:"0" maximum:"366"`
	Excused   int `json:"izin" minimum:"0" maximum:"366"`
	Unexcused int `json:"alpa" minimum:"0" maximum:"366"`
	Late      int `json:"late" minimum:"0" maximum:"366" doc:"Included in hadir."`
	Missing   int `json:"missing" minimum:"0" maximum:"366"`
	Held      int `json:"held" minimum:"0" maximum:"366"`
}

// PupilRecap is one pupil's semester.
type PupilRecap struct {
	Student  value.ID `json:"studentId" format:"uuid" maxLength:"36"`
	Name     string   `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	NIS      string   `json:"nis,omitempty" maxLength:"30" pattern:"^[^\\x00-\\x1f]*$"`
	NISN     string   `json:"nisn,omitempty" maxLength:"10" pattern:"^[0-9]*$"`
	Complete bool     `json:"complete" doc:"No school day is missing or held, so the totals are official."`
	DayTotals
}

// SemesterRecap is the semester of one class.
type SemesterRecap struct {
	Semester    value.ID         `json:"semesterId" format:"uuid" maxLength:"36"`
	Class       value.ID         `json:"classGroupId" format:"uuid" maxLength:"36"`
	ClassName   string           `json:"classGroupName" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$"`
	Year        string           `json:"schoolYear" maxLength:"9" pattern:"^[0-9]{4}/[0-9]{4}$"`
	Number      int32            `json:"semesterNumber" minimum:"1" maximum:"2"`
	From        value.Date       `json:"from" format:"date" maxLength:"10"`
	Through     value.Date       `json:"through" format:"date" maxLength:"10"`
	Items       []PupilRecap     `json:"items" maxItems:"500" nullable:"false"`
	Unconfirmed []UnconfirmedDay `json:"unconfirmedDays,omitempty" maxItems:"366" doc:"Past marks for viewing only, excluded from verified totals and exports."`
}

type UnconfirmedDay struct {
	Day   value.Date       `json:"day" format:"date" maxLength:"10"`
	Marks []HistoricalMark `json:"marks" maxItems:"500" nullable:"false"`
}

type HistoricalMark struct {
	domain.Mark
	Name string `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
}

func (UnconfirmedDay) SchemaDescription() string {
	return "A recorded day whose calendar is unconfirmed."
}
func (HistoricalMark) SchemaDescription() string {
	return "A pupil's read-only mark, not a verified attendance count."
}

// RecapClass is a class whose recap the caller may read.
type RecapClass struct {
	ID   value.ID `json:"id" format:"uuid" maxLength:"36"`
	Name string   `json:"name" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$"`
}

// RecapClasses are the classes to pick a recap from.
type RecapClasses struct {
	Items []RecapClass `json:"items" maxItems:"500" nullable:"false"`
}

// UnitCoverage is how much of a month one unit recorded. It names no pupil and no absence.
type UnitCoverage struct {
	Unit     value.ID `json:"unitId" format:"uuid" maxLength:"36"`
	Name     string   `json:"unitName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Coverage string   `json:"coverage" enum:"released,suppressed,pending,unconfirmed,off" maxLength:"11"`
	Expected *int     `json:"expected,omitempty" minimum:"0" maximum:"10000000" doc:"Pupil-days; with the three below, only when released."`
	Recorded *int     `json:"recorded,omitempty" minimum:"0" maximum:"10000000"`
	Missing  *int     `json:"missing,omitempty" minimum:"0" maximum:"10000000"`
	Held     *int     `json:"held,omitempty" minimum:"0" maximum:"10000000"`
}

// FoundationMonth is one month of register coverage across a foundation's units.
type FoundationMonth struct {
	From       value.Date     `json:"from" format:"date" maxLength:"10"`
	Through    value.Date     `json:"through" format:"date" maxLength:"10"`
	ReleasedOn value.Date     `json:"releasedOn" format:"date" maxLength:"10" doc:"The first day the month's figures show."`
	Items      []UnitCoverage `json:"items" maxItems:"500" nullable:"false"`
}

func (DayTotals) SchemaDescription() string     { return "School days of one pupil." }
func (PupilRecap) SchemaDescription() string    { return "One pupil's semester totals." }
func (SemesterRecap) SchemaDescription() string { return "The pupils of one class over a semester." }
func (RecapClass) SchemaDescription() string    { return "A class with a semester recap." }
func (RecapClasses) SchemaDescription() string  { return "The classes the caller may read a recap of." }
func (UnitCoverage) SchemaDescription() string  { return "Register coverage of one unit." }
func (FoundationMonth) SchemaDescription() string {
	return "Register coverage of a foundation's units in one month."
}

type (
	recapInput struct {
		Semester value.ID `query:"semesterId" required:"true" format:"uuid" maxLength:"36" doc:"Semester ID."`
		Class    value.ID `query:"classGroupId" required:"true" format:"uuid" maxLength:"36" doc:"Class group ID."`
		Purpose  string   `query:"purpose" enum:"view,export" default:"view" maxLength:"6" doc:"Export is audited as a download."`
	}
	recapClassesInput struct {
		Semester value.ID `query:"semesterId" required:"true" format:"uuid" maxLength:"36" doc:"Semester ID."`
	}
	foundationMonthInput struct {
		FoundationID value.ID `header:"X-Foundation-ID" required:"true" format:"uuid" maxLength:"36" doc:"Foundation whose permitted units are read."`
		Month        string   `query:"month" required:"true" pattern:"^[0-9]{4}-(0[1-9]|1[0-2])$" maxLength:"7" doc:"School month in Jakarta."`
	}
)

func (h Handler) recap(ctx context.Context, in *recapInput) (*Result[SemesterRecap], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	r, err := h.service.Semester(ctx, in.Semester, in.Class, in.Purpose)
	if err != nil {
		return nil, problem(err)
	}
	body := SemesterRecap{
		Semester: r.Term.ID, Class: r.Class.ID, ClassName: r.Class.Name, Year: r.Term.Year, Number: r.Term.Number,
		From: r.Term.First, Through: r.Through, Items: make([]PupilRecap, len(r.Pupils)),
	}
	for i, p := range r.Pupils {
		body.Items[i] = PupilRecap{Student: p.ID, Name: p.Name, NIS: p.NIS, NISN: p.NISN, Complete: p.Complete(), DayTotals: dayTotals(p.Totals)}
	}
	for _, day := range r.Unconfirmed {
		row := UnconfirmedDay{Day: day.Day, Marks: make([]HistoricalMark, len(day.Marks))}
		for i, mark := range day.Marks {
			row.Marks[i] = HistoricalMark{Mark: mark, Name: r.Names[mark.Student]}
		}
		body.Unconfirmed = append(body.Unconfirmed, row)
	}
	out := private(body)
	return &out, nil
}

func (h Handler) recapClasses(ctx context.Context, in *recapClassesInput) (*Result[RecapClasses], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	_, _, groups, err := h.service.RecapClasses(ctx, in.Semester)
	if err != nil {
		return nil, problem(err)
	}
	body := RecapClasses{Items: make([]RecapClass, len(groups))}
	for i, g := range groups {
		body.Items[i] = RecapClass{ID: g.ID, Name: g.Name}
	}
	out := private(body)
	return &out, nil
}

func dayTotals(t domain.Totals) DayTotals {
	return DayTotals{
		Expected: t.Expected, Recorded: t.Recorded, Present: t.Present, Sick: t.Sick, Excused: t.Excused,
		Unexcused: t.Unexcused, Late: t.Late, Missing: t.Missing, Held: t.Held,
	}
}

func (h Handler) foundationMonth(ctx context.Context, in *foundationMonthInput) (*Result[FoundationMonth], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	first, err := month(in.Month)
	if err != nil {
		return nil, err
	}
	m, err := h.service.FoundationMonth(ctx, first)
	if errors.Is(err, domain.ErrClosed) {
		return nil, fault(422, "attendance-month-closed", "Bulan ini belum dimulai")
	}
	if err != nil {
		return nil, problem(err)
	}
	body := FoundationMonth{From: m.First, Through: m.Last, ReleasedOn: m.ReleasedOn, Items: make([]UnitCoverage, len(m.Units))}
	for i, u := range m.Units {
		row := UnitCoverage{Unit: u.ID, Name: u.Name, Coverage: u.Coverage}
		if u.Coverage == application.Released {
			t := u.Totals
			row.Expected, row.Recorded, row.Missing, row.Held = &t.Expected, &t.Recorded, &t.Missing, &t.Held
		}
		body.Items[i] = row
	}
	out := private(body)
	return &out, nil
}

func (h Handler) semesterContracts(c app.Contracts) {
	app.Handle[recapInput, Result[SemesterRecap]](c, "unit", "attendance.semester_recap.read", huma.Operation{
		OperationID: "listAttendanceSemesterRecaps", Method: "GET", Path: "/semester-recaps", Summary: "Lihat rekap semester",
		Description: "Each pupil whose last class of the semester is this one, with the days of every class they were in. The read is audited. Problems: attendance-off, attendance-class-unknown, attendance-no-staff-record, attendance-semester-missing, attendance-source-unavailable.", Errors: []int{404, 409, 422},
	}, h.recap)
	app.Handle[recapClassesInput, Result[RecapClasses]](c, "unit", "attendance.semester_recap.read", huma.Operation{
		OperationID: "listAttendanceRecapClasses", Method: "GET", Path: "/semester-recaps/classes", Summary: "Lihat rombel rekap semester",
		Description: "Names the classes whose recap the caller may read: every class of the school for a principal or an operator, their own for a homeroom teacher. Problems: attendance-off, attendance-class-unknown, attendance-no-staff-record, attendance-semester-missing, attendance-source-unavailable.", Errors: []int{404, 409, 422},
	}, h.recapClasses)
	app.Handle[foundationMonthInput, Result[FoundationMonth]](c, "foundation", "attendance.foundation_report.read", huma.Operation{
		OperationID: "listFoundationAttendanceMonthlyReports", Method: "GET", Path: "/foundation/monthly-reports", Summary: "Lihat kelengkapan presensi yayasan",
		Description: "Register coverage per unit for one month, without pupils or absences. Problems: attendance-month-closed, attendance-source-unavailable.", Errors: []int{422},
	}, h.foundationMonth)
}
