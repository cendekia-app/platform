package http

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type BoardingNamed struct {
	ID   value.ID `json:"id" format:"uuid" maxLength:"36"`
	Name string   `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
}

type RoomForm struct {
	ID   *value.ID `json:"id,omitempty" format:"uuid" maxLength:"36" nullable:"false" doc:"Absent for a new room."`
	Name string    `json:"name" minLength:"1" maxLength:"60" pattern:"^[^\\x00-\\x1f]*$"`
	Beds int32     `json:"beds" minimum:"1" maximum:"100"`
}

type DormitoryForm struct {
	Name    string     `json:"name" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Gender  string     `json:"gender" enum:"male,female" doc:"Who sleeps there."`
	StaffID value.ID   `json:"staffId" format:"uuid" maxLength:"36" doc:"The caretaker."`
	Rooms   []RoomForm `json:"rooms" minItems:"1" maxItems:"200" nullable:"false" doc:"In the order they are shown."`
}

type DormitoryChange struct {
	DormitoryForm
	Archived bool `json:"archived" doc:"Only without residents. Cannot be undone."`
}

type DormitorySaved struct {
	ID value.ID `json:"id" format:"uuid" maxLength:"36"`
}

type ResidentAway struct {
	LeaveID value.ID  `json:"leaveId" format:"uuid" maxLength:"36"`
	DueAt   time.Time `json:"dueAt" format:"date-time" maxLength:"64"`
	Late    bool      `json:"late"`
}

type ResidentCondition struct {
	Outcome string     `json:"outcome" enum:"rest,referred"`
	Until   value.Date `json:"until" format:"date" maxLength:"10"`
}

type Resident struct {
	StudentID   value.ID           `json:"studentId" format:"uuid" maxLength:"36"`
	StudentName string             `json:"studentName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	LeftSchool  bool               `json:"leftSchool" doc:"The bed can be given away."`
	Away        *ResidentAway      `json:"away,omitempty" nullable:"false" doc:"Present while the pupil is outside."`
	Condition   *ResidentCondition `json:"condition,omitempty" nullable:"false" doc:"Present for a pupil who rests or was referred. The reason stays with the health post."`
}

type Room struct {
	ID        value.ID   `json:"id" format:"uuid" maxLength:"36"`
	Name      string     `json:"name" maxLength:"60" pattern:"^[^\\x00-\\x1f]*$"`
	Beds      int32      `json:"beds" minimum:"1" maximum:"100"`
	Residents []Resident `json:"residents" maxItems:"100" nullable:"false"`
}

type Dormitory struct {
	ID        value.ID `json:"id" format:"uuid" maxLength:"36"`
	Name      string   `json:"name" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Gender    string   `json:"gender" enum:"male,female"`
	StaffID   value.ID `json:"staffId" format:"uuid" maxLength:"36"`
	StaffName string   `json:"staffName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Empty when the staff record is gone."`
	Rooms     []Room   `json:"rooms" maxItems:"200" nullable:"false"`
	Version   int32    `json:"version" minimum:"1" maximum:"2147483647"`
}

type Dormitories struct {
	Items []Dormitory `json:"items" maxItems:"200" nullable:"false"`
	Today value.Date  `json:"today" format:"date" maxLength:"10"`
}

type ResidentRoomForm struct {
	RoomID *value.ID `json:"roomId,omitempty" format:"uuid" maxLength:"36" nullable:"false" doc:"Absent takes the bed away."`
}

// LeavePlan is what somebody asks for.
type LeavePlan struct {
	Kind string `json:"kind" enum:"home,family,errand,medical"`
	LeaveTerms
}

type LeaveTerms struct {
	Reason                string     `json:"reason" minLength:"1" maxLength:"300" pattern:"^[^\\x00]*$" doc:"Without an illness: the health post keeps that."`
	Begins                value.Date `json:"begins" format:"date" maxLength:"10"`
	DueAt                 time.Time  `json:"dueAt" format:"date-time" maxLength:"64" doc:"When the pupil is due back."`
	Company               string     `json:"company" enum:"guardian,named,staff,alone" doc:"staff is for a health facility and only for staff to record."`
	CompanionName         string     `json:"companionName" maxLength:"150" pattern:"^[^\\x00-\\x1f]*$" doc:"Of the person the guardian named, else empty."`
	CompanionRelationship string     `json:"companionRelationship" enum:",grandparent,sibling,relative,caregiver,driver,neighbour,other" maxLength:"20"`
}

type LeaveForm struct {
	LeavePlan
	StudentID  value.ID  `json:"studentId" format:"uuid" maxLength:"36"`
	GuardianID *value.ID `json:"guardianId,omitempty" format:"uuid" maxLength:"36" nullable:"false" doc:"Who agreed. Absent for a trip with staff."`
	Via        *string   `json:"via,omitempty" enum:"in_person,phone" maxLength:"20" nullable:"false" doc:"How the guardian agreed."`
}

type LeaveRecord struct {
	ID        value.ID  `json:"id" format:"uuid" maxLength:"36"`
	Kind      string    `json:"kind" enum:"home,family,errand,medical,holiday" doc:"holiday needs no approval: the school let everybody go home."`
	HolidayID *value.ID `json:"holidayId,omitempty" format:"uuid" maxLength:"36" nullable:"false" doc:"Present for the kind holiday."`
	LeaveTerms
	State      string     `json:"state" enum:"asked,approved,refused,cancelled,outside,returned,expired" doc:"expired was not used in time."`
	Late       bool       `json:"late" doc:"Back, or still outside, after dueAt."`
	Note       string     `json:"note" maxLength:"300" pattern:"^[^\\x00]*$" doc:"Of who decided."`
	AskedAt    time.Time  `json:"askedAt" format:"date-time" maxLength:"64"`
	WentAt     *time.Time `json:"wentAt,omitempty" format:"date-time" maxLength:"64" nullable:"false"`
	ReturnedAt *time.Time `json:"returnedAt,omitempty" format:"date-time" maxLength:"64" nullable:"false"`
}

type ResidentLeave struct {
	LeaveRecord
	StudentID   value.ID  `json:"studentId" format:"uuid" maxLength:"36"`
	StudentName string    `json:"studentName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	GuardianID  *value.ID `json:"guardianId,omitempty" format:"uuid" maxLength:"36" nullable:"false" doc:"Who agreed."`
	Via         *string   `json:"via,omitempty" enum:"portal,in_person,phone" maxLength:"20" nullable:"false"`
}

type ResidentLeaves struct {
	Items    []ResidentLeave `json:"items" maxItems:"10000" nullable:"false" doc:"Open ones and those that ended in the last 30 days, newest first."`
	Holidays []Holiday       `json:"holidays" maxItems:"100" nullable:"false" doc:"Of the same days, the next one first."`
	Today    value.Date      `json:"today" format:"date" maxLength:"10"`
}

type HolidayForm struct {
	Name         string     `json:"name" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Message      string     `json:"message" maxLength:"500" pattern:"^[^\\x00]*$" doc:"What guardians should know, such as where to wait."`
	DormitoryIDs []value.ID `json:"dormitoryIds" format:"uuid" maxLength:"36" minItems:"1" maxItems:"200" nullable:"false" doc:"Whose residents go home."`
	From         time.Time  `json:"from" format:"date-time" maxLength:"64" doc:"Pupils may go from this day on. The hour is for guardians."`
	DueAt        time.Time  `json:"dueAt" format:"date-time" maxLength:"64" doc:"When everybody is due back."`
}

type HolidayChange struct {
	HolidayForm
	Cancelled bool `json:"cancelled" doc:"Only while nobody is away on it. Cannot be undone."`
}

type Holiday struct {
	ID value.ID `json:"id" format:"uuid" maxLength:"36"`
	HolidayForm
	Version int32 `json:"version" minimum:"1" maximum:"2147483647"`
}

type HolidaySaved struct {
	ID value.ID `json:"id" format:"uuid" maxLength:"36"`
}

// LeaveCompanyForm says who goes along with a pupil on a holiday.
type LeaveCompanyForm struct {
	Company               string `json:"company" enum:"guardian,named,alone" doc:"alone also covers a group the school or the families arranged."`
	CompanionName         string `json:"companionName" maxLength:"150" pattern:"^[^\\x00-\\x1f]*$" doc:"Of the person the guardian named, else empty."`
	CompanionRelationship string `json:"companionRelationship" enum:",grandparent,sibling,relative,caregiver,driver,neighbour,other" maxLength:"20"`
}

type HolidayDepartureForm struct {
	LeaveCompanyForm
	StudentID       value.ID `json:"studentId" format:"uuid" maxLength:"36"`
	GuardianID      value.ID `json:"guardianId" format:"uuid" maxLength:"36" doc:"Who fetches the pupil, or whose word it is."`
	Via             string   `json:"via" enum:"in_person,phone" maxLength:"20" doc:"How the guardian agreed."`
	IdentityChecked bool     `json:"identityChecked" doc:"Staff compared the person the guardian named with an identity card."`
}

type HolidayPupilsForm struct {
	StudentIDs []value.ID `json:"studentIds" format:"uuid" maxLength:"36" minItems:"1" maxItems:"100" uniqueItems:"true" nullable:"false"`
}

type LeaveGuardian struct {
	ID           value.ID `json:"id" format:"uuid" maxLength:"36"`
	Name         string   `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Relationship string   `json:"relationship" enum:"father,mother,guardian,other"`
	Verified     bool     `json:"verified" doc:"Only a verified guardian may agree to a leave."`
}

type LeaveOptions struct {
	Guardians []LeaveGuardian `json:"guardians" maxItems:"20" nullable:"false"`
}

type LeaveDecision struct {
	Approved bool   `json:"approved"`
	Note     string `json:"note" maxLength:"300" pattern:"^[^\\x00]*$" doc:"The guardian reads it. Required for a refusal."`
}

type LeaveDeparture struct {
	IdentityChecked bool `json:"identityChecked" doc:"Staff compared the person the guardian named with an identity card."`
}

type HealthKeepers struct {
	Items []BoardingNamed `json:"items" maxItems:"50" nullable:"false"`
}

type HealthKeepersForm struct {
	StaffIDs []value.ID `json:"staffIds" format:"uuid" maxLength:"36" maxItems:"50" nullable:"false"`
}

// HealthVisitText is what the post did, as its keepers and the child's guardians read it.
type HealthVisitText struct {
	VisitedAt time.Time   `json:"visitedAt" format:"date-time" maxLength:"64"`
	Complaint string      `json:"complaint" minLength:"1" maxLength:"500" pattern:"^[^\\x00]*$"`
	Care      string      `json:"care" minLength:"1" maxLength:"500" pattern:"^[^\\x00]*$" doc:"What was done."`
	Medicine  string      `json:"medicine" maxLength:"300" pattern:"^[^\\x00]*$" doc:"Given by the post, else empty."`
	Outcome   string      `json:"outcome" enum:"well,rest,referred"`
	RestUntil *value.Date `json:"restUntil,omitempty" format:"date" maxLength:"10" nullable:"false" doc:"The last day of rest."`
	Facility  string      `json:"facility" maxLength:"150" pattern:"^[^\\x00-\\x1f]*$" doc:"Where the pupil was referred to, else empty."`
}

type HealthVisitForm struct {
	HealthVisitText
	StudentID value.ID `json:"studentId" format:"uuid" maxLength:"36"`
}

type HealthVisit struct {
	ID value.ID `json:"id" format:"uuid" maxLength:"36"`
	HealthVisitText
	VoidReason *string `json:"voidReason,omitempty" maxLength:"300" pattern:"^[^\\x00]*$" nullable:"false" doc:"Present for a voided visit."`
}

type ResidentVisit struct {
	HealthVisit
	StudentID   value.ID `json:"studentId" format:"uuid" maxLength:"36"`
	StudentName string   `json:"studentName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
}

type HealthVisits struct {
	Items     []ResidentVisit `json:"items" maxItems:"5000" nullable:"false" doc:"Of the last 30 days, newest first."`
	Residents []BoardingNamed `json:"residents" maxItems:"10000" nullable:"false" doc:"Whom the post may write about."`
	Today     value.Date      `json:"today" format:"date" maxLength:"10"`
}

type KeptVisit struct {
	HealthVisit
	StaffName string `json:"staffName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Empty when the staff record is gone."`
	Mine      bool   `json:"mine" doc:"Only its writer may void a visit."`
}

type StudentHealth struct {
	StudentID   value.ID    `json:"studentId" format:"uuid" maxLength:"36"`
	StudentName string      `json:"studentName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Note        string      `json:"note" maxLength:"1000" pattern:"^[^\\x00]*$" doc:"Allergies and conditions; empty when none is known."`
	NoteVersion int32       `json:"noteVersion" minimum:"0" maximum:"2147483647" doc:"0 before the first note."`
	Visits      []KeptVisit `json:"visits" maxItems:"5000" nullable:"false"`
	Today       value.Date  `json:"today" format:"date" maxLength:"10"`
}

type HealthNoteForm struct {
	Note string `json:"note" maxLength:"1000" pattern:"^[^\\x00]*$"`
}

type HealthVoidForm struct {
	Reason string `json:"reason" minLength:"1" maxLength:"300" pattern:"^[^\\x00]*$"`
}

type ChildBed struct {
	Dormitory string `json:"dormitory" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Room      string `json:"room" maxLength:"60" pattern:"^[^\\x00-\\x1f]*$"`
}

type ChildBoarding struct {
	Bed      *ChildBed      `json:"bed,omitempty" nullable:"false" doc:"Absent for a child who does not live in a dormitory."`
	Holidays []ChildHoliday `json:"holidays" maxItems:"100" nullable:"false" doc:"Ahead or running for the child's dormitory, the next one first."`
}

type ChildHoliday struct {
	ID      value.ID  `json:"id" format:"uuid" maxLength:"36"`
	Name    string    `json:"name" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Message string    `json:"message" maxLength:"500" pattern:"^[^\\x00]*$"`
	From    time.Time `json:"from" format:"date-time" maxLength:"64"`
	DueAt   time.Time `json:"dueAt" format:"date-time" maxLength:"64"`
}

type ChildLeave struct {
	LeaveRecord
	AskedBy string `json:"askedBy" enum:"you,guardian,school"`
}

type ChildLeaves struct {
	Items []ChildLeave `json:"items" maxItems:"500" nullable:"false"`
	Today value.Date   `json:"today" format:"date" maxLength:"10"`
}

type ChildHealthVisits struct {
	Items []HealthVisit `json:"items" maxItems:"500" nullable:"false"`
}
