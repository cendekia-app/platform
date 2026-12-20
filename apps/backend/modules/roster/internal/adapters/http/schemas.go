package http

import (
	"strconv"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type SemesterInput struct {
	Number   int32      `json:"number" format:"int32" minimum:"1" maximum:"2" enum:"1,2"`
	StartsOn value.Date `json:"startsOn" format:"date" maxLength:"10"`
	EndsOn   value.Date `json:"endsOn" format:"date" maxLength:"10"`
}

func (SemesterInput) SchemaDescription() string { return "One semester of a school year." }

type CreateSchoolYearRequest struct {
	Name      string          `json:"name" maxLength:"9" pattern:"^[0-9]{4}/[0-9]{4}$" example:"2026/2027"`
	StartsOn  value.Date      `json:"startsOn" format:"date" maxLength:"10"`
	EndsOn    value.Date      `json:"endsOn" format:"date" maxLength:"10"`
	Semesters []SemesterInput `json:"semesters" minItems:"2" maxItems:"2"`
}

func (CreateSchoolYearRequest) SchemaDescription() string {
	return "A school year with both semesters inside its dates. The name spans two consecutive years, such as 2026/2027."
}

// TransformSchema publishes that the two semesters are numbered 1 and 2:
// exactly one of the two items is semester 1, so the other is semester 2.
func (*CreateSchoolYearRequest) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	semesters := s.Properties["semesters"]
	if semesters.Extensions == nil {
		semesters.Extensions = map[string]any{}
	}
	// The items are SemesterInput already; the branch lists the same three
	// properties so it stays closed like every request object.
	semesters.Extensions["contains"] = map[string]any{
		"type": "object", "required": []string{"number"}, "additionalProperties": false,
		"properties": map[string]any{"number": map[string]any{"const": 1}, "startsOn": map[string]any{}, "endsOn": map[string]any{}},
	}
	semesters.Extensions["maxContains"] = 1
	return s
}

// Resolve checks what the schema cannot carry to the decoder: consecutive
// years and one semester of each number.
func (r *CreateSchoolYearRequest) Resolve(_ huma.Context, path *huma.PathBuffer) []error {
	var errs []error
	if first, second, ok := strings.Cut(r.Name, "/"); ok {
		a, errA := strconv.Atoi(first)
		b, errB := strconv.Atoi(second)
		if errA == nil && errB == nil && b != a+1 {
			errs = append(errs, &huma.ErrorDetail{Location: path.With("name"), Message: "Tahun ajaran harus dua tahun berurutan, misalnya 2026/2027", Value: r.Name})
		}
	}
	if len(r.Semesters) == 2 && r.Semesters[0].Number == r.Semesters[1].Number {
		errs = append(errs, &huma.ErrorDetail{Location: path.With("semesters"), Message: "Isi semester 1 dan semester 2"})
	}
	return errs
}

type UpdateSchoolYearRequest struct {
	StartsOn server.PatchValue[value.Date] `json:"startsOn,omitzero" format:"date" maxLength:"10"`
	EndsOn   server.PatchValue[value.Date] `json:"endsOn,omitzero" format:"date" maxLength:"10"`
}

func (UpdateSchoolYearRequest) SchemaDescription() string {
	return "New dates. Every placement must stay inside them."
}

func (*UpdateSchoolYearRequest) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	return atLeastOne(s)
}

type Semester struct {
	SemesterInput
	ID           value.ID `json:"id" format:"uuid" maxLength:"36"`
	SchoolYearID value.ID `json:"schoolYearId" format:"uuid" maxLength:"36"`
	Version      int32    `json:"version" format:"int32" minimum:"1" maximum:"2147483647"`
}

func (Semester) SchemaDescription() string { return "A semester and the school year it belongs to." }

type SemesterPage struct {
	Items      []Semester `json:"items" maxItems:"200"`
	NextCursor *string    `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[^\\x00-\\x1f]*$"`
}

func (SemesterPage) SchemaDescription() string { return "Semesters ordered by start date and ID." }

type UpdateSemesterRequest struct {
	StartsOn server.PatchValue[value.Date] `json:"startsOn,omitzero" format:"date" maxLength:"10"`
	EndsOn   server.PatchValue[value.Date] `json:"endsOn,omitzero" format:"date" maxLength:"10"`
}

func (UpdateSemesterRequest) SchemaDescription() string {
	return "New dates inside the school year. Every placement must stay inside them."
}

func (*UpdateSemesterRequest) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	return atLeastOne(s)
}

type SchoolYear struct {
	ID        value.ID   `json:"id" format:"uuid" maxLength:"36"`
	Name      string     `json:"name" maxLength:"9" pattern:"^[0-9]{4}/[0-9]{4}$"`
	StartsOn  value.Date `json:"startsOn" format:"date" maxLength:"10"`
	EndsOn    value.Date `json:"endsOn" format:"date" maxLength:"10"`
	Status    string     `json:"status" enum:"planned,active,closed"`
	Semesters []Semester `json:"semesters" maxItems:"2"`
	Version   int32      `json:"version" format:"int32" minimum:"1" maximum:"2147483647"`
}

func (SchoolYear) SchemaDescription() string { return "A school year with its semesters." }

type SchoolYearPage struct {
	Items      []SchoolYear `json:"items" maxItems:"200"`
	NextCursor *string      `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[^\\x00-\\x1f]*$"`
}

func (SchoolYearPage) SchemaDescription() string {
	return "School years, newest start date first, then ID."
}

type CreateGradeLevelRequest struct {
	Code     string `json:"code" maxLength:"20" pattern:"^[a-z0-9_]{1,20}$"`
	Name     string `json:"name" minLength:"1" maxLength:"50" pattern:"^[^\\x00-\\x1f\\x7f]+$"`
	Position int32  `json:"position" format:"int32" minimum:"1" maximum:"99"`
}

func (CreateGradeLevelRequest) SchemaDescription() string { return "A grade level of the unit." }

type UpdateGradeLevelRequest struct {
	Name     server.PatchValue[string] `json:"name,omitzero" minLength:"1" maxLength:"50" pattern:"^[^\\x00-\\x1f\\x7f]+$"`
	Position server.PatchValue[int32]  `json:"position,omitzero" format:"int32" minimum:"1" maximum:"99"`
}

func (UpdateGradeLevelRequest) SchemaDescription() string {
	return "A new name or order for the grade level."
}

func (*UpdateGradeLevelRequest) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	return atLeastOne(s)
}

type GradeLevel struct {
	CreateGradeLevelRequest
	ID       value.ID `json:"id" format:"uuid" maxLength:"36"`
	Archived bool     `json:"archived"`
	Version  int32    `json:"version" format:"int32" minimum:"1" maximum:"2147483647"`
}

func (GradeLevel) SchemaDescription() string { return "A grade level and whether it is archived." }

type GradeLevelPage struct {
	Items      []GradeLevel `json:"items" maxItems:"200"`
	NextCursor *string      `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[^\\x00-\\x1f]*$"`
}

func (GradeLevelPage) SchemaDescription() string { return "Grade levels ordered by position and ID." }

type CreateClassGroupRequest struct {
	SchoolYearID    value.ID                 `json:"schoolYearId" format:"uuid" maxLength:"36"`
	GradeLevelID    value.ID                 `json:"gradeLevelId" format:"uuid" maxLength:"36"`
	Name            string                   `json:"name" minLength:"1" maxLength:"50" pattern:"^[^\\x00-\\x1f\\x7f]+$" example:"7A"`
	HomeroomStaffID value.ID                 `json:"homeroomStaffId" format:"uuid" maxLength:"36"`
	Capacity        server.PatchValue[int32] `json:"capacity,omitzero" format:"int32" minimum:"1" maximum:"100"`
}

func (CreateClassGroupRequest) SchemaDescription() string {
	return "A class group (rombel) of a school year with its homeroom teacher."
}

// UpdateClassGroupRequest changes a class group. A null capacity clears it.
type UpdateClassGroupRequest struct {
	Name         server.PatchValue[string]   `json:"name,omitzero" minLength:"1" maxLength:"50" pattern:"^[^\\x00-\\x1f\\x7f]+$"`
	GradeLevelID server.PatchValue[value.ID] `json:"gradeLevelId,omitzero" format:"uuid" maxLength:"36"`
	Capacity     server.Clearable[int32]     `json:"capacity,omitzero" format:"int32" minimum:"1" maximum:"100"`
}

func (UpdateClassGroupRequest) SchemaDescription() string {
	return "Changes to a class group. The homeroom teacher changes through its own operation."
}

func (*UpdateClassGroupRequest) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	return atLeastOne(s)
}

type ClassGroup struct {
	ID                value.ID  `json:"id" format:"uuid" maxLength:"36"`
	SchoolYearID      value.ID  `json:"schoolYearId" format:"uuid" maxLength:"36"`
	GradeLevelID      value.ID  `json:"gradeLevelId" format:"uuid" maxLength:"36"`
	Name              string    `json:"name" maxLength:"50" pattern:"^[^\\x00-\\x1f\\x7f]+$"`
	Capacity          *int32    `json:"capacity,omitempty" format:"int32" minimum:"1" maximum:"100" nullable:"false"`
	HomeroomStaffID   *value.ID `json:"homeroomStaffId,omitempty" format:"uuid" maxLength:"36" nullable:"false" doc:"Absent when none today."`
	HomeroomStaffName *string   `json:"homeroomStaffName,omitempty" maxLength:"150" pattern:"^[^\\x00-\\x1f\\x7f]+$" nullable:"false"`
	EnrolledCount     int32     `json:"enrolledCount" format:"int32" minimum:"0" maximum:"2147483647" doc:"Placed today."`
	Archived          bool      `json:"archived"`
	Version           int32     `json:"version" format:"int32" minimum:"1" maximum:"2147483647"`
}

func (ClassGroup) SchemaDescription() string { return "A class group with today's homeroom teacher." }

type ClassGroupPage struct {
	Items      []ClassGroup `json:"items" maxItems:"200"`
	NextCursor *string      `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[^\\x00-\\x1f]*$"`
}

func (ClassGroupPage) SchemaDescription() string {
	return "Class groups ordered by grade position, normalized name and ID."
}

type AssignHomeroomRequest struct {
	StaffID       value.ID   `json:"staffId" format:"uuid" maxLength:"36"`
	EffectiveFrom value.Date `json:"effectiveFrom" format:"date" maxLength:"10"`
}

func (AssignHomeroomRequest) SchemaDescription() string {
	return "A homeroom teacher from a date after the latest assignment."
}

type HomeroomAssignment struct {
	ID            value.ID   `json:"id" format:"uuid" maxLength:"36"`
	ClassGroupID  value.ID   `json:"classGroupId" format:"uuid" maxLength:"36"`
	StaffID       *value.ID  `json:"staffId,omitempty" format:"uuid" maxLength:"36" nullable:"false" doc:"Absent when cleared."`
	StaffName     *string    `json:"staffName,omitempty" maxLength:"150" pattern:"^[^\\x00-\\x1f\\x7f]+$" nullable:"false"`
	EffectiveFrom value.Date `json:"effectiveFrom" format:"date" maxLength:"10"`
	Reason        string     `json:"reason" enum:"assigned,staff_left"`
	CreatedAt     time.Time  `json:"createdAt" format:"date-time"`
}

func (HomeroomAssignment) SchemaDescription() string {
	return "One entry of a class group's homeroom history."
}

type HomeroomAssignmentPage struct {
	Items      []HomeroomAssignment `json:"items" maxItems:"200"`
	NextCursor *string              `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[^\\x00-\\x1f]*$"`
}

func (HomeroomAssignmentPage) SchemaDescription() string {
	return "Homeroom history, newest effective date first, then newest entry, then ID."
}

type EnrolStudentRequest struct {
	StudentID     value.ID   `json:"studentId" format:"uuid" maxLength:"36"`
	SemesterID    value.ID   `json:"semesterId" format:"uuid" maxLength:"36"`
	ClassGroupID  value.ID   `json:"classGroupId" format:"uuid" maxLength:"36"`
	EffectiveFrom value.Date `json:"effectiveFrom" format:"date" maxLength:"10"`
}

func (EnrolStudentRequest) SchemaDescription() string {
	return "Places an active student in one class group for a semester."
}

type MoveEnrolmentRequest struct {
	ClassGroupID  value.ID   `json:"classGroupId" format:"uuid" maxLength:"36"`
	EffectiveFrom value.Date `json:"effectiveFrom" format:"date" maxLength:"10"`
}

func (MoveEnrolmentRequest) SchemaDescription() string {
	return "Moves the student to another class group of the same year, keeping history."
}

type CancelEnrolmentRequest struct {
	Note string `json:"note" minLength:"3" maxLength:"200" pattern:"^[^\\x00-\\x1f\\x7f]+$"`
}

func (CancelEnrolmentRequest) SchemaDescription() string {
	return "Why the enrolment was entered in error."
}

type EnrolmentEndReason string

func (EnrolmentEndReason) Schema(huma.Registry) *huma.Schema {
	return &huma.Schema{Type: "string", Enum: []any{"transferred_out", "graduated", "withdrawn", "entered_in_error"}}
}

type StudentStatus string

func (StudentStatus) Schema(huma.Registry) *huma.Schema {
	return &huma.Schema{Type: "string", Enum: []any{"active", "transferred_out", "graduated", "withdrawn"}}
}

type Enrolment struct {
	ID            value.ID            `json:"id" format:"uuid" maxLength:"36"`
	StudentID     value.ID            `json:"studentId" format:"uuid" maxLength:"36"`
	SemesterID    value.ID            `json:"semesterId" format:"uuid" maxLength:"36"`
	ClassGroupID  value.ID            `json:"classGroupId" format:"uuid" maxLength:"36" doc:"Current, or last when ended."`
	EffectiveFrom value.Date          `json:"effectiveFrom" format:"date" maxLength:"10"`
	Status        string              `json:"status" enum:"active,ended"`
	EndedOn       *string             `json:"endedOn,omitempty" format:"date" maxLength:"10" nullable:"false"`
	EndReason     *EnrolmentEndReason `json:"endReason,omitempty" nullable:"false"`
	StudentName   string              `json:"studentName" minLength:"1" maxLength:"150" pattern:"^[^\\x00-\\x1f\\x7f]+$"`
	StudentNIS    *string             `json:"studentNis,omitempty" minLength:"1" maxLength:"20" pattern:"^[0-9A-Za-z./-]+$" nullable:"false"`
	StudentNISN   *string             `json:"studentNisn,omitempty" maxLength:"10" pattern:"^[0-9]{10}$" nullable:"false"`
	StudentStatus StudentStatus       `json:"studentStatus"`
	Version       int32               `json:"version" format:"int32" minimum:"1" maximum:"2147483647"`
}

func (Enrolment) SchemaDescription() string { return "A student's placement for a semester." }

type MovedEnrolment struct {
	Enrolment
	Planned *MoveEnrolmentRequest `json:"planned,omitempty" nullable:"false" doc:"The requested placement when it has not yet taken effect."`
}

func (MovedEnrolment) SchemaDescription() string {
	return "The current enrolment and any newly scheduled move."
}

type EnrolmentPage struct {
	Items      []Enrolment `json:"items" maxItems:"200"`
	NextCursor *string     `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[^\\x00-\\x1f]*$"`
}

func (EnrolmentPage) SchemaDescription() string {
	return "Enrolments ordered by normalized student name and ID."
}

type ClassPlacement struct {
	EnrolmentID    value.ID            `json:"enrolmentId" format:"uuid" maxLength:"36"`
	SchoolYearName string              `json:"schoolYearName" maxLength:"9" pattern:"^[0-9]{4}/[0-9]{4}$"`
	SemesterNumber int32               `json:"semesterNumber" format:"int32" minimum:"1" maximum:"2" enum:"1,2"`
	ClassGroupID   value.ID            `json:"classGroupId" format:"uuid" maxLength:"36"`
	ClassGroupName string              `json:"classGroupName" maxLength:"50" pattern:"^[^\\x00-\\x1f\\x7f]+$"`
	EffectiveFrom  value.Date          `json:"effectiveFrom" format:"date" maxLength:"10"`
	EffectiveTo    *string             `json:"effectiveTo,omitempty" format:"date" maxLength:"10" nullable:"false" doc:"Absent while current."`
	EndReason      *EnrolmentEndReason `json:"endReason,omitempty" nullable:"false"`
}

func (ClassPlacement) SchemaDescription() string { return "One class a student was in, and when." }

type ClassPlacementPage struct {
	Items      []ClassPlacement `json:"items" maxItems:"200"`
	NextCursor *string          `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[^\\x00-\\x1f]*$"`
}

func (ClassPlacementPage) SchemaDescription() string {
	return "A student's class history, newest effective date first, then ID."
}
