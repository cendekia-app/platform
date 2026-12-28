// Package domain owns the route, its roster and the head count on each trip.
package domain

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type ShuttleSaved struct {
	ID      value.ID `json:"id" format:"uuid" maxLength:"36"`
	Version int32    `json:"version" minimum:"1" maximum:"2147483647"`
}

type ShuttleRider struct {
	StudentID value.ID `json:"studentId" format:"uuid" maxLength:"36"`
	Stop      string   `json:"stop" minLength:"1" maxLength:"80" pattern:"^[^\\x00-\\x1f]+$"`
}

type ShuttlePlan struct {
	Provider     string         `json:"provider" enum:"school,hired,municipal" maxLength:"9"`
	Label        string         `json:"label" minLength:"1" maxLength:"80" pattern:"^[^\\x00-\\x1f]+$"`
	Plate        string         `json:"plate" minLength:"1" maxLength:"16" pattern:"^[^\\x00-\\x1f]+$"`
	Seats        int32          `json:"seats" minimum:"1" maximum:"100"`
	DriverID     value.ID       `json:"driverId" format:"uuid" maxLength:"36"`
	AttendantID  value.ID       `json:"attendantId" format:"uuid" maxLength:"36"`
	Registration value.Date     `json:"registration" format:"date" maxLength:"10"`
	Inspection   value.Date     `json:"inspection" format:"date" maxLength:"10"`
	Licence      value.Date     `json:"licence" format:"date" maxLength:"10"`
	Riders       []ShuttleRider `json:"riders" minItems:"1" maxItems:"100" nullable:"false"`
	Archived     bool           `json:"archived"`
}

type ShuttleDeparture struct {
	Direction string `json:"direction" enum:"school,home" maxLength:"6"`
}

type RiderMark struct {
	StudentID value.ID  `json:"studentId" format:"uuid" maxLength:"36"`
	Event     string    `json:"event" enum:"board,alight,absent,reset" maxLength:"6"`
	Observed  time.Time `json:"observed" maxLength:"35"`
}

type ShuttleCheck struct {
	Swept bool `json:"swept"`
}

type Riding struct {
	StudentID value.ID   `json:"studentId" format:"uuid" maxLength:"36"`
	Aboard    *time.Time `json:"aboard,omitempty" nullable:"false" maxLength:"35"`
	Alighted  *time.Time `json:"alighted,omitempty" nullable:"false" maxLength:"35"`
	Absent    bool       `json:"absent"`
}

type ShuttleTrip struct {
	ShuttleDeparture
	ID       value.ID   `json:"id" format:"uuid" maxLength:"36"`
	Day      value.Date `json:"day" format:"date" maxLength:"10"`
	Began    time.Time  `json:"began" maxLength:"35"`
	Finished *time.Time `json:"finished,omitempty" nullable:"false" maxLength:"35"`
	Roll     []Riding   `json:"roll" nullable:"false" maxItems:"100"`
}

type ShuttleRoute struct {
	ShuttleSaved
	Plan ShuttlePlan  `json:"plan"`
	Trip *ShuttleTrip `json:"trip,omitempty" nullable:"false"`
}

type ShuttlePerson struct {
	ID   value.ID `json:"id" format:"uuid" maxLength:"36"`
	Name string   `json:"name" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1f]+$"`
}

type ShuttleList struct {
	Day    value.Date      `json:"day" format:"date" maxLength:"10"`
	Items  []ShuttleRoute  `json:"items" nullable:"false"`
	Staff  []ShuttlePerson `json:"staff" nullable:"false"`
	Pupils []ShuttlePerson `json:"pupils" nullable:"false"`
}

type RiderGroup struct {
	ShuttleSaved
	Label  string          `json:"label" maxLength:"80" pattern:"^[^\\x00-\\x1f]*$"`
	Pupils []ShuttlePerson `json:"pupils" nullable:"false" maxItems:"100"`
}

type RiderList struct {
	Items []RiderGroup `json:"items" nullable:"false"`
}

type ChildJourney struct {
	ShuttleDeparture
	Day      value.Date `json:"day" format:"date" maxLength:"10"`
	Aboard   *time.Time `json:"aboard,omitempty" nullable:"false" maxLength:"35"`
	Alighted *time.Time `json:"alighted,omitempty" nullable:"false" maxLength:"35"`
	Absent   bool       `json:"absent"`
}

type ChildJourneys struct {
	Items []ChildJourney `json:"items" nullable:"false" maxItems:"12"`
}
