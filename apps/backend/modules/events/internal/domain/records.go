// Package domain defines school events.
package domain

import (
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type ProgrammeSaved struct {
	ID      value.ID `json:"id" format:"uuid" maxLength:"36"`
	Version int32    `json:"version" minimum:"1" maximum:"2147483647"`
}

type ProgrammeCheck struct {
	Confirmed bool `json:"confirmed"`
}

type ProgrammeReason struct {
	Reason string `json:"reason" minLength:"1" maxLength:"300" pattern:"^[^\\x00-\\x1f]+$"`
}

type CommitteeTask struct {
	StaffID value.ID   `json:"staffId" format:"uuid" maxLength:"36"`
	Work    string     `json:"work" minLength:"1" maxLength:"120" pattern:"^[^\\x00-\\x1f]+$"`
	Due     value.Date `json:"due" format:"date" maxLength:"10"`
}

type ProgrammeDraft struct {
	CalendarID      value.ID        `json:"calendarId" format:"uuid" maxLength:"36"`
	CalendarVersion int32           `json:"calendarVersion" minimum:"1" maximum:"2147483647"`
	Venue           string          `json:"venue" minLength:"1" maxLength:"120" pattern:"^[^\\x00-\\x1f]+$"`
	Proposal        string          `json:"proposal" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]+$"`
	Capacity        int32           `json:"capacity" minimum:"1" maximum:"10000"`
	Funding         string          `json:"funding" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]+$"`
	Budget          value.Rupiah    `json:"budget" minimum:"0" maximum:"9007199254740991"`
	Tasks           []CommitteeTask `json:"tasks" nullable:"false" maxItems:"100" minItems:"1"`
}

type ProgrammeReport struct {
	Spent     value.Rupiah `json:"spent" minimum:"0" maximum:"9007199254740991"`
	Evidence  string       `json:"evidence" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]+$"`
	Results   string       `json:"results" minLength:"1" maxLength:"600" pattern:"^[^\\x00-\\x1f]+$"`
	Obstacles string       `json:"obstacles" minLength:"1" maxLength:"400" pattern:"^[^\\x00-\\x1f]+$"`
	Next      string       `json:"next" minLength:"1" maxLength:"400" pattern:"^[^\\x00-\\x1f]+$"`
}

type TaskProgress struct {
	Index int32 `json:"index" minimum:"0" maximum:"99"`
	Done  bool  `json:"done"`
}

type SeatRequest struct {
	StudentID  *value.ID `json:"studentId,omitempty" nullable:"false" format:"uuid" maxLength:"36"`
	GuardianID *value.ID `json:"guardianId,omitempty" nullable:"false" format:"uuid" maxLength:"36"`
	Slip       *string   `json:"slip,omitempty" nullable:"false" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]+$"`
	Signed     bool      `json:"signed"`
	Ticket     *string   `json:"ticket,omitempty" nullable:"false" minLength:"1" maxLength:"60" pattern:"^[^\\x00-\\x1f]+$"`
}

type SeatChange struct {
	SeatID value.ID `json:"seatId" format:"uuid" maxLength:"36"`
}

type SeatMark struct {
	SeatID  value.ID `json:"seatId" format:"uuid" maxLength:"36"`
	Present bool     `json:"present"`
}

type ProgrammeHead struct {
	ID       value.ID   `json:"id" format:"uuid" maxLength:"36"`
	Version  int32      `json:"version" minimum:"1" maximum:"2147483647"`
	Title    string     `json:"title" minLength:"1" maxLength:"120" pattern:"^[^\\x00-\\x1f]+$"`
	StartsOn value.Date `json:"startsOn" format:"date" maxLength:"10"`
	EndsOn   value.Date `json:"endsOn" format:"date" maxLength:"10"`
	Stage    string     `json:"stage" enum:"draft,open,cancelled,reported" maxLength:"9"`
	Seats    int32      `json:"seats" minimum:"0" maximum:"10000"`
	Capacity int32      `json:"capacity" minimum:"1" maximum:"10000"`
}

type ProgrammeSeat struct {
	ID        value.ID  `json:"id" format:"uuid" maxLength:"36"`
	StudentID *value.ID `json:"studentId,omitempty" nullable:"false" format:"uuid" maxLength:"36"`
	Pupil     *string   `json:"pupil,omitempty" nullable:"false" minLength:"1" maxLength:"240" pattern:"^[^\\x00-\\x1f]+$"`
	Ticket    *string   `json:"ticket,omitempty" nullable:"false" minLength:"1" maxLength:"60" pattern:"^[^\\x00-\\x1f]+$"`
	Slip      *string   `json:"slip,omitempty" nullable:"false" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]+$"`
	Status    string    `json:"status" enum:"waiting,present,absent" maxLength:"7"`
}

type ProgrammeStaff struct {
	ID   value.ID `json:"id" format:"uuid" maxLength:"36"`
	Name string   `json:"name" minLength:"1" maxLength:"240" pattern:"^[^\\x00-\\x1f]+$"`
}

type ProgrammeList struct {
	Today value.Date       `json:"today" format:"date" maxLength:"10"`
	Items []ProgrammeHead  `json:"items" nullable:"false"`
	Staff []ProgrammeStaff `json:"staff" nullable:"false"`
}

type ProgrammeDesk struct {
	Today   value.Date       `json:"today" format:"date" maxLength:"10"`
	Head    ProgrammeHead    `json:"head"`
	Plan    ProgrammeDraft   `json:"plan"`
	Done    []bool           `json:"done" nullable:"false"`
	Seats   []ProgrammeSeat  `json:"seats" nullable:"false"`
	Staff   []ProgrammeStaff `json:"staff" nullable:"false"`
	Me      value.ID         `json:"me" format:"uuid" maxLength:"36"`
	Changed bool             `json:"changed"`
	Reason  *string          `json:"reason,omitempty" nullable:"false" minLength:"1" maxLength:"300" pattern:"^[^\\x00-\\x1f]+$"`
	Report  *ProgrammeReport `json:"report,omitempty" nullable:"false"`
}
