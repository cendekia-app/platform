package http

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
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
	Semester  value.ID     `json:"semesterId" format:"uuid" maxLength:"36"`
	Class     value.ID     `json:"classGroupId" format:"uuid" maxLength:"36"`
	ClassName string       `json:"classGroupName" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$"`
	Year      string       `json:"schoolYear" maxLength:"9" pattern:"^[0-9]{4}/[0-9]{4}$"`
	Number    int32        `json:"semesterNumber" minimum:"1" maximum:"2"`
	From      value.Date   `json:"from" format:"date" maxLength:"10"`
	Through   value.Date   `json:"through" format:"date" maxLength:"10"`
	Items     []PupilRecap `json:"items" maxItems:"500" nullable:"false"`
}

// UnitCoverage is how much of a month one unit recorded. It names no pupil and no absence.
type UnitCoverage struct {
	Unit     value.ID `json:"unitId" format:"uuid" maxLength:"36"`
	Name     string   `json:"unitName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Coverage string   `json:"coverage" enum:"released,suppressed,pending,unconfirmed,off" maxLength:"11"`
	Expected *int     `json:"expected,omitempty" minimum:"0" doc:"Pupil-days; with the three below, only when released."`
	Recorded *int     `json:"recorded,omitempty" minimum:"0"`
	Missing  *int     `json:"missing,omitempty" minimum:"0"`
	Held     *int     `json:"held,omitempty" minimum:"0"`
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
	foundationMonthInput struct {
		FoundationID value.ID `header:"X-Foundation-ID" required:"true" format:"uuid" maxLength:"36" doc:"Foundation whose permitted units are read."`
		Month        string   `query:"month" required:"true" pattern:"^[0-9]{4}-(0[1-9]|1[0-2])$" maxLength:"7" doc:"School month in Jakarta."`
	}
)

func (h Handler) recap(context.Context, *recapInput) (*Result[SemesterRecap], error) {
	return nil, errNoDatabase
}

func (h Handler) foundationMonth(context.Context, *foundationMonthInput) (*Result[FoundationMonth], error) {
	return nil, errNoDatabase
}

func (h Handler) semesterContracts(c app.Contracts) {
	app.Handle[recapInput, Result[SemesterRecap]](c, "unit", "attendance.semester_recap.read", huma.Operation{
		OperationID: "listAttendanceSemesterRecaps", Method: "GET", Path: "/semester-recaps", Summary: "Lihat rekap semester",
		Description: "Each pupil whose last class of the semester is this one, with the days of every class they were in. The read is audited. Problems: attendance-off, attendance-class-unknown, attendance-no-staff-record, attendance-semester-missing, attendance-source-unavailable.", Errors: []int{404, 409, 422},
	}, h.recap)
	app.Handle[foundationMonthInput, Result[FoundationMonth]](c, "foundation", "attendance.foundation_report.read", huma.Operation{
		OperationID: "listFoundationAttendanceMonthlyReports", Method: "GET", Path: "/foundation/monthly-reports", Summary: "Lihat kelengkapan presensi yayasan",
		Description: "Register coverage per unit for one month, without pupils or absences. Problems: attendance-month-closed, attendance-source-unavailable.", Errors: []int{422},
	}, h.foundationMonth)
}
