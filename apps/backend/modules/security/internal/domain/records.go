// Package domain defines school gate records.
package domain

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type GateSaved struct {
	ID      value.ID `json:"id" format:"uuid" maxLength:"36"`
	Version int32    `json:"version" minimum:"1" maximum:"2147483647"`
}

type GateOfficer struct {
	ID       value.ID `json:"id" format:"uuid" maxLength:"36"`
	Name     string   `json:"name" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1f]+$"`
	Eligible bool     `json:"eligible"`
}

type GateDuty struct {
	OfficerID value.ID   `json:"officerId" format:"uuid" maxLength:"36"`
	Day       value.Date `json:"day" format:"date" maxLength:"10"`
	Start     int32      `json:"start" minimum:"0" maximum:"1439"`
	End       int32      `json:"end" minimum:"1" maximum:"1440"`
}

type GateConfirm struct {
	Confirmed bool `json:"confirmed"`
}

type GateVisit struct {
	Name     string   `json:"name" minLength:"1" maxLength:"120" pattern:"^[^\\x00-\\x1f]+$"`
	HostID   value.ID `json:"hostId" format:"uuid" maxLength:"36"`
	Purpose  string   `json:"purpose" enum:"meeting,delivery,service,other" maxLength:"8"`
	Expected bool     `json:"expected"`
}

type GateLeave struct {
	StudentID  value.ID `json:"studentId" format:"uuid" maxLength:"36"`
	GuardianID value.ID `json:"guardianId" format:"uuid" maxLength:"36"`
	Name       string   `json:"name" minLength:"1" maxLength:"120" pattern:"^[^\\x00-\\x1f]+$"`
	Authorised bool     `json:"authorised"`
}

type GateCheck struct {
	Name    string `json:"name" minLength:"1" maxLength:"120" pattern:"^[^\\x00-\\x1f]+$"`
	Checked bool   `json:"checked"`
}

type GateIncident struct {
	Category string `json:"category" enum:"hazard,access,damage,other" maxLength:"6"`
	Place    string `json:"place" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]+$"`
	Action   string `json:"action" minLength:"1" maxLength:"500" pattern:"^[^\\x00-\\x1f]+$"`
}

type GateResponse struct {
	FollowUp string `json:"followUp" minLength:"1" maxLength:"500" pattern:"^[^\\x00-\\x1f]+$"`
}

type GateEntry struct {
	ID         value.ID      `json:"id" format:"uuid" maxLength:"36"`
	Version    int32         `json:"version" minimum:"1" maximum:"2147483647"`
	Opened     time.Time     `json:"opened" maxLength:"35"`
	OfficerID  value.ID      `json:"officerId" format:"uuid" maxLength:"36"`
	Duty       *GateDuty     `json:"duty,omitempty" nullable:"false"`
	HostID     *value.ID     `json:"hostId,omitempty" nullable:"false" format:"uuid" maxLength:"36"`
	Purpose    *string       `json:"purpose,omitempty" nullable:"false" enum:"meeting,delivery,service,other" maxLength:"8"`
	Incident   *GateIncident `json:"incident,omitempty" nullable:"false"`
	StudentID  *value.ID     `json:"studentId,omitempty" nullable:"false" format:"uuid" maxLength:"36"`
	GuardianID *value.ID     `json:"guardianId,omitempty" nullable:"false" format:"uuid" maxLength:"36"`
	Closed     *time.Time    `json:"closed,omitempty" nullable:"false" maxLength:"35"`
	ClosedBy   *value.ID     `json:"closedBy,omitempty" nullable:"false" format:"uuid" maxLength:"36"`
	Outcome    *string       `json:"outcome,omitempty" nullable:"false" enum:"cancelled,left,resolved" maxLength:"9"`
	FollowUp   *string       `json:"followUp,omitempty" nullable:"false" minLength:"1" maxLength:"500" pattern:"^[^\\x00-\\x1f]+$"`
}

type GateRow struct {
	Record  GateEntry `json:"record"`
	Name    *string   `json:"name,omitempty" nullable:"false" minLength:"1" maxLength:"120" pattern:"^[^\\x00-\\x1f]+$"`
	Student *string   `json:"student,omitempty" nullable:"false" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1f]+$"`
}

type GateBook struct {
	Today     value.Date    `json:"today" format:"date" maxLength:"10"`
	Now       time.Time     `json:"now" maxLength:"35"`
	OnDuty    bool          `json:"onDuty"`
	Office    bool          `json:"office"`
	Preschool bool          `json:"preschool"`
	Officers  []GateOfficer `json:"officers" nullable:"false"`
	Rows      []GateRow     `json:"rows" nullable:"false"`
}
