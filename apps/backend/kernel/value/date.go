package value

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"time"
	_ "time/tzdata" // embed timezone database for minimal runtime images without /usr/share/zoneinfo

	"github.com/jackc/pgx/v5/pgtype"
)

var jakartaLoc = loadJakarta()

// School records use a fixed UTC+7 offset, including for historical dates.
var schoolZone = time.FixedZone("WIB", 7*60*60)

// DayOf returns the school calendar date of an instant.
func DayOf(t time.Time) Date { return clampDate(t.In(schoolZone)) }

// DateFromUTC reads the date part of a UTC timestamp.
func DateFromUTC(t time.Time) Date { return clampDate(t.UTC()) }

// MidnightUTC returns the date at midnight UTC, or zero for a missing date.
func (d Date) MidnightUTC() time.Time {
	if d.IsZero() {
		return time.Time{}
	}
	return time.Date(d.year, d.month, d.day, 0, 0, 0, 0, time.UTC)
}

func loadJakarta() *time.Location {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.FixedZone("Asia/Jakarta", 7*3600)
	}
	return loc
}

// Date is a calendar day in Asia/Jakarta, JSON "2027-01-11", SQL date.
type Date struct {
	year  int
	month time.Month
	day   int
}

const (
	minYear        = 1
	maxYear        = 9999
	maxDaySpan int = 3_652_059 // days from 0001-01-01 to 9999-12-31 + 1
)

var (
	minDate = Date{year: minYear, month: time.January, day: 1}
	maxDate = Date{year: maxYear, month: time.December, day: 31}
)

func clampDate(t time.Time) Date {
	switch {
	case t.Year() < minYear:
		return minDate
	case t.Year() > maxYear:
		return maxDate
	default:
		return Date{year: t.Year(), month: t.Month(), day: t.Day()}
	}
}

// ParseDate parses a canonical YYYY-MM-DD calendar date.
func ParseDate(s string) (Date, error) {
	if len(s) != len(time.DateOnly) {
		return Date{}, fmt.Errorf("value: parse date %q: expected YYYY-MM-DD", s)
	}
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return Date{}, fmt.Errorf("value: parse date: %w", err)
	}
	if t.Year() < minYear || t.Year() > maxYear {
		return Date{}, fmt.Errorf("value: parse date %q: year must be between %d and %d", s, minYear, maxYear)
	}
	return Date{year: t.Year(), month: t.Month(), day: t.Day()}, nil
}

// Today returns the current calendar day in Asia/Jakarta, clamped to [0001-01-01, 9999-12-31].
func Today(c Clock) Date {
	if c == nil {
		c = SystemClock{}
	}
	return clampDate(c.Now().In(jakartaLoc))
}

// IsZero reports whether d is the zero Date.
func (d Date) IsZero() bool { return d == Date{} }

// AddDays returns the calendar day n days after d (or before, if n < 0),
// clamped to [0001-01-01, 9999-12-31].
func (d Date) AddDays(n int) Date {
	if d.IsZero() {
		return Date{}
	}
	if n >= maxDaySpan {
		return maxDate
	}
	if n <= -maxDaySpan {
		return minDate
	}
	return clampDate(time.Date(d.year, d.month, d.day+n, 0, 0, 0, 0, time.UTC))
}

// Before reports whether d is strictly earlier than o.
func (d Date) Before(o Date) bool {
	if d.year != o.year {
		return d.year < o.year
	}
	if d.month != o.month {
		return d.month < o.month
	}
	return d.day < o.day
}

// After reports whether d is strictly later than o.
func (d Date) After(o Date) bool { return o.Before(d) }

// Weekday returns the day of the week of d.
func (d Date) Weekday() time.Weekday {
	return time.Date(d.year, d.month, d.day, 0, 0, 0, 0, time.UTC).Weekday()
}

// String formats d as "YYYY-MM-DD", or "" for the zero Date.
func (d Date) String() string {
	if d.IsZero() {
		return ""
	}
	return fmt.Sprintf("%04d-%02d-%02d", d.year, int(d.month), d.day)
}

var monthNames = [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}

// MonthName is the Indonesian name of a month, as printed documents show it.
func MonthName(m time.Month) string { return monthNames[m-1] }

// Long formats d as printed documents show it: "4 Januari 2027", or "" for the zero Date.
func (d Date) Long() string {
	if d.IsZero() {
		return ""
	}
	return fmt.Sprintf("%d %s %d", d.day, MonthName(d.month), d.year)
}

// MarshalText implements encoding.TextMarshaler.
func (d Date) MarshalText() ([]byte, error) {
	if d.IsZero() {
		return nil, nil
	}
	return []byte(d.String()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler.
func (d *Date) UnmarshalText(b []byte) error {
	if len(b) == 0 {
		*d = Date{}
		return nil
	}
	parsed, err := ParseDate(string(b))
	if err != nil {
		return err
	}
	*d = parsed
	return nil
}

// MarshalJSON implements json.Marshaler.
func (d Date) MarshalJSON() ([]byte, error) {
	if d.IsZero() {
		return []byte("null"), nil
	}
	return json.Marshal(d.String()) //nolint:wrapcheck // marshaling a plain string cannot fail meaningfully
}

// UnmarshalJSON implements json.Unmarshaler.
func (d *Date) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		*d = Date{}
		return nil
	}
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return fmt.Errorf("value: parse date: %w", err)
	}
	parsed, err := ParseDate(s)
	if err != nil {
		return err
	}
	*d = parsed
	return nil
}

// ScanDate implements pgtype.DateScanner.
func (d *Date) ScanDate(v pgtype.Date) error {
	if !v.Valid {
		*d = Date{}
		return nil
	}
	if v.InfinityModifier != pgtype.Finite {
		return errors.New("value: infinite date is not supported")
	}
	if v.Time.Year() < minYear || v.Time.Year() > maxYear {
		return fmt.Errorf("value: scan date: year %d out of range [%d, %d]", v.Time.Year(), minYear, maxYear)
	}
	*d = Date{year: v.Time.Year(), month: v.Time.Month(), day: v.Time.Day()}
	return nil
}

// DateValue implements pgtype.DateValuer.
func (d Date) DateValue() (pgtype.Date, error) {
	if d.IsZero() {
		return pgtype.Date{}, nil
	}
	return pgtype.Date{
		Time:  d.MidnightUTC(),
		Valid: true,
	}, nil
}

// Scan implements sql.Scanner.
func (d *Date) Scan(src any) error {
	var pd pgtype.Date
	if err := pd.Scan(src); err != nil {
		return fmt.Errorf("value: scan date: %w", err)
	}
	return d.ScanDate(pd)
}

// Value implements driver.Valuer.
func (d Date) Value() (driver.Value, error) {
	if d.IsZero() {
		return nil, nil
	}
	return d.String(), nil
}
