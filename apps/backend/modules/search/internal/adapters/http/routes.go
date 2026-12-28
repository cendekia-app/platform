// Package http binds staff requests to pupil history and follow-up.
package http

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/search/internal/application"
)

type result[T any] struct {
	Cache string `header:"Cache-Control" enum:"private, no-store" doc:"Pupil records cannot be cached."`
	Body  T
}

type TimelineChoice struct {
	ID   value.ID `json:"id" format:"uuid" maxLength:"36"`
	Name string   `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]+$"`
}

func (TimelineChoice) SchemaDescription() string { return "An allowed class or pupil." }

type TimelineChoices struct {
	Items []TimelineChoice `json:"items" maxItems:"500"`
}

func (TimelineChoices) SchemaDescription() string { return "Allowed selections." }

type TimelineEntry struct {
	Day     value.Date   `json:"day" format:"date" maxLength:"10"`
	Kind    string       `json:"kind" enum:"hadir,sakit,izin,alpa,late,score,due,award,incident,visit,letter" maxLength:"8"`
	Detail  string       `json:"detail,omitempty" maxLength:"512" pattern:"^[^\\x00-\\x1f]+$"`
	Balance value.Rupiah `json:"balance,omitempty" format:"int64" minimum:"1" maximum:"9007199254740991"`
}

func (TimelineEntry) SchemaDescription() string { return "One fact, without a private narrative." }

type StudentTimeline struct {
	Items []TimelineEntry `json:"items" maxItems:"10000"`
}

func (StudentTimeline) SchemaDescription() string { return "Records this staff member may read." }

type RuleSetting struct {
	Days    int32 `json:"days" minimum:"1" maximum:"7"`
	Enabled bool  `json:"enabled"`
	Version int32 `json:"version" minimum:"0" maximum:"2147483647"`
}

func (RuleSetting) SchemaDescription() string {
	return "A school-selected threshold and current version."
}

type AttendanceRule struct {
	Kind    string `json:"kind" enum:"alpa,late" maxLength:"4"`
	Days    int32  `json:"days" minimum:"0" maximum:"7"`
	Enabled bool   `json:"enabled"`
	Version int32  `json:"version" minimum:"0" maximum:"2147483647"`
}

func (AttendanceRule) SchemaDescription() string { return "One weekly rule, unset at version zero." }

type FollowUpTask struct {
	ID        value.ID   `json:"id" format:"uuid" maxLength:"36"`
	StudentID value.ID   `json:"studentId" format:"uuid" maxLength:"36"`
	ClassID   value.ID   `json:"classId" format:"uuid" maxLength:"36"`
	ClassName string     `json:"className,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]+$"`
	Name      string     `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]+$"`
	Week      value.Date `json:"week" format:"date" maxLength:"10"`
	Day       value.Date `json:"day" format:"date" maxLength:"10"`
	Kind      string     `json:"kind" enum:"alpa,late" maxLength:"4"`
	Days      int32      `json:"days" minimum:"1" maximum:"7"`
	Observed  int32      `json:"observed" minimum:"1" maximum:"7"`
	Done      bool       `json:"done"`
}

func (FollowUpTask) SchemaDescription() string {
	return "A homeroom task and the weekly count that caused it."
}

type FollowUps struct {
	Items []FollowUpTask `json:"items" maxItems:"50000"`
}

func (FollowUps) SchemaDescription() string { return "Open work in the current classes." }

type AttendanceRules struct {
	Rules []AttendanceRule `json:"rules" maxItems:"2"`
	Log   []FollowUpTask   `json:"log" maxItems:"50000"`
}

func (AttendanceRules) SchemaDescription() string {
	return "Weekly rules and the last thirty days of work."
}

type RulePreview struct {
	Count int32 `json:"count" minimum:"0" maximum:"2147483647"`
}

func (RulePreview) SchemaDescription() string { return "Tasks that would have been created." }

type FollowUpResult struct {
	Done bool `json:"done"`
}

func (FollowUpResult) SchemaDescription() string { return "Completion status." }

type classPath struct {
	ID value.ID `path:"classId" format:"uuid" maxLength:"36" doc:"Current class."`
}
type studentPath struct {
	ID value.ID `path:"studentId" format:"uuid" maxLength:"36" doc:"Current pupil."`
}
type taskPath struct {
	ID value.ID `path:"taskId" format:"uuid" maxLength:"36" doc:"Assigned task."`
}
type previewInput struct {
	Kind string `path:"kind" enum:"alpa,late" maxLength:"4" doc:"Attendance condition."`
	Days int32  `query:"days" required:"true" minimum:"1" maximum:"7" doc:"Proposed number of days."`
}
type ruleInput struct {
	Kind string `path:"kind" enum:"alpa,late" maxLength:"4" doc:"Attendance condition."`
	Body RuleSetting
}

type handler struct{ service *a.Service }

func Routes(service *a.Service) app.Routes {
	h := handler{service}
	return app.Routes{Module: "search", Title: "Cendekia Search API", Description: "Pupil records and attendance follow-up.", WriteConventions: true, Tags: []*huma.Tag{{Name: "search", Description: "Pupil history and internal tasks."}}, Contracts: h.contracts}
}

func (h handler) contracts(c app.Contracts) {
	app.Handle[struct{}, result[TimelineChoices]](c, "unit", "search.timeline.read", huma.Operation{OperationID: "listTimelineClasses", Method: "GET", Path: "/timeline", Summary: "Lihat kelas untuk catatan murid", Description: "Current classes available to the staff member. Problems: history-denied, history-missing."}, h.listTimelineClasses)
	app.Handle[classPath, result[TimelineChoices]](c, "unit", "search.timeline.read", huma.Operation{OperationID: "listTimelinePupils", Method: "GET", Path: "/timeline/classes/{classId}", Summary: "Pilih murid", Description: "Current pupils in an allowed class. Problems: history-denied, history-missing."}, h.listTimelinePupils)
	app.Handle[studentPath, result[StudentTimeline]](c, "unit", "search.timeline.read", huma.Operation{OperationID: "getStudentTimeline", Method: "GET", Path: "/timeline/students/{studentId}", Summary: "Baca catatan murid", Description: "Audit the read and combine only permitted records. Problems: history-denied, history-missing."}, h.getStudentTimeline)
	app.Handle[struct{}, result[AttendanceRules]](c, "unit", "search.automation.manage", huma.Operation{OperationID: "getAttendanceRules", Method: "GET", Path: "/rules", Summary: "Lihat aturan kehadiran", Description: "Read current settings and recent tasks. Problems: history-denied, history-missing."}, h.getAttendanceRules)
	app.Handle[previewInput, result[RulePreview]](c, "unit", "search.automation.manage", huma.Operation{OperationID: "previewAttendanceRule", Method: "GET", Path: "/rules/{kind}/preview", Summary: "Perkirakan jumlah tugas", Description: "Count first crossings over thirty days. Problems: history-denied, history-missing."}, h.previewAttendanceRule)
	app.Handle[ruleInput, result[AttendanceRule]](c, "unit", "search.automation.manage", huma.Operation{OperationID: "updateAttendanceRule", Method: "PUT", Path: "/rules/{kind}", Summary: "Simpan aturan kehadiran", Description: "Update one weekly rule with its current version. Problems: history-denied, history-missing, rule-changed, rule-invalid.", Errors: []int{409}, RequestBody: &huma.RequestBody{Description: "Threshold, state and current version."}}, h.updateAttendanceRule)
	app.Handle[struct{}, result[FollowUps]](c, "unit", "search.follow_up.manage", huma.Operation{OperationID: "listFollowUps", Method: "GET", Path: "/follow-ups", Summary: "Lihat tugas wali kelas", Description: "Open work in classes led today. Problems: history-denied, history-missing."}, h.listFollowUps)
	app.Handle[taskPath, result[FollowUpResult]](c, "unit", "search.follow_up.manage", huma.Operation{OperationID: "finishFollowUp", Method: "PUT", Path: "/follow-ups/{taskId}", Summary: "Tandai tugas selesai", Description: "Mark follow-up as done in an allowed class. Problems: history-denied, history-missing."}, h.finishFollowUp)
}
