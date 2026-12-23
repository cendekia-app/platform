// Package http binds the daily class register to unit-scoped requests.
package http

import (
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/domain"
)

type Class struct {
	ID   value.ID `json:"id" format:"uuid" maxLength:"36"`
	Name string   `json:"name" maxLength:"50"`
}
type Classes struct {
	Items []Class    `json:"items" maxItems:"500"`
	Today value.Date `json:"today" format:"date" maxLength:"10"`
}
type Pupil struct {
	ID   value.ID `json:"id" format:"uuid" maxLength:"36"`
	Name string   `json:"name" maxLength:"200"`
}
type Register struct {
	ID        value.ID      `json:"id" format:"uuid" maxLength:"36"`
	Version   int32         `json:"version" minimum:"1" maximum:"2147483647"`
	Marks     []domain.Mark `json:"marks" minItems:"1" maxItems:"200"`
	Submitted time.Time     `json:"submittedAt" format:"date-time"`
	Deadline  value.Date    `json:"correctThrough" format:"date" maxLength:"10"`
}
type RegisterPreview struct {
	Semester value.ID  `json:"semesterId" format:"uuid" maxLength:"36"`
	Basis    string    `json:"basis" minLength:"64" maxLength:"64"`
	Eligible bool      `json:"eligible"`
	Stale    bool      `json:"stale"`
	Pupils   []Pupil   `json:"pupils" maxItems:"200"`
	Accepted *Register `json:"accepted,omitempty"`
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
	Expected  int        `json:"expected" minimum:"0"`
	Recorded  int        `json:"recorded" minimum:"0"`
	Present   int        `json:"hadir" minimum:"0"`
	Sick      int        `json:"sakit" minimum:"0"`
	Excused   int        `json:"izin" minimum:"0"`
	Unexcused int        `json:"alpa" minimum:"0"`
	Late      int        `json:"late" minimum:"0"`
	Missing   int        `json:"missing" minimum:"0"`
	Held      int        `json:"held" minimum:"0"`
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
type Result[T any] struct {
	Cache string `header:"Cache-Control" doc:"Private attendance data cannot be cached."`
	Body  T
}
type receipt struct {
	Result[Register]
	Replay string `header:"Idempotent-Replayed" doc:"True for an accepted retry."`
}

func Routes() app.Routes {
	return app.Routes{Module: "attendance", Title: "Cendekia Attendance API", Description: "Daily attendance records and corrections.", WriteConventions: true, Tags: []*huma.Tag{{Name: "attendance", Description: "Daily registers and class totals."}}, Contracts: contracts}
}
func contracts(c app.Contracts) {
	app.Stub[DayQuery, Result[Classes]](c, "unit", "attendance.register.read", huma.Operation{OperationID: "listAttendanceClasses", Method: "GET", Path: "/classes", Summary: "List classes available on a school day", Description: "List classes available on a school day within the selected unit."})
	app.Stub[previewInput, Result[RegisterPreview]](c, "unit", "attendance.register.read", huma.Operation{OperationID: "getAttendanceRegisterPreview", Method: "GET", Path: "/class-groups/{classGroupId}/register-preview", Summary: "Prepare the daily class register", Description: "Prepare the daily class register within the selected unit."})
	app.Stub[submitInput, receipt](c, "unit", "attendance.register.create", huma.Operation{OperationID: "createAttendanceRegister", Method: "POST", Path: "/registers", Summary: "Submit the daily class register", Description: "Submit the daily class register within the selected unit.", DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Complete class marks."}, Errors: []int{409, 412, 428}})
	app.Stub[correctInput, receipt](c, "unit", "attendance.correction.create", huma.Operation{OperationID: "createAttendanceCorrection", Method: "POST", Path: "/registers/{registerId}/corrections", Summary: "Correct a daily class register", Description: "Correct a daily class register within the selected unit.", DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "Complete class marks."}, Errors: []int{409, 412, 428}})
	app.Stub[reportInput, Result[MonthlyReport]](c, "unit", "attendance.monthly_report.read", huma.Operation{OperationID: "listAttendanceMonthlyReports", Method: "GET", Path: "/monthly-reports", Summary: "Read monthly attendance totals for one class", Description: "Read monthly attendance totals for one class within the selected unit."})
}
func (Class) SchemaDescription() string           { return "One accessible class." }
func (Classes) SchemaDescription() string         { return "Classes for the selected school day." }
func (Pupil) SchemaDescription() string           { return "A member of the dated class roster." }
func (Register) SchemaDescription() string        { return "An accepted revision." }
func (RegisterPreview) SchemaDescription() string { return "Dated class roster and accepted revision." }
func (Submission) SchemaDescription() string      { return "Complete marks for the dated roster." }
func (Correction) SchemaDescription() string      { return "A full replacement with a bounded reason." }
func (MonthlyReport) SchemaDescription() string {
	return "Daily attendance counts for one class and month."
}
