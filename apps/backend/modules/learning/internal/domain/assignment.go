package domain

import (
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// What became of one pupil's work.
const (
	HandedIn = "handed_in"
	Late     = "late"
	Missing  = "missing"
	Excused  = "excused"
)

// Assignment is work given to one class.
type Assignment struct {
	ID, Teaching, Class, Semester value.ID
	Title, Topic, Instructions    string
	GivenOn, DueOn                value.Date
	Scored                        bool
	// Recorded stays true after the last record is cleared: from the first one on, nobody can discard the assignment.
	Recorded    bool
	CreatedAt   time.Time
	Version     int32
	SentVersion *int32
	SentAt      *time.Time
}

// Clean trims the texts and checks the days against the semester.
func (a Assignment) Clean(first, last value.Date) (Assignment, error) {
	a.Title, a.Topic, a.Instructions = strings.TrimSpace(a.Title), strings.TrimSpace(a.Topic), strings.TrimSpace(a.Instructions)
	switch {
	case a.Title == "":
		return a, &FieldError{"body.title", "Isi nama tugas"}
	case a.Topic == "":
		return a, &FieldError{"body.topic", "Isi materi yang dinilai"}
	case a.GivenOn.Before(first) || a.GivenOn.After(last):
		return a, &FieldError{"body.givenOn", "Tanggal pemberian di luar semester ini"}
	case a.DueOn.Before(a.GivenOn):
		return a, &FieldError{"body.dueOn", "Batas pengumpulan mendahului tanggal pemberian"}
	case a.DueOn.After(last):
		return a, &FieldError{"body.dueOn", "Batas pengumpulan di luar semester ini"}
	}
	return a, nil
}

// Work is what a teacher recorded for one pupil. An empty state means nothing yet.
type Work struct {
	Student value.ID
	State   string
	Score   *int32
}

// Accept checks a record against the assignment.
func (a Assignment) Accept(w Work) error {
	switch {
	case w.Score == nil:
		return nil
	case !a.Scored:
		return ErrUnscored
	case w.State == "":
		return &FieldError{"body.items", "Pilih status pengumpulan untuk murid yang diberi nilai"}
	case w.State == Excused:
		return &FieldError{"body.items", "Murid yang dibebaskan tidak diberi nilai"}
	case *w.Score < 0 || *w.Score > 100:
		return &FieldError{"body.items", "Nilai harus 0 sampai 100"}
	}
	return nil
}

// Done tells whether nothing is left to record. Work that never came in needs no score: only a teacher decides on a zero.
func (a Assignment) Done(w Work) bool {
	switch w.State {
	case Missing, Excused:
		return true
	case HandedIn, Late:
		return !a.Scored || w.Score != nil
	}
	return false
}
