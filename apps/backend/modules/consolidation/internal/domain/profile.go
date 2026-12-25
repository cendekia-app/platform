package domain

import (
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Organ is one of the three bodies that the law gives a foundation.
type Organ string

const (
	Patrons     Organ = "patrons"     // Pembina
	Management  Organ = "management"  // Pengurus
	Supervisors Organ = "supervisors" // Pengawas
)

// Member sits in an organ of the foundation. Until is nil for somebody without an end date.
type Member struct {
	Organ    Organ       `json:"organ"`
	Name     string      `json:"name"`
	Position string      `json:"position"`
	From     *value.Date `json:"from,omitempty"`
	Until    *value.Date `json:"until,omitempty"`
}

// Paper is a legal document by number and day.
type Paper struct {
	Number string
	On     *value.Date
}

// Profile is what the deed of a foundation says and how to reach it. A profile nobody wrote is at version 0.
type Profile struct {
	Deed, Decree                              Paper
	TaxNumber, Address, Phone, Email, Website string
	Members                                   []Member
	Version                                   int32
}

// Clean trims and checks a profile.
func (p Profile) Clean() (Profile, error) {
	for _, text := range []*string{&p.Deed.Number, &p.Decree.Number, &p.TaxNumber, &p.Address, &p.Phone, &p.Email, &p.Website} {
		*text = trimmed(*text)
	}
	members := make([]Member, len(p.Members))
	for i, m := range p.Members {
		at := fmt.Sprintf("members[%d].", i)
		if err := required(&m.Name, at+"name", "Isi nama"); err != nil {
			return p, err
		}
		if err := required(&m.Position, at+"position", "Isi jabatan"); err != nil {
			return p, err
		}
		if m.From != nil && m.Until != nil && m.Until.Before(*m.From) {
			return p, &FieldError{"body." + at + "until", "Masa jabatan berakhir sebelum dimulai"}
		}
		members[i] = m
	}
	p.Members = members
	return p, nil
}
