package domain

import (
	"errors"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// ErrSchoolEventNotFound means the unit has no such event on its calendar; a removed one reads the same.
var ErrSchoolEventNotFound = errors.New("kegiatan tidak ditemukan")

// EventKind says what a school event is, so a calendar can tell an exam week from a trip.
type EventKind string

// Kinds of school event (FR-074). Days off are not one of them: they belong to the attendance policy.
const (
	Activity EventKind = "activity"
	Exam     EventKind = "exam"
	Meeting  EventKind = "meeting"
)

const (
	maxEventTitle = 120
	maxEventNote  = 300
	maxEventDays  = 366 // the longest event covers one year
)

// EventDetails is what a person fills in for a school event.
type EventDetails struct {
	Title  string
	Kind   EventKind
	Period Period
	Note   string // free text such as the hour and the place; may be empty
}

// SchoolEvent is one entry on the unit's calendar.
type SchoolEvent struct {
	ID value.ID
	EventDetails
	Removed bool
	Version int32
}

// NewSchoolEvent checks the details and returns the event with version 1 (FR-074).
func NewSchoolEvent(details EventDetails) (SchoolEvent, error) {
	checked, err := details.checked()
	if err != nil {
		return SchoolEvent{}, err
	}
	return SchoolEvent{ID: value.NewID(), EventDetails: checked, Version: 1}, nil
}

// Change replaces the event's details.
func (e SchoolEvent) Change(version int32, details EventDetails) (SchoolEvent, error) {
	if err := e.editable(version); err != nil {
		return SchoolEvent{}, err
	}
	checked, err := details.checked()
	if err != nil {
		return SchoolEvent{}, err
	}
	e.EventDetails = checked
	e.Version++
	return e, nil
}

// Remove takes the event off the calendar; its row stays for the audit trail.
func (e SchoolEvent) Remove(version int32) (SchoolEvent, error) {
	if err := e.editable(version); err != nil {
		return SchoolEvent{}, err
	}
	e.Removed = true
	e.Version++
	return e, nil
}

func (e SchoolEvent) editable(version int32) error {
	if e.Removed {
		return ErrSchoolEventNotFound
	}
	if version != e.Version {
		return ErrVersionMismatch
	}
	return nil
}

func (d EventDetails) checked() (EventDetails, error) {
	d.Title, d.Note = strings.TrimSpace(d.Title), strings.TrimSpace(d.Note)
	hasControl := func(s string) bool { return strings.IndexFunc(s, unicode.IsControl) >= 0 }
	switch {
	case d.Title == "" || utf8.RuneCountInString(d.Title) > maxEventTitle || hasControl(d.Title):
		return EventDetails{}, &FieldError{Location: "body.title", Message: "Isi nama kegiatan, paling banyak 120 karakter"}
	case !slices.Contains([]EventKind{Activity, Exam, Meeting}, d.Kind):
		return EventDetails{}, &FieldError{Location: "body.kind", Message: "Pilih jenis kegiatan"}
	case utf8.RuneCountInString(d.Note) > maxEventNote || hasControl(d.Note):
		return EventDetails{}, &FieldError{Location: "body.note", Message: "Keterangan paling banyak 300 karakter dalam satu baris"}
	case d.Period.End.Before(d.Period.Start):
		return EventDetails{}, &FieldError{Location: "body.endsOn", Message: "Tanggal selesai tidak boleh sebelum tanggal mulai"}
	case !d.Period.End.Before(d.Period.Start.AddDays(maxEventDays)):
		return EventDetails{}, &FieldError{Location: "body.endsOn", Message: "Satu kegiatan paling lama satu tahun"}
	}
	return d, nil
}
