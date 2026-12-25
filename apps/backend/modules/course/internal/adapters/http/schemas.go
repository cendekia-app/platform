package http

import (
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type CourseMaterial struct {
	ID   value.ID `json:"id" format:"uuid" maxLength:"36"`
	Name string   `json:"name" minLength:"1" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$"`
}

type CourseMaterialForm struct {
	ID   *value.ID `json:"id,omitempty" format:"uuid" maxLength:"36" nullable:"false" doc:"Absent for a new material."`
	Name string    `json:"name" minLength:"1" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$"`
}

type CourseRules struct {
	Name  string `json:"name" minLength:"1" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$"`
	Kind  string `json:"kind" enum:"skill,tutoring,life_skill,paket_a,paket_b,paket_c"`
	Pass  int32  `json:"pass" minimum:"0" maximum:"100" doc:"The lowest score that passes a material."`
	Share int32  `json:"share" minimum:"0" maximum:"100" doc:"The lowest percentage of sessions a learner attends."`
	// Credits is only for Paket A, B and C.
	Credits *int32 `json:"credits,omitempty" minimum:"1" maximum:"999" nullable:"false" doc:"The load in credits (SKK), as the school's curriculum has it. Only for Paket A, B and C."`
}

type CourseProgrammeForm struct {
	CourseRules
	Archived  bool                 `json:"archived" doc:"Opens no new group."`
	Materials []CourseMaterialForm `json:"materials" minItems:"1" maxItems:"30" nullable:"false" doc:"A material that is left out loses its place on new certificates."`
}

type CourseProgramme struct {
	ID value.ID `json:"id" format:"uuid" maxLength:"36"`
	CourseRules
	Archived  bool             `json:"archived"`
	Materials []CourseMaterial `json:"materials" minItems:"1" maxItems:"30" nullable:"false"`
	Version   int32            `json:"version" minimum:"1" maximum:"2147483647"`
}

type CourseAccreditationForm struct {
	Number string     `json:"number" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Until  value.Date `json:"until" format:"date" maxLength:"10" doc:"The last day it is valid."`
}

type CourseAccreditation struct {
	CourseAccreditationForm
	Version int32 `json:"version" minimum:"1" maximum:"2147483647"`
}

type CourseProgrammes struct {
	Items         []CourseProgramme    `json:"items" maxItems:"1000" nullable:"false" doc:"Archived ones last."`
	Accreditation *CourseAccreditation `json:"accreditation,omitempty" nullable:"false" doc:"Absent until the principal records one."`
}

type CourseCohortDays struct {
	Name   string      `json:"name" minLength:"1" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$"`
	Starts value.Date  `json:"starts" format:"date" maxLength:"10"`
	Ends   *value.Date `json:"ends,omitempty" format:"date" maxLength:"10" nullable:"false" doc:"The last day. Absent for a group that keeps running."`
	Places *int32      `json:"places,omitempty" minimum:"1" maximum:"500" nullable:"false" doc:"Absent without a limit."`
}

type CourseCohortForm struct {
	ProgrammeID value.ID `json:"programmeId" format:"uuid" maxLength:"36"`
	CourseCohortDays
}

type CourseCohortChange struct{ CourseCohortDays }

type CourseCohortRef struct {
	ID value.ID `json:"id" format:"uuid" maxLength:"36"`
}

type CourseCohort struct {
	ID          value.ID `json:"id" format:"uuid" maxLength:"36"`
	ProgrammeID value.ID `json:"programmeId" format:"uuid" maxLength:"36"`
	CourseCohortDays
	Version int32 `json:"version" minimum:"1" maximum:"2147483647"`
}

type CourseCohortRow struct {
	CourseCohort
	Learners int32       `json:"learners" minimum:"0" maximum:"500" doc:"In the group now."`
	Next     *value.Date `json:"next,omitempty" format:"date" maxLength:"10" nullable:"false" doc:"Day of the next session."`
}

type CourseCohorts struct {
	Items []CourseCohortRow `json:"items" maxItems:"10000" nullable:"false" doc:"Groups that ended come last."`
	Today value.Date        `json:"today" format:"date" maxLength:"10"`
}

type CourseLearnerForm struct {
	StudentID value.ID   `json:"studentId" format:"uuid" maxLength:"36"`
	Joined    value.Date `json:"joined" format:"date" maxLength:"10" doc:"The first day in the group."`
}

type CourseLearnerRef struct {
	ID value.ID `json:"id" format:"uuid" maxLength:"36"`
}

type CourseLeaveForm struct {
	Left   value.Date `json:"left" format:"date" maxLength:"10" doc:"The first day the learner is no longer in the group."`
	Reason string     `json:"reason" minLength:"1" maxLength:"300" pattern:"^[^\\x00]*$"`
}

type CourseReasonForm struct {
	Reason string `json:"reason" minLength:"1" maxLength:"300" pattern:"^[^\\x00]*$"`
}

type CourseProgress struct {
	Held     int32       `json:"held" minimum:"0" maximum:"100000" doc:"Sessions with attendance while the learner was in the group."`
	Attended int32       `json:"attended" minimum:"0" maximum:"100000"`
	Load     *CourseLoad `json:"load,omitempty" nullable:"false" doc:"Only for Paket A, B and C."`
}

type CourseLoad struct {
	HourTenths   int32  `json:"hourTenths" minimum:"0" maximum:"1073741824" doc:"Tenths of a lesson hour face to face. A tutorial counts half and independent study a third."`
	CreditTenths int32  `json:"creditTenths" minimum:"0" maximum:"1073741824" doc:"Tenths of a credit (SKK): 36 lesson hours make one."`
	Credits      *int32 `json:"credits,omitempty" minimum:"1" maximum:"999" nullable:"false" doc:"The load of the programme."`
}

type CourseScore struct {
	MaterialID value.ID `json:"materialId" format:"uuid" maxLength:"36"`
	Score      int32    `json:"score" minimum:"0" maximum:"100"`
}

type CourseScoreForm struct {
	MaterialID value.ID `json:"materialId" format:"uuid" maxLength:"36"`
	Score      *int32   `json:"score,omitempty" minimum:"0" maximum:"100" nullable:"false" doc:"Absent to remove it."`
}

type CourseScoresForm struct {
	Items []CourseScoreForm `json:"items" minItems:"1" maxItems:"30" nullable:"false" doc:"A material that is left out keeps its score."`
}

type CourseMaterialScore struct {
	Name  string `json:"name" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$"`
	Score int32  `json:"score" minimum:"0" maximum:"100"`
}

// CourseCertificate says what it said on the day of issue.
type CourseCertificate struct {
	ID              value.ID              `json:"id" format:"uuid" maxLength:"36"`
	Number          string                `json:"number" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Kind            string                `json:"kind" enum:"competency,completion" doc:"competency is a Sertifikat kompetensi kursus."`
	IssuedOn        value.Date            `json:"issuedOn" format:"date" maxLength:"10"`
	School          string                `json:"school" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	SchoolNumber    string                `json:"schoolNumber" maxLength:"20" pattern:"^[^\\x00-\\x1f]*$"`
	Address         string                `json:"address" maxLength:"1000" pattern:"^[^\\x00-\\x1f]*$"`
	SignedAt        string                `json:"signedAt" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"The town of the signature."`
	Principal       string                `json:"principal" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	PrincipalNumber string                `json:"principalNumber" maxLength:"60" pattern:"^[^\\x00-\\x1f]*$"`
	Accreditation   string                `json:"accreditation" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"Empty for a completion."`
	Learner         string                `json:"learner" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	BirthPlace      string                `json:"birthPlace" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	BornOn          *value.Date           `json:"bornOn,omitempty" format:"date" maxLength:"10" nullable:"false"`
	Programme       string                `json:"programme" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$"`
	ProgrammeKind   string                `json:"programmeKind" enum:"skill,tutoring,life_skill"`
	Joined          value.Date            `json:"joined" format:"date" maxLength:"10"`
	Held            int32                 `json:"held" minimum:"0" maximum:"100000"`
	Attended        int32                 `json:"attended" minimum:"0" maximum:"100000"`
	Materials       []CourseMaterialScore `json:"materials" minItems:"1" maxItems:"30" nullable:"false"`
	CancelReason    *string               `json:"cancelReason,omitempty" maxLength:"300" pattern:"^[^\\x00]*$" nullable:"false" doc:"Present for a cancelled one."`
}

type CourseLearner struct {
	ID           value.ID            `json:"id" format:"uuid" maxLength:"36"`
	StudentID    value.ID            `json:"studentId" format:"uuid" maxLength:"36"`
	Name         string              `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Joined       value.Date          `json:"joined" format:"date" maxLength:"10"`
	Left         *value.Date         `json:"left,omitempty" format:"date" maxLength:"10" nullable:"false"`
	LeaveReason  *string             `json:"leaveReason,omitempty" maxLength:"300" pattern:"^[^\\x00]*$" nullable:"false"`
	Version      int32               `json:"version" minimum:"1" maximum:"2147483647"`
	Progress     CourseProgress      `json:"progress"`
	Scores       []CourseScore       `json:"scores" maxItems:"30" nullable:"false" doc:"Of the materials the programme has now, in its order."`
	AttendedAll  bool                `json:"attendedEnough" doc:"Attended as many sessions as the programme asks."`
	PassedAll    bool                `json:"passedAll" doc:"Every material has a passing score."`
	Certificates []CourseCertificate `json:"certificates" maxItems:"100" nullable:"false" doc:"Newest first, cancelled ones included."`
}

type CourseMeeting struct {
	ID      value.ID   `json:"id" format:"uuid" maxLength:"36"`
	Day     value.Date `json:"day" format:"date" maxLength:"10"`
	Begins  string     `json:"begins" pattern:"^([01][0-9]|2[0-3]):[0-5][0-9]$" minLength:"5" maxLength:"5"`
	Minutes int32      `json:"minutes" minimum:"10" maximum:"600"`
	Mode    string     `json:"mode" enum:"face_to_face,tutorial,independent"`
	Topic   string     `json:"topic" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Place   string     `json:"place" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$"`
}

type CourseSession struct {
	CourseMeeting
	TutorName       string  `json:"tutorName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	NeedsAttendance bool    `json:"needsAttendance" doc:"Began, and somebody of that day has no attendance."`
	Recorded        bool    `json:"recorded"`
	CancelReason    *string `json:"cancelReason,omitempty" maxLength:"300" pattern:"^[^\\x00]*$" nullable:"false" doc:"Present for a cancelled one."`
}

type CourseCohortPage struct {
	Cohort    CourseCohort    `json:"cohort"`
	Programme CourseProgramme `json:"programme"`
	Learners  []CourseLearner `json:"learners" maxItems:"10000" nullable:"false" doc:"By name."`
	Sessions  []CourseSession `json:"sessions" maxItems:"10000" nullable:"false" doc:"By day and time."`
	Today     value.Date      `json:"today" format:"date" maxLength:"10"`
}

type CourseSessionsForm struct {
	Day     value.Date `json:"day" format:"date" maxLength:"10" doc:"Of the first session."`
	Begins  string     `json:"begins" pattern:"^([01][0-9]|2[0-3]):[0-5][0-9]$" minLength:"5" maxLength:"5"`
	Minutes int32      `json:"minutes" minimum:"10" maximum:"600"`
	Mode    string     `json:"mode" enum:"face_to_face,tutorial,independent"`
	TutorID value.ID   `json:"tutorId" format:"uuid" maxLength:"36"`
	Topic   string     `json:"topic" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Place   string     `json:"place" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$"`
	Weeks   int32      `json:"weeks" minimum:"1" maximum:"26" doc:"1 plans a single session."`
}

type CourseAgendaItem struct {
	CourseSession
	CohortID      value.ID `json:"cohortId" format:"uuid" maxLength:"36"`
	CohortName    string   `json:"cohortName" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$"`
	ProgrammeName string   `json:"programmeName" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$"`
	Learners      int32    `json:"learners" minimum:"0" maximum:"10000" doc:"In the group on that day."`
}

type CourseAgenda struct {
	Items []CourseAgendaItem `json:"items" maxItems:"1000" nullable:"false" doc:"By day and time."`
	Today value.Date         `json:"today" format:"date" maxLength:"10"`
}

type CourseComer struct {
	LearnerID value.ID `json:"learnerId" format:"uuid" maxLength:"36"`
	Name      string   `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Status    *string  `json:"status,omitempty" enum:"present,excused,absent" maxLength:"20" nullable:"false" doc:"Absent until somebody records it."`
}

type CourseSessionPage struct {
	CourseSession
	CohortID      value.ID      `json:"cohortId" format:"uuid" maxLength:"36"`
	CohortName    string        `json:"cohortName" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$"`
	ProgrammeName string        `json:"programmeName" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$"`
	Version       int32         `json:"version" minimum:"0" maximum:"2147483647" doc:"Of the attendance; 0 before anybody recorded it."`
	Begun         bool          `json:"begun"`
	Mine          bool          `json:"mine" doc:"The caller is its tutor or works in the office."`
	Learners      []CourseComer `json:"learners" maxItems:"10000" nullable:"false" doc:"In the group on that day, by name."`
}

type CourseMark struct {
	LearnerID value.ID `json:"learnerId" format:"uuid" maxLength:"36"`
	Status    string   `json:"status" enum:"present,excused,absent"`
}

type CourseAttendanceForm struct {
	Items []CourseMark `json:"items" minItems:"1" maxItems:"500" nullable:"false" doc:"Everybody who was in the group on that day, once."`
}

type ChildCourseSession struct {
	CourseMeeting
	Status *string `json:"status,omitempty" enum:"present,excused,absent" maxLength:"20" nullable:"false" doc:"Absent until the tutor recorded it."`
}

type ChildCourseMaterial struct {
	Name  string `json:"name" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$"`
	Score *int32 `json:"score,omitempty" minimum:"0" maximum:"100" nullable:"false"`
}

type ChildCourse struct {
	ID            value.ID              `json:"id" format:"uuid" maxLength:"36"`
	CohortName    string                `json:"cohortName" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$"`
	ProgrammeName string                `json:"programmeName" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$"`
	Kind          string                `json:"kind" enum:"skill,tutoring,life_skill,paket_a,paket_b,paket_c"`
	Pass          int32                 `json:"pass" minimum:"0" maximum:"100"`
	Share         int32                 `json:"share" minimum:"0" maximum:"100"`
	Joined        value.Date            `json:"joined" format:"date" maxLength:"10"`
	Left          *value.Date           `json:"left,omitempty" format:"date" maxLength:"10" nullable:"false"`
	Ends          *value.Date           `json:"ends,omitempty" format:"date" maxLength:"10" nullable:"false"`
	Progress      CourseProgress        `json:"progress"`
	Materials     []ChildCourseMaterial `json:"materials" maxItems:"30" nullable:"false"`
	Sessions      []ChildCourseSession  `json:"sessions" maxItems:"10000" nullable:"false" doc:"By day and time."`
	Certificate   *CourseCertificate    `json:"certificate,omitempty" nullable:"false"`
}

type ChildCourses struct {
	Items []ChildCourse `json:"items" maxItems:"1000" nullable:"false" doc:"Newest first."`
	Today value.Date    `json:"today" format:"date" maxLength:"10"`
}
