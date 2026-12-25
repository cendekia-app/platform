package domain

import (
	"slices"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

const (
	maxBooks = 40
	maxPages = 700
)

// Book is a volume pupils learn to read from, such as the first book of Wafa. A school keeps them in order.
type Book struct {
	ID       value.ID
	Name     string
	Pages    int32
	Archived bool // no longer in the school's list
}

// Pages are those of a book that a pupil read.
type Pages struct {
	Book        value.ID
	First, Last int32
}

// CleanBooks trims the names and refuses a list a teacher could not choose from.
func CleanBooks(books []Book) ([]Book, error) {
	if len(books) > maxBooks {
		return nil, &FieldError{"body.books", "Paling banyak 40 buku"}
	}
	seen := map[string]bool{}
	out := make([]Book, len(books))
	for i, b := range books {
		b.Name = strings.Join(strings.Fields(b.Name), " ")
		name := strings.ToLower(b.Name)
		switch {
		case b.Name == "":
			return nil, &FieldError{"body.books", "Isi nama setiap buku"}
		case seen[name] || b.ID != (value.ID{}) && slices.ContainsFunc(out[:i], func(o Book) bool { return o.ID == b.ID }):
			return nil, &FieldError{"body.books", "Ada dua buku dengan nama yang sama"}
		case b.Pages < 1 || b.Pages > maxPages:
			return nil, &FieldError{"body.books", "Jumlah halaman antara 1 dan 700"}
		}
		seen[name], out[i] = true, b
	}
	return out, nil
}

func (p Pages) check(books []Book) error {
	i := slices.IndexFunc(books, func(b Book) bool { return b.ID == p.Book && !b.Archived })
	switch {
	case i < 0:
		return &FieldError{"body.pages.bookId", "Pilih buku dari daftar sekolah"}
	case p.First < 1 || p.First > books[i].Pages:
		return &FieldError{"body.pages.first", "Halaman ini tidak ada di buku itu"}
	case p.Last > books[i].Pages:
		return &FieldError{"body.pages.last", "Halaman ini tidak ada di buku itu"}
	case p.Last < p.First:
		return &FieldError{"body.pages.last", "Halaman terakhir tidak boleh sebelum halaman pertama"}
	}
	return nil
}

// Place is where a pupil goes on reading: a page of a book, or a verse of the Quran.
type Place struct {
	Book    *value.ID
	Page    int32
	Verse   *Verse
	TestDue bool // the book is read to its end and the test for the next one is not passed
}

// ReadOn finds the last time a pupil read and where they go on. Books are in the school's order, archived ones included.
// A pupil leaves a book by passing its test, also one they took before they ever read here (BR-008), or when the school
// no longer reads it.
func ReadOn(deposits []Deposit, exams []Exam, books []Book) (*Deposit, Place) {
	last := newest(deposits, func(d Deposit) bool { return d.Kind == Reading && !d.Voided })
	passed, tested := passedBooks(exams)
	switch {
	case passed != nil && (last == nil || newer(passed.On, passed.RecordedAt, last.On, last.RecordedAt)):
		return last, bookAfter(books, *passed.Book)
	case last == nil:
		return nil, firstOf(books)
	case last.Pages == nil:
		return last, Place{Verse: new(VerseAt(goesOn(*last)))}
	}
	pages, place := *last.Pages, Place{Book: &last.Pages.Book}
	size, listed := pagesOf(books, pages.Book)
	switch {
	case !listed || tested[pages.Book] && last.Fluency != Repeat && pages.Last >= size:
		place = bookAfter(books, pages.Book)
	case last.Fluency == Repeat:
		place.Page = pages.First
	case pages.Last < size:
		place.Page = pages.Last + 1
	default:
		place.Page, place.TestDue = pages.Last, true
	}
	return last, place
}

// passedBooks are the books whose test the pupil passed, and the newest of those tests.
func passedBooks(exams []Exam) (*Exam, map[value.ID]bool) {
	var last *Exam
	passed := map[value.ID]bool{}
	for i := range exams {
		e := &exams[i]
		if e.Book == nil || !e.Passed || e.Voided {
			continue
		}
		passed[*e.Book] = true
		if last == nil || newer(e.On, e.RecordedAt, last.On, last.RecordedAt) {
			last = e
		}
	}
	return last, passed
}

// goesOn starts again after the last verse of the Quran.
func goesOn(d Deposit) int32 {
	if d.Fluency == Repeat {
		return d.First
	}
	return d.Last%AllVerses + 1
}

// pagesOf is the size of a book, and whether the school still reads it.
func pagesOf(books []Book, id value.ID) (int32, bool) {
	i := slices.IndexFunc(books, func(b Book) bool { return b.ID == id && !b.Archived })
	if i < 0 {
		return 0, false
	}
	return books[i].Pages, true
}

// bookAfter is the next book of the list, or the Quran itself after the last one.
func bookAfter(books []Book, id value.ID) Place {
	i := slices.IndexFunc(books, func(b Book) bool { return b.ID == id })
	return firstOf(books[i+1:])
}

func firstOf(books []Book) Place {
	for _, b := range books {
		if !b.Archived {
			return Place{Book: &b.ID, Page: 1}
		}
	}
	return Place{Verse: &Verse{Surah: 1, Ayah: 1}}
}
