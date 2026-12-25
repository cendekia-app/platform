package domain

import (
	"cmp"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// The records the open API shows. They are types of their own, so a change inside the app never changes the open API (BR-006).
type (
	School struct {
		ID                          value.ID
		Name, Level, NPSN, TimeZone string
		SchoolYear                  string // empty outside a semester
		Semester                    int32
	}
	ClassGroup struct {
		ID          value.ID
		Name, Grade string
	}
	SchoolDays struct {
		Confirmed bool
		Days      []value.Date
	}
	Student struct {
		ID                value.ID
		Name, NIS, Status string
	}
	Absence struct {
		Student                  value.ID
		Sick, Excused, Unexcused int32
		Complete                 bool // every school day of the period has a register
	}
)

// Period is a span of days, both included.
type Period struct{ From, To value.Date }

// Check refuses a period that runs backwards or is longer than a school year.
func (p Period) Check() error {
	if p.To.Before(p.From) || p.To.After(p.From.AddDays(maxDays)) {
		return &FieldError{"query.to", "Pilih tanggal akhir setelah tanggal awal, paling lama satu tahun"}
	}
	return nil
}

// ByName orders students for a list.
func ByName(a, b Student) int {
	return cmp.Or(strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), strings.Compare(a.ID.String(), b.ID.String()))
}
