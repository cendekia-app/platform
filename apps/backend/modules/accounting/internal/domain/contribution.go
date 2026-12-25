package domain

import (
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// fullShare is 100% in the hundredths of a percent that Share counts.
const fullShare = 10_000

// shownMonths is how far back the months of a contribution are worked out.
const shownMonths = 12

// ContributionText is what the office asks. Exactly one of Fixed and Share is set.
type ContributionText struct {
	School value.ID
	Name   string
	Fixed  value.Rupiah
	Share  int32
	First  value.Date
}

// Contribution is a monthly request of the office to one school. It is a request: a school that does not pay loses nothing.
type Contribution struct {
	ID, Office value.ID
	ContributionText
	Last    *value.Date
	Version int32
}

// Clean trims and checks what the office asks.
func (t ContributionText) Clean() (ContributionText, error) {
	t.Name = strings.Join(strings.Fields(t.Name), " ")
	switch {
	case t.Name == "":
		return t, &FieldError{"body.name", "Isi nama iuran"}
	case (t.Fixed == 0) == (t.Share == 0):
		return t, &FieldError{"body.amount", "Isi nominal atau persentase"}
	case t.Fixed < 0 || t.Fixed > maxAmount:
		return t, &FieldError{"body.amount", "Isi nominal"}
	case t.Share < 0 || t.Share > fullShare:
		return t, &FieldError{"body.share", "Isi persentase sampai 100"}
	case t.First.IsZero() || t.First != MonthStart(t.First):
		return t, &FieldError{"body.firstMonth", "Pilih bulan"}
	}
	return t, nil
}

// End stops the request after a month. The month before the first one takes it back. paid is the last month a school sent money for.
func (c *Contribution) End(last value.Date, paid *value.Date) error {
	switch {
	case last != MonthStart(last) || last.Before(month(c.First, -1)):
		return &FieldError{"body.lastMonth", "Pilih bulan"}
	case paid != nil && last.Before(*paid):
		return &FieldError{"body.lastMonth", "Sekolah sudah mengirim iuran setelah bulan ini"}
	}
	c.Last = &last
	c.Version++
	return nil
}

func month(day value.Date, add int) value.Date {
	t := day.MidnightUTC()
	return date(t.Year(), t.Month()+time.Month(add), 1)
}

// Covers tells whether the office asks for this month.
func (c Contribution) Covers(day value.Date) bool {
	return day == MonthStart(day) && !day.Before(c.First) && (c.Last == nil || !day.After(*c.Last))
}

// Months are those the office asked for up to today, the newest first.
func (c Contribution) Months(today value.Date) []value.Date {
	out := []value.Date{}
	for i := range shownMonths {
		if m := month(today, -i); c.Covers(m) {
			out = append(out, m)
		}
	}
	return out
}

// Due is the amount for a month in which families paid received in fees. A part of a rupiah is left out.
func (c Contribution) Due(received value.Rupiah) value.Rupiah {
	if c.Share == 0 {
		return c.Fixed
	}
	return max(0, received) * value.Rupiah(c.Share) / fullShare
}
