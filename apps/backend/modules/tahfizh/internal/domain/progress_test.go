package domain_test

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/tahfizh/internal/domain"
)

var today = value.DateFromUTC(time.Date(2027, 1, 20, 0, 0, 0, 0, time.UTC))

func TestMushaf(t *testing.T) {
	t.Parallel()
	if domain.AllVerses != 6236 {
		t.Fatalf("verses = %d, want 6236", domain.AllVerses)
	}
	next := int32(1)
	for juz := int32(1); juz <= domain.Juz; juz++ {
		r := domain.JuzRange(juz)
		if r.First != next || r.Last < r.First {
			t.Fatalf("juz %d runs from %d to %d, want it to start at %d", juz, r.First, r.Last, next)
		}
		next = r.Last + 1
	}
	if next != domain.AllVerses+1 {
		t.Fatalf("juz end at %d", next-1)
	}
	for _, c := range []struct {
		juz  int32
		last domain.Verse
	}{{3, domain.Verse{Surah: 3, Ayah: 91}}, {6, domain.Verse{Surah: 5, Ayah: 82}}, {10, domain.Verse{Surah: 9, Ayah: 93}}, {19, domain.Verse{Surah: 27, Ayah: 59}}, {20, domain.Verse{Surah: 29, Ayah: 44}}, {22, domain.Verse{Surah: 36, Ayah: 21}}} {
		if got := domain.VerseAt(domain.JuzRange(c.juz).Last); got != c.last {
			t.Errorf("juz %d ends at %s, want %s as printed in the MSI", c.juz, got, c.last)
		}
	}
}

// AC-002
func TestHeard(t *testing.T) {
	t.Parallel()
	v := func(surah, ayah int32) domain.Verse { return domain.Verse{Surah: surah, Ayah: ayah} }
	for name, c := range map[string]struct {
		first, last domain.Verse
		on          value.Date
		kind        string
		field       string
		err         error
	}{
		"one surah":                {first: v(112, 1), last: v(112, 4)},
		"several surahs":           {first: v(78, 1), last: v(114, 6)},
		"verse 8 of Al-Fatihah":    {first: v(1, 1), last: v(1, 8), field: "body.verses.last"},
		"surah 115":                {first: v(115, 1), last: v(115, 1), field: "body.verses.first"},
		"backwards":                {first: v(2, 10), last: v(2, 9), field: "body.verses.last"},
		"tomorrow":                 {first: v(1, 1), last: v(1, 7), on: today.AddDays(1), err: domain.ErrClosedDay},
		"30 days ago":              {first: v(1, 1), last: v(1, 7), on: today.AddDays(-30)},
		"31 days ago":              {first: v(1, 1), last: v(1, 7), on: today.AddDays(-31), err: domain.ErrClosedDay},
		"known for a year already": {first: v(1, 1), last: v(1, 7), on: today.AddDays(-400), kind: domain.Earlier},
	} {
		if c.on.IsZero() {
			c.on = today
		}
		if c.kind == "" {
			c.kind = domain.New
		}
		_, err := domain.Heard(domain.Deposit{On: c.on, Kind: c.kind, Fluency: domain.Fluent}, &domain.Passage{First: c.first, Last: c.last}, nil, today)
		var field *domain.FieldError
		switch {
		case c.field != "" && (!errors.As(err, &field) || field.Field != c.field):
			t.Errorf("%s: error = %v, want one at %s", name, err, c.field)
		case c.field == "" && !errors.Is(err, c.err):
			t.Errorf("%s: error = %v, want %v", name, err, c.err)
		}
	}
}

func TestSum(t *testing.T) {
	t.Parallel()
	juz30 := domain.JuzRange(30)
	got := domain.Sum([]domain.Deposit{
		{On: today.AddDays(-3), Kind: domain.New, Fluency: domain.Fluent, Range: juz30},
		{On: today.AddDays(-1), Kind: domain.Revision, Fluency: domain.Repeat, Range: juz30},
	})
	if got.Complete != 1 || got.Verses != 564 || *got.Next != (domain.Verse{Surah: 77, Ayah: 1}) {
		t.Fatalf("juz 30 gives %d juz, %d verses, next %v", got.Complete, got.Verses, got.Next)
	}
	if got.Last.Kind != domain.Revision || got.Juz[29].Revised == nil || *got.Juz[29].Revised != today.AddDays(-1) || got.Juz[28].Revised != nil {
		t.Fatalf("last = %+v, revised = %v", got.Last, got.Juz[29].Revised)
	}
	first := domain.Range{First: domain.Verse{Surah: 2, Ayah: 1}.Position(), Last: domain.Verse{Surah: 2, Ayah: 5}.Position()}
	if next := domain.Sum([]domain.Deposit{{On: today, Kind: domain.New, Fluency: domain.Hesitant, Range: first}}).Next; *next != (domain.Verse{Surah: 2, Ayah: 6}) {
		t.Fatalf("next = %s, want 2:6", next)
	}
	if next := domain.Sum([]domain.Deposit{{On: today, Kind: domain.New, Fluency: domain.Repeat, Range: first}}).Next; *next != (domain.Verse{Surah: 2, Ayah: 1}) {
		t.Fatalf("next = %s, want 2:1 again", next)
	}
}

// A pupil who learns the short surahs from the back goes on with the surah before, not with one they know (BR-009).
func TestNextGoesBackThroughTheSurahs(t *testing.T) {
	t.Parallel()
	surah := func(number int32) domain.Range {
		return domain.Range{First: domain.Verse{Surah: number, Ayah: 1}.Position(), Last: domain.Verse{Surah: number, Ayah: domain.Verses[number-1]}.Position()}
	}
	var rows []domain.Deposit
	hear := func(day int, r domain.Range) domain.Verse {
		rows = append(rows, domain.Deposit{On: today.AddDays(day), Kind: domain.New, Fluency: domain.Fluent, Range: r})
		return *domain.Sum(rows).Next
	}
	if got := hear(-9, surah(114)); got != (domain.Verse{Surah: 113, Ayah: 1}) {
		t.Errorf("after An-Nas comes %s", got)
	}
	if got := hear(-8, surah(113)); got != (domain.Verse{Surah: 112, Ayah: 1}) {
		t.Errorf("after Al-Falaq comes %s", got)
	}
	half := surah(111)
	half.Last -= 2
	if got := hear(-7, half); got != (domain.Verse{Surah: 111, Ayah: 4}) {
		t.Errorf("in the middle of Al-Lahab comes %s", got)
	}
	rows = nil
	hear(-9, surah(67))
	if got := hear(-8, surah(68)); got != (domain.Verse{Surah: 69, Ayah: 1}) {
		t.Errorf("a pupil who learns forwards goes on at %s", got)
	}
}

func TestReadOn(t *testing.T) {
	t.Parallel()
	one, two := domain.Book{ID: value.NewID(), Name: "Jilid 1", Pages: 40}, domain.Book{ID: value.NewID(), Name: "Jilid 2", Pages: 30}
	old := domain.Book{ID: value.NewID(), Name: "Lama", Pages: 9, Archived: true}
	books := []domain.Book{one, old, two}
	page := func(book domain.Book, last int32, fluency string) domain.Deposit {
		return domain.Deposit{On: today.AddDays(-2), Kind: domain.Reading, Fluency: fluency, Pages: &domain.Pages{Book: book.ID, First: last, Last: last}}
	}
	quran := func(last domain.Verse) domain.Deposit {
		return domain.Deposit{On: today, Kind: domain.Reading, Fluency: domain.Fluent, Range: domain.Range{First: 1, Last: last.Position()}}
	}
	test := func(book domain.Book, day int, passed bool) domain.Exam {
		return domain.Exam{On: today.AddDays(day), Book: &book.ID, Passed: passed}
	}
	at := func(b domain.Book, p int32) domain.Place { return domain.Place{Book: &b.ID, Page: p} }
	verse := func(surah, ayah int32) domain.Place {
		return domain.Place{Verse: &domain.Verse{Surah: surah, Ayah: ayah}}
	}
	due := at(one, 40)
	due.TestDue = true
	for name, c := range map[string]struct {
		deposits []domain.Deposit
		exams    []domain.Exam
		books    []domain.Book
		want     domain.Place
	}{
		"nothing read yet":               {books: books, want: at(one, 1)},
		"a school without books":         {want: verse(1, 1)},
		"the next page":                  {deposits: []domain.Deposit{page(one, 7, domain.Hesitant)}, books: books, want: at(one, 8)},
		"the same page again":            {deposits: []domain.Deposit{page(one, 7, domain.Repeat)}, books: books, want: at(one, 7)},
		"the last page waits for a test": {deposits: []domain.Deposit{page(one, 40, domain.Fluent)}, books: books, want: due},
		"a failed test changes nothing":  {deposits: []domain.Deposit{page(one, 40, domain.Fluent)}, exams: []domain.Exam{test(one, 0, false)}, books: books, want: due},
		"a passed test opens the next":   {deposits: []domain.Deposit{page(one, 40, domain.Fluent)}, exams: []domain.Exam{test(one, 0, true)}, books: books, want: at(two, 1)},
		"placed by a test":               {exams: []domain.Exam{test(one, -30, true)}, books: books, want: at(two, 1)},
		"reading on after that test":     {deposits: []domain.Deposit{page(two, 3, domain.Fluent)}, exams: []domain.Exam{test(one, -30, true)}, books: books, want: at(two, 4)},
		"a book the school dropped":      {deposits: []domain.Deposit{page(old, 3, domain.Fluent)}, books: books, want: at(two, 1)},
		"the Quran after the last book":  {exams: []domain.Exam{test(two, 0, true)}, books: books, want: verse(1, 1)},
		"the next verse":                 {deposits: []domain.Deposit{quran(domain.Verse{Surah: 1, Ayah: 7})}, books: books, want: verse(2, 1)},
		"the start after the end":        {deposits: []domain.Deposit{quran(domain.Verse{Surah: 114, Ayah: 6})}, books: books, want: verse(1, 1)},
	} {
		if _, got := domain.ReadOn(c.deposits, c.exams, c.books); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: goes on at %+v, want %+v", name, got, c.want)
		}
	}
}

func TestReadingAddsNothingToMemory(t *testing.T) {
	t.Parallel()
	book := domain.Book{ID: value.NewID(), Pages: 40}
	pages := func(first, last int32, kind string) error {
		_, err := domain.Heard(domain.Deposit{On: today, Kind: kind, Fluency: domain.Fluent, Pages: &domain.Pages{Book: book.ID, First: first, Last: last}}, nil, []domain.Book{book}, today)
		return err
	}
	if err := pages(3, 4, domain.Reading); err != nil {
		t.Error(err)
	}
	for field, err := range map[string]error{"body.pages.last": pages(40, 41, domain.Reading), "body.pages.first": pages(0, 1, domain.Reading), "body.pages": pages(1, 1, domain.New)} {
		var got *domain.FieldError
		if !errors.As(err, &got) || got.Field != field {
			t.Errorf("error = %v, want one at %s", err, field)
		}
	}
	got := domain.Sum([]domain.Deposit{{On: today, Kind: domain.Reading, Fluency: domain.Fluent, Range: domain.JuzRange(30)}})
	if got.Verses != 0 || got.Next != nil || got.Last != nil || *got.Visit != today {
		t.Errorf("reading juz 30 gives %+v", got)
	}
}

// A school writes the goal of a semester as "An-Nas to Al-A'la".
func TestAim(t *testing.T) {
	t.Parallel()
	goal, err := domain.Aim(&domain.Passage{First: domain.Verse{Surah: 114, Ayah: 1}, Last: domain.Verse{Surah: 87, Ayah: 19}}, nil, today, today, nil)
	if err != nil {
		t.Fatal(err)
	}
	if first, last := domain.VerseAt(goal.Learn.First), domain.VerseAt(goal.Learn.Last); first != (domain.Verse{Surah: 87, Ayah: 1}) || last != (domain.Verse{Surah: 114, Ayah: 6}) {
		t.Errorf("the goal runs from %s to %s", first, last)
	}
	got := domain.Sum([]domain.Deposit{{On: today, Kind: domain.New, Fluency: domain.Fluent, Range: domain.Range{First: 6231, Last: 6236}}})
	if known, size := got.Known(*goal.Learn); known != 6 || size != 288 {
		t.Errorf("%d of %d verses known", known, size)
	}
	for name, err := range map[string]error{
		"nothing":      second(domain.Aim(nil, nil, today, today, nil)),
		"yesterday":    second(domain.Aim(nil, &domain.Bookmark{}, today.AddDays(-1), today, nil)),
		"another book": second(domain.Aim(nil, &domain.Bookmark{Book: value.NewID(), Page: 1}, today, today, nil)),
	} {
		if err == nil {
			t.Errorf("%s is a goal", name)
		}
	}
}

func second[T any](_ T, err error) error { return err }
