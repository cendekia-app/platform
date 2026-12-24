package http

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// PreschoolClass is a class the caller may open.
type PreschoolClass struct {
	ID   value.ID `json:"id" format:"uuid" maxLength:"36"`
	Name string   `json:"name" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$"`
}

type PreschoolClasses struct {
	Items []PreschoolClass `json:"items" maxItems:"500" nullable:"false"`
	Today value.Date       `json:"today" format:"date" maxLength:"10"`
}

// GateRecord is an arrival or a pickup as staff read it.
type GateRecord struct {
	ID            value.ID  `json:"id" format:"uuid" maxLength:"36"`
	Kind          string    `json:"kind" enum:"arrival,pickup" maxLength:"7"`
	RecordedAt    time.Time `json:"recordedAt" maxLength:"40"`
	StaffName     *string   `json:"staffName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Absent when the account has no staff record."`
	CollectorName string    `json:"collectorName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Empty for an arrival."`
	Relationship  string    `json:"relationship" maxLength:"20" pattern:"^[a-z]*$" doc:"Empty for an arrival."`
	VoidReason    *string   `json:"voidReason,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Present on a record that was taken back."`
}

type GatePupil struct {
	StudentID   value.ID     `json:"studentId" format:"uuid" maxLength:"36"`
	StudentName string       `json:"studentName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Arrival     *GateRecord  `json:"arrival,omitempty"`
	Pickup      *GateRecord  `json:"pickup,omitempty"`
	Voided      []GateRecord `json:"voided" maxItems:"100" nullable:"false" doc:"Records of this day that were taken back."`
}

type ClassGate struct {
	ClassID   value.ID    `json:"classGroupId" format:"uuid" maxLength:"36"`
	ClassName string      `json:"classGroupName" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$"`
	Day       value.Date  `json:"day" format:"date" maxLength:"10"`
	Today     value.Date  `json:"today" format:"date" maxLength:"10" doc:"Only today can be recorded."`
	Pupils    []GatePupil `json:"pupils" maxItems:"200" nullable:"false"`
}

type ArrivalForm struct {
	ClassID    value.ID   `json:"classGroupId" format:"uuid" maxLength:"36"`
	StudentIDs []value.ID `json:"studentIds" format:"uuid" maxLength:"36" minItems:"1" maxItems:"200" uniqueItems:"true"`
}

type PickupForm struct {
	StudentID       value.ID  `json:"studentId" format:"uuid" maxLength:"36"`
	GuardianID      *value.ID `json:"guardianId,omitempty" format:"uuid" maxLength:"36" doc:"A verified guardian. Send this or permitId."`
	PermitID        *value.ID `json:"permitId,omitempty" format:"uuid" maxLength:"36" doc:"Somebody a guardian named."`
	IdentityChecked bool      `json:"identityChecked" doc:"The person was compared with an identity card. Needed with permitId."`
}

type GateVoidForm struct {
	Reason string `json:"reason" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
}

// Collector may take the child home today.
type Collector struct {
	GuardianID   *value.ID `json:"guardianId,omitempty" format:"uuid" maxLength:"36"`
	PermitID     *value.ID `json:"permitId,omitempty" format:"uuid" maxLength:"36"`
	Name         string    `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Relationship string    `json:"relationship" maxLength:"20" pattern:"^[a-z]*$"`
}

type LinkedGuardian struct {
	ID           value.ID `json:"id" format:"uuid" maxLength:"36"`
	Name         string   `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Relationship string   `json:"relationship" maxLength:"20" pattern:"^[a-z]*$"`
	Verified     bool     `json:"verified" doc:"The school verified their authority. Without it they cannot collect the child."`
}

type PermitDays struct {
	Name         string     `json:"name" minLength:"1" maxLength:"150" pattern:"^[^\\x00-\\x1f]*$" doc:"As on the identity card."`
	Relationship string     `json:"relationship" enum:"grandparent,sibling,relative,caregiver,driver,neighbour,other" maxLength:"11"`
	First        value.Date `json:"firstDay" format:"date" maxLength:"10"`
	Last         value.Date `json:"lastDay" format:"date" maxLength:"10" doc:"Equal to firstDay for one day."`
}

type CollectorPermitForm struct {
	PermitDays
	GuardianID value.ID `json:"guardianId" format:"uuid" maxLength:"36" doc:"The verified guardian who said so."`
	Via        string   `json:"via" enum:"in_person,phone" maxLength:"9" doc:"How they said it."`
}

type CollectorPermit struct {
	ID value.ID `json:"id" format:"uuid" maxLength:"36"`
	PermitDays
	GuardianID value.ID  `json:"guardianId" format:"uuid" maxLength:"36"`
	Via        string    `json:"via" enum:"portal,in_person,phone" maxLength:"9"`
	CreatedAt  time.Time `json:"createdAt" maxLength:"40"`
}

type StudentCollectors struct {
	Allowed   []Collector       `json:"allowed" maxItems:"100" nullable:"false" doc:"Everybody who may collect the child today. Nobody else may."`
	Guardians []LinkedGuardian  `json:"guardians" maxItems:"50" nullable:"false"`
	Permits   []CollectorPermit `json:"permits" maxItems:"10" nullable:"false" doc:"In force or to come."`
	Today     value.Date        `json:"today" format:"date" maxLength:"10"`
}

type DiaryNote struct {
	StudentID value.ID `json:"studentId" format:"uuid" maxLength:"36"`
	Note      string   `json:"note" maxLength:"1000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
	Meal      string   `json:"meal,omitempty" enum:"all,some,none" maxLength:"4" doc:"Absent when not filled in."`
	Mood      string   `json:"mood,omitempty" enum:"happy,calm,upset" maxLength:"5" doc:"Absent when not filled in."`
}

type ClassDiaryForm struct {
	Activity string      `json:"activity" maxLength:"2000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"What the class did. Needed before it is sent."`
	Notes    []DiaryNote `json:"notes" maxItems:"200" nullable:"false"`
	Send     bool        `json:"send" doc:"Show it to the guardians. A day that was sent stays sent."`
}

type DiaryPupil struct {
	ID   value.ID `json:"id" format:"uuid" maxLength:"36"`
	Name string   `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
}

type ClassDiary struct {
	ClassID   value.ID     `json:"classGroupId" format:"uuid" maxLength:"36"`
	ClassName string       `json:"classGroupName" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$"`
	Day       value.Date   `json:"day" format:"date" maxLength:"10"`
	Today     value.Date   `json:"today" format:"date" maxLength:"10"`
	Activity  string       `json:"activity" maxLength:"2000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
	Pupils    []DiaryPupil `json:"pupils" maxItems:"200" nullable:"false"`
	Notes     []DiaryNote  `json:"notes" maxItems:"200" nullable:"false"`
	SentAt    *time.Time   `json:"sentAt,omitempty" maxLength:"40" doc:"Absent while guardians cannot read it."`
	UpdatedAt *time.Time   `json:"updatedAt,omitempty" maxLength:"40"`
	CanWrite  bool         `json:"canWrite"`
	Version   int32        `json:"version" minimum:"0" maximum:"2147483647"`
}

// AspectCounts holds one number per aspect, so that no aspect can be missing.
type AspectCounts struct {
	Religion  int32 `json:"religion" minimum:"0" maximum:"100000"`
	Pancasila int32 `json:"pancasila" minimum:"0" maximum:"100000"`
	Motor     int32 `json:"motor" minimum:"0" maximum:"100000"`
	Cognitive int32 `json:"cognitive" minimum:"0" maximum:"100000"`
	Language  int32 `json:"language" minimum:"0" maximum:"100000"`
	Social    int32 `json:"social" minimum:"0" maximum:"100000"`
}

type ObservedPupil struct {
	StudentID    value.ID     `json:"studentId" format:"uuid" maxLength:"36"`
	StudentName  string       `json:"studentName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Counts       AspectCounts `json:"counts"`
	LastObserved *value.Date  `json:"lastObservedOn,omitempty" format:"date" maxLength:"10" nullable:"false" doc:"Absent for a child nobody observed this semester."`
}

type ClassObservations struct {
	ClassID   value.ID        `json:"classGroupId" format:"uuid" maxLength:"36"`
	ClassName string          `json:"classGroupName" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$"`
	Pupils    []ObservedPupil `json:"pupils" maxItems:"200" nullable:"false"`
	CanWrite  bool            `json:"canWrite"`
}

type ObservationText struct {
	ObservedOn value.Date `json:"observedOn" format:"date" maxLength:"10"`
	Aspects    []string   `json:"aspects" enum:"religion,pancasila,motor,cognitive,language,social" maxLength:"9" minItems:"1" maxItems:"6" uniqueItems:"true"`
	Text       string     `json:"text" minLength:"1" maxLength:"2000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"What the child did or said."`
}

type ObservationForm struct {
	StudentID value.ID `json:"studentId" format:"uuid" maxLength:"36"`
	ObservationText
}

type Observation struct {
	ID value.ID `json:"id" format:"uuid" maxLength:"36"`
	ObservationForm
	AuthorName *string `json:"authorName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Absent when the staff record is gone."`
	Mine       bool    `json:"mine" doc:"The caller wrote it and may change it."`
	Version    int32   `json:"version" minimum:"1" maximum:"2147483647"`
}

type StudentObservations struct {
	Items []Observation `json:"items" maxItems:"200" nullable:"false"`
}

type ChildGateRecord struct {
	Day           value.Date `json:"day" format:"date" maxLength:"10"`
	Kind          string     `json:"kind" enum:"arrival,pickup" maxLength:"7"`
	RecordedAt    time.Time  `json:"recordedAt" maxLength:"40"`
	CollectorName string     `json:"collectorName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Empty for an arrival."`
	Relationship  string     `json:"relationship" maxLength:"20" pattern:"^[a-z]*$" doc:"Empty for an arrival."`
}

type ChildCollector struct {
	ID value.ID `json:"id" format:"uuid" maxLength:"36"`
	PermitDays
	GivenBy string `json:"givenBy" enum:"you,guardian,school" maxLength:"8" doc:"Whose word it is: the caller's, another guardian's in the portal, or a guardian's through the school."`
}

type ChildPickup struct {
	Records []ChildGateRecord `json:"records" maxItems:"100" nullable:"false" doc:"The last 14 days, newest first."`
	Permits []ChildCollector  `json:"permits" maxItems:"10" nullable:"false"`
	Today   value.Date        `json:"today" format:"date" maxLength:"10"`
}

type ChildDiaryDay struct {
	Day       value.Date `json:"day" format:"date" maxLength:"10"`
	Activity  string     `json:"activity" maxLength:"2000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
	Note      string     `json:"note" maxLength:"1000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
	Meal      string     `json:"meal,omitempty" enum:"all,some,none" maxLength:"4"`
	Mood      string     `json:"mood,omitempty" enum:"happy,calm,upset" maxLength:"5"`
	UpdatedAt time.Time  `json:"updatedAt" maxLength:"40"`
}

type ChildDiary struct {
	Items []ChildDiaryDay `json:"items" maxItems:"30" nullable:"false" doc:"Days the teacher sent, newest first."`
}

func (PreschoolClass) SchemaDescription() string   { return "A class the caller may open." }
func (PreschoolClasses) SchemaDescription() string { return "Classes of the school year in progress." }
func (GateRecord) SchemaDescription() string       { return "One arrival or pickup." }
func (GatePupil) SchemaDescription() string        { return "A child at the gate on one day." }
func (ClassGate) SchemaDescription() string        { return "Who arrived and who left on one day." }
func (ArrivalForm) SchemaDescription() string      { return "Children of one class who arrived now." }
func (PickupForm) SchemaDescription() string       { return "The child and the person who takes them home." }
func (GateVoidForm) SchemaDescription() string     { return "Why the record is wrong." }
func (Collector) SchemaDescription() string        { return "Somebody who may take the child home today." }
func (LinkedGuardian) SchemaDescription() string   { return "A guardian linked to the child." }
func (CollectorPermitForm) SchemaDescription() string {
	return "A collector named on a guardian's word."
}
func (CollectorPermit) SchemaDescription() string {
	return "Somebody a guardian lets collect the child."
}
func (StudentCollectors) SchemaDescription() string { return "Who may take the child home." }
func (PermitDays) SchemaDescription() string        { return "A collector and the days they may come." }
func (DiaryNote) SchemaDescription() string         { return "What the teacher tells one child's guardians." }
func (ClassDiaryForm) SchemaDescription() string    { return "The whole day of a class." }
func (DiaryPupil) SchemaDescription() string        { return "A child of the class." }
func (ClassDiary) SchemaDescription() string        { return "The day of a class as its teacher writes it." }
func (AspectCounts) SchemaDescription() string      { return "Observations per aspect of development." }
func (ObservedPupil) SchemaDescription() string     { return "A child and how often they were observed." }
func (ClassObservations) SchemaDescription() string { return "A class against the six aspects." }
func (ObservationText) SchemaDescription() string   { return "What was seen, without a score." }
func (ObservationForm) SchemaDescription() string   { return "What was seen of one child." }
func (Observation) SchemaDescription() string       { return "An observation of a child." }
func (StudentObservations) SchemaDescription() string {
	return "Observations of a semester, newest first."
}
func (ChildGateRecord) SchemaDescription() string {
	return "An arrival or pickup of the caller's child."
}
func (ChildCollector) SchemaDescription() string {
	return "Somebody who may collect the caller's child."
}
func (ChildPickup) SchemaDescription() string {
	return "Pickups of the child and who may collect them."
}
func (ChildDiaryDay) SchemaDescription() string { return "A day at school as the teacher told it." }
func (ChildDiary) SchemaDescription() string    { return "Days of the last month." }
