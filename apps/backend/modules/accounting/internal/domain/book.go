package domain

import (
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Book is the calendar of a school's books. Months close in order.
type Book struct {
	// FirstMonth starts the year of the books: 1 or 7.
	FirstMonth    int32
	Since         value.Date
	ClosedThrough *value.Date
	// Reason tells why a month was opened again, until the next one closes.
	Reason  string
	Version int32
}

func date(year int, month time.Month, day int) value.Date {
	return value.DateFromUTC(time.Date(year, month, day, 0, 0, 0, 0, time.UTC))
}

// MonthStart is the first day of the month around a day.
func MonthStart(day value.Date) value.Date {
	t := day.MidnightUTC()
	return date(t.Year(), t.Month(), 1)
}

// NewBook opens the books on the first day of a month.
func NewBook(firstMonth int32, since, today value.Date) (Book, error) {
	switch {
	case firstMonth != 1 && firstMonth != 7:
		return Book{}, &FieldError{"body.firstMonth", "Pilih Januari atau Juli"}
	case since.IsZero() || since != MonthStart(since):
		return Book{}, &FieldError{"body.since", "Mulai dari tanggal 1"}
	case since.After(today) || since.MidnightUTC().Year() < 2000:
		return Book{}, &FieldError{"body.since", "Pilih bulan yang sudah dimulai"}
	}
	return Book{FirstMonth: firstMonth, Since: since, Version: 1}, nil
}

// OpeningDay carries the opening balance.
func (b Book) OpeningDay() value.Date { return b.Since.AddDays(-1) }

// Open tells whether a day still takes entries.
func (b Book) Open(day value.Date) bool { return b.ClosedThrough == nil || day.After(*b.ClosedThrough) }

// Year returns the first and last day of the year of the books that starts in this calendar year.
func (b Book) Year(start int) (from, to value.Date) {
	month := time.Month(b.FirstMonth)
	return date(start, month, 1), date(start+1, month, 0)
}

// YearOf returns the calendar year in which the year of the books around a day starts.
func (b Book) YearOf(day value.Date) int {
	t := day.MidnightUTC()
	if t.Month() < time.Month(b.FirstMonth) {
		return t.Year() - 1
	}
	return t.Year()
}

// YearStart is the first day of the books in the year around a day. Income and expense accounts start there from nothing.
func (b Book) YearStart(day value.Date) value.Date {
	if from, _ := b.Year(b.YearOf(day)); from.After(b.Since) {
		return from
	}
	return b.Since
}

// MonthEnd is the last day of the month around a day.
func MonthEnd(day value.Date) value.Date {
	t := day.MidnightUTC()
	return date(t.Year(), t.Month()+1, 0)
}

// NextClose is the last day of the month that closes next.
func (b Book) NextClose() value.Date {
	if b.ClosedThrough == nil {
		return MonthEnd(b.Since)
	}
	return MonthEnd(b.ClosedThrough.AddDays(1))
}

// Close closes the month that ends on through. unlocked is the first day up to then that finance may still change.
func (b *Book) Close(through, today value.Date, unlocked *value.Date) error {
	switch {
	case !b.Open(through):
		return ErrMonthClosed
	case through != b.NextClose():
		return &FieldError{"body.month", "Tutup bulan sebelumnya dulu"}
	case !today.After(through):
		return ErrMonthNotEnded
	case unlocked != nil:
		return &DayOpenError{*unlocked}
	}
	b.ClosedThrough, b.Reason = &through, ""
	b.Version++
	return nil
}

// Reopen opens the month that was closed last.
func (b *Book) Reopen(reason string) error {
	if b.ClosedThrough == nil {
		return ErrMonthOpen
	}
	if b.Reason = strings.TrimSpace(reason); b.Reason == "" {
		return &FieldError{"body.reason", "Isi alasan"}
	}
	before := MonthStart(*b.ClosedThrough).AddDays(-1)
	b.ClosedThrough = &before
	if before.Before(b.Since) {
		b.ClosedThrough = nil
	}
	b.Version++
	return nil
}

// Period checks that from and to lie in one year of the books, and moves from to the first day of the books.
func (b Book) Period(from, to value.Date) (value.Date, value.Date, error) {
	if from.After(to) || b.YearOf(from) != b.YearOf(to) || to.Before(b.Since) {
		return from, to, ErrPeriod
	}
	if from.Before(b.Since) {
		from = b.Since
	}
	return from, to, nil
}

// YearBefore is the same period a year earlier, and whether the books were open in it.
func (b Book) YearBefore(from, to value.Date) (value.Date, value.Date, bool) {
	before := func(day value.Date) value.Date {
		t := day.MidnightUTC()
		if moved := date(t.Year()-1, t.Month(), t.Day()); moved.MidnightUTC().Month() == t.Month() {
			return moved
		}
		return date(t.Year()-1, t.Month()+1, 0) // 29 February
	}
	from, to, err := b.Period(before(from), before(to))
	return from, to, err == nil
}
