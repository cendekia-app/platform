package domain

import (
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Kinds of deposit.
const (
	New      = "new"
	Revision = "revision"
	Earlier  = "earlier" // known before the school began to record
)

// How a deposit went.
const (
	Fluent   = "fluent"
	Hesitant = "hesitant"
	Repeat   = "repeat" // to be heard again, so the verses do not count yet
)

const daysBack = 30

// Deposit is what a pupil recited to a teacher.
type Deposit struct {
	ID, Student, Halaqah value.ID
	Staff                *value.ID // who heard it
	On                   value.Date
	Kind, Fluency, Note  string
	Range
	RecordedAt time.Time
	Voided     bool
	VoidReason string
}

func (d Deposit) adds() bool { return d.Kind != Revision && d.Fluency != Repeat }

// Heard builds a deposit from the verses a person typed (BR-001, BR-002).
func Heard(d Deposit, first, last Verse, today value.Date) (Deposit, error) {
	d.Note = strings.TrimSpace(d.Note)
	d.Range = Range{First: first.Position(), Last: last.Position()}
	switch {
	case d.First == 0:
		return d, &FieldError{"body.first", "Ayat ini tidak ada di surah itu"}
	case d.Last == 0:
		return d, &FieldError{"body.last", "Ayat ini tidak ada di surah itu"}
	case d.Last < d.First:
		return d, &FieldError{"body.last", "Ayat terakhir tidak boleh sebelum ayat pertama"}
	case d.Kind == Earlier && d.Fluency == Repeat:
		return d, &FieldError{"body.fluency", "Hafalan sebelumnya tidak bisa ditandai Ulang"}
	case today.Before(d.On):
		return d, ErrClosedDay
	case d.Kind != Earlier && d.On.Before(today.AddDays(-daysBack)):
		return d, ErrClosedDay
	}
	return d, nil
}

// SameAs reports whether a repeated request records the same deposit.
func (d Deposit) SameAs(o Deposit) bool {
	return d.Student == o.Student && d.On == o.On && d.Kind == o.Kind && d.Fluency == o.Fluency && d.Range == o.Range && d.Note == o.Note
}

// Exam is a test of whole juz in one sitting. It never changes what counts as memorised (BR-005).
type Exam struct {
	ID, Student, Halaqah value.ID
	Staff                *value.ID
	On                   value.Date
	FirstJuz, LastJuz    int32
	Mark                 int32
	Passed               bool
	Note                 string
	RecordedAt           time.Time
	Voided               bool
	VoidReason           string
}

// Clean trims the note and refuses a day or juz that cannot be.
func (e Exam) Clean(today value.Date) (Exam, error) {
	e.Note = strings.TrimSpace(e.Note)
	switch {
	case e.FirstJuz < 1 || e.LastJuz > Juz || e.LastJuz < e.FirstJuz:
		return e, &FieldError{"body.lastJuz", "Juz terakhir tidak boleh sebelum juz pertama"}
	case e.Mark < 0 || e.Mark > 100:
		return e, &FieldError{"body.mark", "Nilai antara 0 dan 100"}
	case today.Before(e.On) || e.On.Before(today.AddDays(-daysBack)):
		return e, ErrClosedDay
	}
	return e, nil
}

// SameAs reports whether a repeated request records the same exam.
func (e Exam) SameAs(o Exam) bool {
	return e.Student == o.Student && e.On == o.On && e.FirstJuz == o.FirstJuz && e.LastJuz == o.LastJuz && e.Mark == o.Mark && e.Passed == o.Passed && e.Note == o.Note
}

// VoidText is the reason a record is taken back.
func VoidText(reason string) (string, error) {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return "", &FieldError{"body.reason", "Isi alasannya"}
	}
	return reason, nil
}
