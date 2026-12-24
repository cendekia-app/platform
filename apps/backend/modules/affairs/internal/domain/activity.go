package domain

import (
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Achiever is a pupil with the class they were in when they achieved it.
type Achiever struct {
	Student   value.ID
	ClassName string
}

// Achievement is what one or more pupils won or finished.
type Achievement struct {
	ID                             value.ID
	Title, Organiser, Level, Field string
	AchievedOn                     value.Date
	Pupils                         []Achiever
	RecordedBy                     value.ID
	CreatedAt                      time.Time
	Version                        int32
}

// Clean trims the texts and refuses a day that is still to come.
func (a Achievement) Clean(today value.Date) (Achievement, error) {
	a.Title, a.Organiser = strings.TrimSpace(a.Title), strings.TrimSpace(a.Organiser)
	if a.Title == "" {
		return a, &FieldError{"body.title", "Isi prestasi"}
	}
	if a.AchievedOn.After(today) {
		return a, &FieldError{"body.achievedOn", "Tanggal belum terjadi"}
	}
	return a, nil
}

// Club is an extracurricular activity with its weekly hours.
type Club struct {
	ID, Coach               value.ID
	Name                    string
	Weekday                 int32 // 1 is Monday
	StartsAt, EndsAt, Place string
	Archived                bool
	RecordedBy              value.ID
	Version                 int32
}

// Clean trims the texts and checks the hours. Hours are HH:MM, so they compare as text.
func (c Club) Clean() (Club, error) {
	c.Name, c.Place = strings.TrimSpace(c.Name), strings.TrimSpace(c.Place)
	if c.Name == "" {
		return c, &FieldError{"body.name", "Isi nama ekstrakurikuler"}
	}
	if c.EndsAt <= c.StartsAt {
		return c, &FieldError{"body.endsAt", "Jam selesai harus setelah jam mulai"}
	}
	return c, nil
}

// How a member took part in a meeting.
const (
	Present = "present"
	Excused = "excused"
	Absent  = "absent"
)

// Meeting is one day of a club.
type Meeting struct {
	HeldOn     value.Date
	Activity   string
	RecordedBy value.ID
	Marks      map[value.ID]string
}

// Note is what a counsellor writes after talking with a pupil.
type Note struct {
	ID, Student, Counsellor value.ID
	HeldOn                  value.Date
	Field, Text, FollowUp   string
	FollowUpOn              *value.Date
	CreatedAt               time.Time
	Version                 int32
}

// Clean trims the texts and checks the days.
func (n Note) Clean(today value.Date) (Note, error) {
	n.Text, n.FollowUp = strings.TrimSpace(n.Text), strings.TrimSpace(n.FollowUp)
	switch {
	case n.Text == "":
		return n, &FieldError{"body.note", "Isi catatan"}
	case n.HeldOn.After(today):
		return n, &FieldError{"body.heldOn", "Tanggal belum terjadi"}
	case n.FollowUpOn != nil && n.FollowUpOn.Before(n.HeldOn):
		return n, &FieldError{"body.followUpOn", "Tindak lanjut harus setelah pertemuan"}
	}
	return n, nil
}
