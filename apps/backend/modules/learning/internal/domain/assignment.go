package domain

import (
	"strings"
	"time"
	"unicode/utf8"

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
	OnScreen    bool // pupils may hand in on screen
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
	Note    string // for the pupil
}

const (
	longestAnswer = 10000
	longestNote   = 500
)

// Answer is the text a pupil handed in on screen.
type Answer struct {
	Text string
	At   time.Time
}

func NewAnswer(text string, at time.Time) (Answer, error) {
	text = strings.TrimSpace(strings.ReplaceAll(text, "\r\n", "\n"))
	switch {
	case text == "":
		return Answer{}, &FieldError{"body.text", "Tulis jawabannya dulu"}
	case utf8.RuneCountInString(text) > longestAnswer:
		return Answer{}, &FieldError{"body.text", "Jawaban paling panjang 10.000 huruf"}
	}
	return Answer{Text: text, At: at}, nil
}

// Standing is what the teacher recorded or, before that, what follows from the work that came in on screen.
func (a Assignment) Standing(w Work, sent *Answer) Work {
	if w.State != "" || sent == nil {
		return w
	}
	w.State = HandedIn
	if value.DayOf(sent.At).After(a.DueOn) {
		w.State = Late
	}
	return w
}

// Accept checks a record against the assignment.
func (a Assignment) Accept(w Work) error {
	switch {
	case w.Note != "" && w.State == "":
		return &FieldError{"body.items", "Pilih status pengumpulan untuk murid yang diberi catatan"}
	case utf8.RuneCountInString(w.Note) > longestNote:
		return &FieldError{"body.items", "Catatan paling panjang 500 huruf"}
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
