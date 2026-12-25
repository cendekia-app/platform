package domain

import (
	"slices"
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Kinds of deposit.
const (
	New      = "new"
	Revision = "revision"
	Earlier  = "earlier" // known before the school began to record
	Reading  = "reading" // read from a book or the Quran, not by heart
)

// How a deposit went.
const (
	Fluent   = "fluent"
	Hesitant = "hesitant"
	Repeat   = "repeat" // to be heard again, so the verses do not count yet
)

const daysBack = 30

// Deposit is what a pupil recited to a teacher: verses, or pages of a book they read from.
type Deposit struct {
	ID, Student, Halaqah value.ID
	Staff                *value.ID // who heard it
	On                   value.Date
	Kind, Fluency, Note  string
	Range                // empty when pages were read
	Pages                *Pages
	RecordedAt           time.Time
	Voided               bool
	VoidReason           string
}

func (d Deposit) adds() bool {
	return (d.Kind == New || d.Kind == Earlier) && d.Fluency != Repeat
}

// Passage is verses as a person types them.
type Passage struct{ First, Last Verse }

func (p Passage) verses(field string) (Range, error) {
	r := Range{First: p.First.Position(), Last: p.Last.Position()}
	switch {
	case r.First == 0:
		return r, &FieldError{field + ".first", "Ayat ini tidak ada di surah itu"}
	case r.Last == 0:
		return r, &FieldError{field + ".last", "Ayat ini tidak ada di surah itu"}
	case r.Last < r.First:
		return r, &FieldError{field + ".last", "Ayat terakhir tidak boleh sebelum ayat pertama"}
	}
	return r, nil
}

// Heard builds a deposit from the verses or the pages a person typed (BR-001, BR-002, BR-007).
func Heard(d Deposit, verses *Passage, books []Book, today value.Date) (Deposit, error) {
	d.Note = strings.TrimSpace(d.Note)
	if err := d.setText(verses, books); err != nil {
		return d, err
	}
	switch {
	case d.Kind == Earlier && d.Fluency == Repeat:
		return d, &FieldError{"body.fluency", "Hafalan sebelumnya tidak bisa ditandai Ulang"}
	case today.Before(d.On):
		return d, ErrClosedDay
	case d.Kind != Earlier && d.On.Before(today.AddDays(-daysBack)):
		return d, ErrClosedDay
	}
	return d, nil
}

func (d *Deposit) setText(verses *Passage, books []Book) (err error) {
	switch {
	case verses != nil && d.Pages != nil:
		return &FieldError{"body.pages", "Isi ayat atau halaman, tidak keduanya"}
	case verses != nil:
		d.Range, err = verses.verses("body.verses")
		return err
	case d.Pages == nil:
		return &FieldError{"body.verses", "Isi ayatnya"}
	case d.Kind != Reading:
		return &FieldError{"body.pages", "Halaman buku hanya untuk membaca"}
	}
	return d.Pages.check(books)
}

// SameAs reports whether a repeated request records the same deposit.
func (d Deposit) SameAs(o Deposit) bool {
	return d.Student == o.Student && d.On == o.On && d.Kind == o.Kind && d.Fluency == o.Fluency && d.Range == o.Range && same(d.Pages, o.Pages) && d.Note == o.Note
}

func same[T comparable](a, b *T) bool { return a == b || a != nil && b != nil && *a == *b }

// Exam is a test in one sitting: of whole juz, which never changes what counts as memorised (BR-005), or of a book, which
// lets the pupil go on to the next one (BR-008).
type Exam struct {
	ID, Student, Halaqah value.ID
	Staff                *value.ID
	On                   value.Date
	Book                 *value.ID // empty for juz
	FirstJuz, LastJuz    int32     // 0 for a book
	Mark                 int32
	Passed               bool
	Note                 string
	RecordedAt           time.Time
	Voided               bool
	VoidReason           string
}

// Clean trims the note and refuses a day, a juz or a book that cannot be.
func (e Exam) Clean(books []Book, today value.Date) (Exam, error) {
	e.Note = strings.TrimSpace(e.Note)
	switch {
	case (e.Book == nil) == (e.FirstJuz == 0 && e.LastJuz == 0):
		return e, &FieldError{"body.juz", "Pilih juz atau buku yang diuji"}
	case e.Book != nil && !slices.ContainsFunc(books, func(b Book) bool { return b.ID == *e.Book && !b.Archived }):
		return e, &FieldError{"body.bookId", "Pilih buku dari daftar sekolah"}
	case e.Book == nil && (e.FirstJuz < 1 || e.LastJuz > Juz || e.LastJuz < e.FirstJuz):
		return e, &FieldError{"body.juz", "Juz terakhir tidak boleh sebelum juz pertama"}
	case e.Mark < 0 || e.Mark > 100:
		return e, &FieldError{"body.mark", "Nilai antara 0 dan 100"}
	case today.Before(e.On) || e.On.Before(today.AddDays(-daysBack)):
		return e, ErrClosedDay
	}
	return e, nil
}

// SameAs reports whether a repeated request records the same exam.
func (e Exam) SameAs(o Exam) bool {
	return e.Student == o.Student && e.On == o.On && same(e.Book, o.Book) && e.FirstJuz == o.FirstJuz && e.LastJuz == o.LastJuz && e.Mark == o.Mark && e.Passed == o.Passed && e.Note == o.Note
}

// VoidText is the reason a record is taken back.
func VoidText(reason string) (string, error) {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return "", &FieldError{"body.reason", "Isi alasannya"}
	}
	return reason, nil
}
