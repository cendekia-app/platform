package domain

import (
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Limits of a permit (BR-003).
const (
	MaxPermits      = 10
	PermitDaysAhead = 90
	PermitDays      = 366
)

// How a guardian named a collector.
const (
	ViaPortal   = "portal"
	ViaInPerson = "in_person"
	ViaPhone    = "phone"
)

// Guardian is an adult linked to the child. Only one whose authority the school verified may collect.
type Guardian struct {
	ID                 value.ID
	Name, Relationship string
	Verified           bool
}

// Permit lets somebody who is not a guardian collect the child on some days, on one guardian's word.
type Permit struct {
	ID, Student, Guardian value.ID
	Name, Relationship    string
	First, Last           value.Date
	Via                   string
	CreatedAt             time.Time
	Withdrawn             bool
}

// Clean trims the name and refuses days outside the limits.
func (p Permit) Clean(today value.Date) (Permit, error) {
	p.Name = strings.Join(strings.Fields(p.Name), " ")
	switch {
	case p.Name == "":
		return p, &FieldError{"body.name", "Isi nama penjemput"}
	case p.First.Before(today):
		return p, &FieldError{"body.firstDay", "Mulai paling cepat hari ini"}
	case today.AddDays(PermitDaysAhead).Before(p.First):
		return p, &FieldError{"body.firstDay", "Mulai paling lambat 90 hari lagi"}
	case p.Last.Before(p.First):
		return p, &FieldError{"body.lastDay", "Hari terakhir tidak boleh sebelum hari pertama"}
	case p.First.AddDays(PermitDays - 1).Before(p.Last):
		return p, &FieldError{"body.lastDay", "Izin paling lama satu tahun"}
	}
	return p, nil
}

// SameAs reports whether a repeated request asks for the same permit.
func (p Permit) SameAs(q Permit) bool {
	return p.Student == q.Student && p.Guardian == q.Guardian && p.Name == q.Name && p.Relationship == q.Relationship &&
		p.First == q.First && p.Last == q.Last && p.Via == q.Via
}

func (p Permit) covers(day value.Date) bool {
	return !p.Withdrawn && !day.Before(p.First) && !p.Last.Before(day)
}

// Collector is somebody who may take the child home on one day. One of Guardian and Permit is set.
type Collector struct {
	Guardian, Permit   *value.ID
	Name, Relationship string
}

// MayCollect lists everybody who may take the child home on day. Whoever is not in it may not (BR-001). A permit falls
// with the authority of the guardian who gave it.
func MayCollect(guardians []Guardian, permits []Permit, day value.Date) []Collector {
	verified := map[value.ID]bool{}
	var out []Collector
	for _, g := range guardians {
		if g.Verified {
			verified[g.ID] = true
			out = append(out, Collector{Guardian: &g.ID, Name: g.Name, Relationship: g.Relationship})
		}
	}
	for _, p := range permits {
		if p.covers(day) && verified[p.Guardian] {
			out = append(out, Collector{Permit: &p.ID, Name: p.Name, Relationship: p.Relationship})
		}
	}
	return out
}

// Choose finds the one the staff member named among those who may collect.
func Choose(allowed []Collector, guardian, permit *value.ID, identityChecked bool) (Collector, error) {
	for _, c := range allowed {
		if !same(c.Guardian, guardian) || !same(c.Permit, permit) {
			continue
		}
		if c.Permit != nil && !identityChecked {
			return Collector{}, ErrUnchecked
		}
		return c, nil
	}
	return Collector{}, ErrNotAllowed
}

func same(a, b *value.ID) bool { return a == nil && b == nil || a != nil && b != nil && *a == *b }
