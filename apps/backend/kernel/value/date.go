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

// ParseDate parses a canonical YYYY-MM-DD calendar date.
func ParseDate(s string) (Date, error) {
	if len(s) != len(time.DateOnly) {
		return Date{}, fmt.Errorf("value: parse date %q: expected YYYY-MM-DD", s)
	}
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return Date{}, fmt.Errorf("value: parse date: %w", err)
	}
	if t.Year() < 1 {
		return Date{}, fmt.Errorf("value: parse date %q: year must be >= 1", s)
	}
	return Date{year: t.Year(), month: t.Month(), day: t.Day()}, nil
}

// Today returns the current calendar day in Asia/Jakarta.
func Today(c Clock) Date {
	if c == nil {
		c = SystemClock{}
	}
	t := c.Now().In(jakartaLoc)
	return Date{year: t.Year(), month: t.Month(), day: t.Day()}
}

// IsZero reports whether d is the zero Date.
func (d Date) IsZero() bool { return d == Date{} }

// AddDays returns the calendar day n days after d (or before, if n < 0).
func (d Date) AddDays(n int) Date {
	if d.IsZero() {
		return Date{}
	}
	t := time.Date(d.year, d.month, d.day+n, 0, 0, 0, 0, time.UTC)
	return Date{year: t.Year(), month: t.Month(), day: t.Day()}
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

// MarshalText implements encoding.TextMarshaler.
func (d Date) MarshalText() ([]byte, error) {
	if d.IsZero() {
		return nil, nil
	}
	return []byte(d.String()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler.
func (d *Date) UnmarshalText(b []byte) error {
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
	*d = Date{year: v.Time.Year(), month: v.Time.Month(), day: v.Time.Day()}
	return nil
}

// DateValue implements pgtype.DateValuer.
func (d Date) DateValue() (pgtype.Date, error) {
	if d.IsZero() {
		return pgtype.Date{}, nil
	}
	return pgtype.Date{
		Time:  time.Date(d.year, d.month, d.day, 0, 0, 0, 0, time.UTC),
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
