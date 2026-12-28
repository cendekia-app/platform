package http

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type PlanNamed struct {
	ID   value.ID `json:"id" format:"uuid" maxLength:"36"`
	Name string   `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
}

type SupportTeachers struct {
	Items []PlanNamed `json:"items" maxItems:"50" nullable:"false"`
}

type SupportTeachersForm struct {
	StaffIDs []value.ID `json:"staffIds" format:"uuid" maxLength:"36" maxItems:"50" nullable:"false"`
}

// PlanGoalText is what the pupil works towards.
type PlanGoalText struct {
	Aim     string `json:"aim" minLength:"1" maxLength:"300" pattern:"^[^\\x00]*$" doc:"What the pupil can do at the review."`
	Steps   string `json:"steps" maxLength:"500" pattern:"^[^\\x00]*$" doc:"The short steps towards it."`
	Measure string `json:"measure" maxLength:"300" pattern:"^[^\\x00]*$" doc:"How the school sees that it was reached."`
}

type PlanGoal struct {
	ID value.ID `json:"id" format:"uuid" maxLength:"36"`
	PlanGoalText
}

type PlanAccommodation struct {
	Kind   string `json:"kind" enum:"content,questions,tools,time,place,method,other"`
	Detail string `json:"detail" minLength:"1" maxLength:"300" pattern:"^[^\\x00]*$" doc:"What a teacher does."`
}

// PlanText is what a draft and a plan have in common.
type PlanText struct {
	AssessedOn     value.Date          `json:"assessedOn" format:"date" maxLength:"10" doc:"When the school looked at what the pupil needs."`
	Strengths      string              `json:"strengths" maxLength:"1000" pattern:"^[^\\x00]*$" doc:"What the pupil can do now."`
	Barriers       string              `json:"barriers" maxLength:"1000" pattern:"^[^\\x00]*$" doc:"What stands in the way of learning. Without a diagnosis."`
	Needs          string              `json:"needs" maxLength:"1000" pattern:"^[^\\x00]*$"`
	Begins         value.Date          `json:"begins" format:"date" maxLength:"10"`
	Review         value.Date          `json:"review" format:"date" maxLength:"10" doc:"At most 366 days after begins."`
	Accommodations []PlanAccommodation `json:"accommodations" maxItems:"20" nullable:"false"`
}

type PlanDraftForm struct {
	PlanID *value.ID `json:"planId,omitempty" format:"uuid" maxLength:"36" nullable:"false" doc:"Required when editing an existing draft."`
	PlanText
	Goals []PlanGoalText `json:"goals" maxItems:"10" nullable:"false"`
}

type GoalProgress struct {
	ID         value.ID  `json:"id" format:"uuid" maxLength:"36"`
	GoalID     value.ID  `json:"goalId" format:"uuid" maxLength:"36"`
	Level      string    `json:"level" enum:"not_yet,partly,reached"`
	Note       string    `json:"note" maxLength:"500" pattern:"^[^\\x00]*$"`
	RecordedAt time.Time `json:"recordedAt" format:"date-time" maxLength:"64"`
}

type KeptProgress struct {
	GoalProgress
	StaffName  string  `json:"staffName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Empty when the staff record is gone."`
	Mine       bool    `json:"mine" doc:"Only its writer may void a note."`
	VoidReason *string `json:"voidReason,omitempty" maxLength:"300" pattern:"^[^\\x00]*$" nullable:"false" doc:"Present for a voided note."`
}

// PlanRecord is a plan as support teachers and guardians read it.
type PlanRecord struct {
	Version int32    `json:"version" minimum:"1" maximum:"2147483647"`
	ID      value.ID `json:"id" format:"uuid" maxLength:"36"`
	PlanText
	Goals     []PlanGoal `json:"goals" maxItems:"10" nullable:"false"`
	SharedAt  *time.Time `json:"sharedAt,omitempty" format:"date-time" maxLength:"64" nullable:"false"`
	AgreedAt  *time.Time `json:"agreedAt,omitempty" format:"date-time" maxLength:"64" nullable:"false"`
	EndedAt   *time.Time `json:"endedAt,omitempty" format:"date-time" maxLength:"64" nullable:"false"`
	EndReason string     `json:"endReason" maxLength:"300" pattern:"^[^\\x00]*$" doc:"Empty until the plan ends."`
	ReviewDue bool       `json:"reviewDue" doc:"In use and past its review. It stays in use."`
}

type StudentPlan struct {
	PlanRecord
	State      string         `json:"state" enum:"draft,shared,agreed,ended"`
	AnswerNote string         `json:"answerNote" maxLength:"500" pattern:"^[^\\x00]*$" doc:"Of the guardian who wants to talk before agreeing."`
	GuardianID *value.ID      `json:"guardianId,omitempty" format:"uuid" maxLength:"36" nullable:"false" doc:"Who agreed."`
	Via        *string        `json:"via,omitempty" enum:"portal,in_person,phone" maxLength:"20" nullable:"false"`
	Progress   []KeptProgress `json:"progress" maxItems:"5000" nullable:"false" doc:"Newest first."`
}

type PlanGuardian struct {
	PlanNamed
	Verified bool `json:"verified" doc:"Only a verified guardian may agree."`
}

type StudentPlans struct {
	StudentID   value.ID       `json:"studentId" format:"uuid" maxLength:"36"`
	StudentName string         `json:"studentName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Plans       []StudentPlan  `json:"plans" maxItems:"500" nullable:"false" doc:"The one in the making, the one in use, then the ended ones, newest first."`
	Guardians   []PlanGuardian `json:"guardians" maxItems:"20" nullable:"false"`
	Today       value.Date     `json:"today" format:"date" maxLength:"10"`
}

type PlanPupil struct {
	StudentID   value.ID    `json:"studentId" format:"uuid" maxLength:"36"`
	StudentName string      `json:"studentName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	ClassName   string      `json:"className" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Making      *string     `json:"making,omitempty" enum:"draft,returned,shared" maxLength:"20" nullable:"false" doc:"The plan being written. returned came back from the guardian."`
	Review      *value.Date `json:"review,omitempty" format:"date" maxLength:"10" nullable:"false" doc:"Of the plan in use. Absent without one."`
	ReviewDue   bool        `json:"reviewDue"`
}

type PlanPupils struct {
	Items []PlanPupil `json:"items" maxItems:"10000" nullable:"false" doc:"Every pupil in a class today, by name."`
	Today value.Date  `json:"today" format:"date" maxLength:"10"`
}

type PlanAnswerForm struct {
	Version    int32    `json:"version" minimum:"1" maximum:"2147483647"`
	GuardianID value.ID `json:"guardianId" format:"uuid" maxLength:"36"`
	Agreed     bool     `json:"agreed"`
	Via        string   `json:"via" enum:"in_person,phone"`
	Note       string   `json:"note" maxLength:"500" pattern:"^[^\\x00]*$" doc:"What the guardian wants to change; empty for an agreement."`
}

type PlanReasonForm struct {
	Reason string `json:"reason" minLength:"1" maxLength:"300" pattern:"^[^\\x00]*$"`
}

type GoalProgressForm struct {
	GoalID value.ID `json:"goalId" format:"uuid" maxLength:"36"`
	Level  string   `json:"level" enum:"not_yet,partly,reached"`
	Note   string   `json:"note" maxLength:"500" pattern:"^[^\\x00]*$"`
}

type PupilAccommodations struct {
	StudentID      value.ID            `json:"studentId" format:"uuid" maxLength:"36"`
	StudentName    string              `json:"studentName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	ClassName      string              `json:"className" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Accommodations []PlanAccommodation `json:"accommodations" maxItems:"20" nullable:"false"`
	Review         value.Date          `json:"review" format:"date" maxLength:"10"`
}

type AccommodationList struct {
	Items []PupilAccommodations `json:"items" maxItems:"10000" nullable:"false"`
	Today value.Date            `json:"today" format:"date" maxLength:"10"`
}

type ChildPlan struct {
	PlanRecord
	State    string         `json:"state" enum:"shared,agreed,ended"`
	Progress []GoalProgress `json:"progress" maxItems:"5000" nullable:"false" doc:"Newest first."`
}

type ChildPlans struct {
	Items []ChildPlan `json:"items" maxItems:"500" nullable:"false"`
	Today value.Date  `json:"today" format:"date" maxLength:"10"`
}

type ChildPlanAnswer struct {
	Version int32  `json:"version" minimum:"1" maximum:"2147483647"`
	Agreed  bool   `json:"agreed"`
	Note    string `json:"note" maxLength:"500" pattern:"^[^\\x00]*$" doc:"What the guardian wants to talk about. Required without an agreement."`
}
