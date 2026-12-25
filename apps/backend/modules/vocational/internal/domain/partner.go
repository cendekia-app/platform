// Package domain holds the rules of partners, internships and competency tests.
package domain

import (
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Partner is where pupils work: a business, industry, state company, government office or other.
type Partner struct {
	ID                           value.ID
	Name, Kind, Address, Contact string
	Agreement                    string // its number
	AgreementUntil               *value.Date
	Archived                     bool
	Version                      int32
}

func (p Partner) Clean() (Partner, error) {
	p.Name, p.Contact, p.Agreement, p.Address = oneLine(p.Name), oneLine(p.Contact), oneLine(p.Agreement), oneLine(p.Address)
	switch {
	case p.Name == "":
		return p, &FieldError{"body.name", "Isi nama mitra"}
	case p.Agreement == "" && p.AgreementUntil != nil:
		return p, &FieldError{"body.agreement", "Isi nomor perjanjian kerja sama"}
	case p.Agreement != "" && p.AgreementUntil == nil:
		return p, &FieldError{"body.agreementUntil", "Isi hari terakhir perjanjian"}
	}
	return p, nil
}

// Takes decides whether the partner can receive pupils from that day (FR-004).
func (p Partner) Takes(on value.Date) error {
	if p.Archived {
		return &FieldError{"body.partnerId", "Mitra ini sudah diarsipkan"}
	}
	if p.AgreementUntil == nil || on.After(*p.AgreementUntil) {
		return ErrNoAgreement
	}
	return nil
}

// Vacancy is a job at a partner. The pupil applies to the partner.
type Vacancy struct {
	ID, Partner             value.ID
	Title, Description, How string
	Until                   value.Date
	Closed                  bool
	Version                 int32
}

func (v Vacancy) Clean() (Vacancy, error) {
	v.Title, v.Description, v.How = oneLine(v.Title), strings.TrimSpace(v.Description), strings.TrimSpace(v.How)
	switch "" {
	case v.Title:
		return v, &FieldError{"body.title", "Isi nama pekerjaan"}
	case v.Description:
		return v, &FieldError{"body.description", "Jelaskan pekerjaannya"}
	case v.How:
		return v, &FieldError{"body.how", "Tulis cara melamar"}
	}
	return v, nil
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }
