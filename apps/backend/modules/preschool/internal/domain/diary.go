package domain

import (
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// DiaryDaysBack is how long a class day can still be written (BR-007).
const DiaryDaysBack = 7

// ChildNote is what the teacher tells one child's guardians. Meal and Mood are empty when not filled in.
type ChildNote struct {
	Student          value.ID
	Note, Meal, Mood string
}

// ClassDay is the day of a class. Version 0 means nobody has written it yet.
type ClassDay struct {
	ID, Class value.ID
	Day       value.Date
	Activity  string
	Sent      *time.Time
	UpdatedAt time.Time
	Version   int32
	Notes     []ChildNote
}

// CanWrite reports whether a class day may still change.
func CanWrite(day, today value.Date) bool {
	return !today.Before(day) && !day.Before(today.AddDays(-DiaryDaysBack))
}

// Write replaces the text and the notes. Every pupil gets a row, because the rows decide whose guardians read the day.
// A day that was sent stays sent.
func (d ClassDay) Write(activity string, notes []ChildNote, pupils []value.ID, send bool, now time.Time) (ClassDay, error) {
	d.Activity = strings.TrimSpace(activity)
	if (send || d.Sent != nil) && d.Activity == "" {
		return d, &FieldError{"body.activity", "Isi kegiatan rombel sebelum dikirim"}
	}
	given := make(map[value.ID]ChildNote, len(notes))
	for _, n := range notes {
		n.Note = strings.TrimSpace(n.Note)
		given[n.Student] = n
	}
	d.Notes = make([]ChildNote, len(pupils))
	for i, id := range pupils {
		d.Notes[i] = given[id]
		d.Notes[i].Student = id
		delete(given, id)
	}
	if len(given) > 0 {
		return d, ErrNotFound
	}
	if send && d.Sent == nil {
		d.Sent = &now
	}
	d.UpdatedAt = now
	d.Version++
	return d, nil
}

// SentDay is a class day as a guardian reads it.
type SentDay struct {
	Day                        value.Date
	Activity, Note, Meal, Mood string
	UpdatedAt                  time.Time
}
