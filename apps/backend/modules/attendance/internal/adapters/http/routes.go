// Package http binds the daily class register to unit-scoped requests.
package http

import (
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/domain"
)

type Class struct {
	Arrived  *int32       `json:"arrived,omitempty" minimum:"0" maximum:"200" doc:"Pupils already at the gate."`
	ID       value.ID     `json:"id" format:"uuid" maxLength:"36"`
	Name     string       `json:"name" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$"`
	Register *ClassTotals `json:"register,omitempty" doc:"Totals of the accepted register; absent until the class is submitted."`
}
type ClassTotals struct {
	Submitted time.Time `json:"submittedAt" format:"date-time"`
	Corrected bool      `json:"corrected" doc:"True after at least one correction."`
	Present   int       `json:"hadir" minimum:"0" maximum:"200"`
	Sick      int       `json:"sakit" minimum:"0" maximum:"200"`
	Excused   int       `json:"izin" minimum:"0" maximum:"200"`
	Unexcused int       `json:"alpa" minimum:"0" maximum:"200"`
	Late      int       `json:"late" minimum:"0" maximum:"200" doc:"Included in hadir."`
}
type Classes struct {
	Items    []Class    `json:"items" maxItems:"500"`
	Today    value.Date `json:"today" format:"date" maxLength:"10"`
	Calendar string     `json:"calendar" enum:"open,closed,unconfirmed" maxLength:"11" doc:"Whether the day is a school day, or the principal has yet to confirm the calendar."`
}
type Pupil struct {
	Arrival *GateArrival `json:"arrival,omitempty"`
	ID      value.ID     `json:"id" format:"uuid" maxLength:"36"`
	Name    string       `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Leave   *PupilLeave  `json:"leave,omitempty" doc:"What a guardian said about this day. A suggestion; the mark the teacher sends counts."`
}
type Register struct {
	ID        value.ID      `json:"id" format:"uuid" maxLength:"36"`
	Version   int32         `json:"version" minimum:"1" maximum:"2147483647"`
	Marks     []domain.Mark `json:"marks" minItems:"1" maxItems:"200"`
	Submitted time.Time     `json:"submittedAt" format:"date-time"`
	Deadline  value.Date    `json:"correctThrough" format:"date" maxLength:"10"`
}
type DepartedPupil struct {
	ID   value.ID `json:"id" format:"uuid" maxLength:"36"`
	Name string   `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
}
type RegisterPreview struct {
	Semester value.ID   `json:"semesterId" format:"uuid" maxLength:"36"`
	Basis    string     `json:"basis" minLength:"64" maxLength:"64" pattern:"^[a-f0-9]{64}$"`
	Eligible bool       `json:"eligible"`
	Stale    bool       `json:"stale" doc:"The class or calendar changed after the accepted register; it needs review."`
	Editable bool       `json:"editable" doc:"The caller may submit or correct this register now."`
	Through  value.Date `json:"routineThrough" format:"date" maxLength:"10" doc:"Last day of routine entry or correction."`
	Pupils   []Pupil    `json:"pupils" maxItems:"200"`
	Accepted *Register  `json:"accepted,omitempty"`
	// SetAside, Voided and Pending serve the review of a held register and of a late correction.
	SetAside *Register          `json:"setAside,omitempty" doc:"The held or voided register, for review. Its marks count nowhere."`
	Departed []DepartedPupil    `json:"departed" maxItems:"200" nullable:"false" doc:"Pupils the set-aside register marks who are no longer in the class on that day."`
	Voided   bool               `json:"voided" doc:"The set-aside register was voided."`
	Pending  *CorrectionRequest `json:"pending,omitempty" doc:"The request that awaits a decision."`
}
type Submission struct {
	Class value.ID      `json:"classGroupId" format:"uuid" maxLength:"36"`
	Day   value.Date    `json:"day" format:"date" maxLength:"10"`
	Basis string        `json:"basis" minLength:"64" maxLength:"64" pattern:"^[a-f0-9]{64}$"`
	Marks []domain.Mark `json:"marks" minItems:"1" maxItems:"200"`
}
type Correction struct {
	Submission
	Reason string `json:"reason" maxLength:"21" enum:"entry_error,guardian_confirmation,reviewed_evidence"`
}
type MonthlyReport struct {
	From      value.Date `json:"from" format:"date" maxLength:"10"`
	Through   value.Date `json:"through" format:"date" maxLength:"10"`
	Expected  int        `json:"expected" minimum:"0" maximum:"6200"`
	Recorded  int        `json:"recorded" minimum:"0" maximum:"6200"`
	Present   int        `json:"hadir" minimum:"0" maximum:"6200"`
	Sick      int        `json:"sakit" minimum:"0" maximum:"6200"`
	Excused   int        `json:"izin" minimum:"0" maximum:"6200"`
	Unexcused int        `json:"alpa" minimum:"0" maximum:"6200"`
	Late      int        `json:"late" minimum:"0" maximum:"6200"`
	Missing   int        `json:"missing" minimum:"0" maximum:"6200"`
	Held      int        `json:"held" minimum:"0" maximum:"6200"`
}
type DayQuery struct {
	Day string `query:"day" format:"date" maxLength:"10" doc:"School date in Jakarta, default today."`
}
type previewInput struct {
	DayQuery
	ID value.ID `path:"classGroupId" format:"uuid" maxLength:"36" doc:"Class group ID."`
}
type reportInput struct {
	Class string `query:"classGroupId" required:"true" format:"uuid" maxLength:"36" doc:"Class group ID."`
	Month string `query:"month" required:"true" pattern:"^[0-9]{4}-(0[1-9]|1[0-2])$" maxLength:"7" doc:"School month in Jakarta."`
}
type Key struct {
	Key string `header:"Idempotency-Key" required:"true" minLength:"1" maxLength:"64" pattern:"^[A-Za-z0-9_-]+$" doc:"One key per submission, reused for retries."`
}
type submitInput struct {
	Key
	Body Submission
}
type correctInput struct {
	Key
	ID    value.ID `path:"registerId" format:"uuid" maxLength:"36" doc:"Accepted register ID."`
	Match string   `header:"If-Match" required:"true" pattern:"^\"[1-9][0-9]{0,9}\"$" maxLength:"12" doc:"Quoted revision number."`
	Body  Correction
}

// Resolve distinguishes an absent version from an invalid one.
func (in *correctInput) Resolve(_ huma.Context) []error {
	if in.Match == "" {
		return []error{huma.Error428PreconditionRequired("Versi data diperlukan")}
	}
	return nil
}

type Result[T any] struct {
	Cache string `header:"Cache-Control" pattern:"^private, no-store$" doc:"Private attendance data cannot be cached."`
	Body  T
}
type receipt struct {
	Cache  string `header:"Cache-Control" pattern:"^private, no-store$" doc:"Private attendance data cannot be cached."`
	Body   Register
	Replay string `header:"Idempotent-Replayed" enum:"true" doc:"True for an accepted retry."`
}

// Handler serves daily registers. It has no service until the module has a database.
type Handler struct {
	gate    *application.Gate
	pairing *server.RollingLimit
	scans   *server.RollingLimit
	service *application.Service
	family  *application.Family
	leave   *application.FamilyLeave
}

// NewHandler returns the module's handler.
func NewHandler(s *application.Service, f *application.Family, l *application.FamilyLeave, gate *application.Gate) Handler {
	return Handler{gate: gate, pairing: server.NewRollingLimit(15, time.Minute), scans: server.NewRollingLimit(240, time.Minute), service: s, family: f, leave: l}
}

// Routes describes the module's operations.
func (h Handler) Routes() app.Routes {
	return app.Routes{Module: "attendance", Title: "Cendekia Attendance API", Description: "Daily attendance records and corrections.", WriteConventions: true, Tags: []*huma.Tag{{Name: "attendance", Description: "Daily registers and class totals."}}, Contracts: h.contracts}
}

func (h Handler) contracts(c app.Contracts) {
	h.gateContracts(c)
	h.familyContracts(c)
	h.leaveContracts(c)
	h.reviewContracts(c)
	h.semesterContracts(c)
	app.Handle[DayQuery, Result[Classes]](c, "unit", "attendance.register.read", huma.Operation{
		OperationID: "listAttendanceClasses", Method: "GET", Path: "/classes", Summary: "List classes available on a school day",
		Description: "The classes the caller may open, each with the totals of its accepted register. Problems: attendance-off, attendance-day-closed, attendance-no-staff-record, attendance-semester-missing, attendance-source-unavailable.", Errors: []int{409, 422},
	}, h.classes)
	app.Handle[previewInput, Result[RegisterPreview]](c, "unit", "attendance.register.read", huma.Operation{
		OperationID: "getAttendanceRegisterPreview", Method: "GET", Path: "/class-groups/{classGroupId}/register-preview", Summary: "Prepare the daily class register",
		Description: "The dated class roster, and the accepted marks when the class was submitted. Problems: attendance-off, attendance-class-unknown, attendance-no-staff-record, attendance-semester-missing, attendance-calendar-unconfirmed, attendance-source-unavailable, attendance-day-closed, attendance-class-limit.", Errors: []int{404, 409, 422},
	}, h.preview)
	app.Handle[submitInput, receipt](c, "unit", "attendance.register.create", huma.Operation{
		OperationID: "createAttendanceRegister", Method: "POST", Path: "/registers", Summary: "Submit the daily class register",
		Description: "Records every pupil of the class at once. Problems: attendance-off, attendance-class-unknown, attendance-no-staff-record, attendance-semester-missing, attendance-calendar-unconfirmed, attendance-source-unavailable, attendance-day-closed, attendance-roster-mismatch, attendance-class-limit, attendance-basis-conflict, attendance-register-exists, attendance-correction-window, idempotency-key-reused.", DefaultStatus: 201,
		RequestBody: &huma.RequestBody{Description: "Complete class marks."}, Errors: []int{404, 409, 422},
	}, h.submit)
	app.Handle[correctInput, receipt](c, "unit", "attendance.correction.create", huma.Operation{
		OperationID: "createAttendanceCorrection", Method: "POST", Path: "/registers/{registerId}/corrections", Summary: "Correct a daily class register",
		Description: "Appends a full replacement and keeps the earlier revision. Problems: attendance-off, attendance-class-unknown, attendance-no-staff-record, attendance-semester-missing, attendance-calendar-unconfirmed, attendance-source-unavailable, attendance-day-closed, attendance-roster-mismatch, attendance-class-limit, attendance-basis-conflict, attendance-version-conflict, attendance-correction-window, idempotency-key-reused.", DefaultStatus: 201,
		RequestBody: &huma.RequestBody{Description: "Complete class marks."}, Errors: []int{404, 409, 422, 412, 428},
	}, h.correct)
	app.Handle[reportInput, Result[MonthlyReport]](c, "unit", "attendance.monthly_report.read", huma.Operation{
		OperationID: "listAttendanceMonthlyReports", Method: "GET", Path: "/monthly-reports", Summary: "Read monthly attendance totals for one class",
		Description: "Counts pupil-days. A day without a register is missing, never an absence. Problems: attendance-off, attendance-class-unknown, attendance-no-staff-record, attendance-semester-missing, attendance-calendar-unconfirmed, attendance-source-unavailable, attendance-month-closed.", Errors: []int{404, 409, 422},
	}, h.month)
}

func (Class) SchemaDescription() string           { return "One accessible class." }
func (ClassTotals) SchemaDescription() string     { return "Accepted totals of one class day." }
func (Classes) SchemaDescription() string         { return "Classes for the selected school day." }
func (Pupil) SchemaDescription() string           { return "A member of the dated class roster." }
func (DepartedPupil) SchemaDescription() string   { return "A pupil who left the class." }
func (Register) SchemaDescription() string        { return "An accepted revision." }
func (RegisterPreview) SchemaDescription() string { return "Dated class roster and accepted revision." }
func (Submission) SchemaDescription() string      { return "Complete marks for the dated roster." }
func (Correction) SchemaDescription() string      { return "A full replacement with a bounded reason." }
func (MonthlyReport) SchemaDescription() string {
	return "Daily attendance counts for one class and month."
}
