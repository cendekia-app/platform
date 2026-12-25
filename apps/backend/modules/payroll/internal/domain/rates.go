package domain

import (
	"slices"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Rates are whole hundredths of a percent, so 0,24% is 24.
const whole = 10_000

// Band is a rate up to an amount. UpTo is zero for the last band, which has no end.
type Band struct {
	UpTo value.Rupiah `json:"upTo"`
	Rate int64        `json:"rate"`
}

// TaxRates are the rules of PPh 21 in force in a month.
type TaxRates struct {
	Yearly       []Band            `json:"yearly"`  // article 17: each rate counts for its own part
	Monthly      map[string][]Band `json:"monthly"` // TER by category: one rate counts for the whole
	Self         value.Rupiah      `json:"self"`
	Married      value.Rupiah      `json:"married"`
	Dependant    value.Rupiah      `json:"dependant"`
	JobCostRate  int64             `json:"jobCostRate"`
	JobCostMonth value.Rupiah      `json:"jobCostMonth"`
}

// Share is what the employer and the worker pay of a contribution.
type Share struct {
	Employer int64 `json:"employer"`
	Worker   int64 `json:"worker"`
}

// HealthRates are those of JKN.
type HealthRates struct {
	Share
	Ceiling value.Rupiah `json:"ceiling"`
}

// WorkRates are those of BPJS Ketenagakerjaan.
type WorkRates struct {
	Accident []int64 `json:"accident"` // the classes a school can be in
	Death    int64   `json:"death"`
	OldAge   Share   `json:"oldAge"`
	Pension  Share   `json:"pension"`
}

// SchoolRates are what BPJS and the region set for this school, from a month on.
type SchoolRates struct {
	From           value.Date
	Accident       int64
	PensionCeiling value.Rupiah
	MinimumWage    value.Rupiah
	Source         string
	Version        int32
}

// Clean checks what the treasurer copied from a letter or a decree.
func (r SchoolRates) Clean(work WorkRates) (SchoolRates, error) {
	r.Source = strings.TrimSpace(r.Source)
	switch {
	case !slices.Contains(work.Accident, r.Accident):
		return r, &FieldError{"body.accidentRate", "Pilih tarif JKK dari BPJS Ketenagakerjaan"}
	case r.PensionCeiling <= 0:
		return r, &FieldError{"body.pensionCeiling", "Isi batas upah Jaminan Pensiun"}
	case r.MinimumWage <= 0:
		return r, &FieldError{"body.minimumWage", "Isi upah minimum"}
	case r.Source == "":
		return r, &FieldError{"body.source", "Tulis dasar angka ini"}
	}
	return r, nil
}

// Rates are all rates in force in one month. What no rule covers is nil.
type Rates struct {
	Tax    *TaxRates
	Health *HealthRates
	Work   *WorkRates
	School *SchoolRates
}

// NationalRate is one legal rule with where it comes from.
type NationalRate struct {
	Kind   string // income_tax | health | work
	From   value.Date
	Source string
	URL    string
}

// part is a share of an amount, rounded to the nearest rupiah.
func part(of value.Rupiah, rate int64) value.Rupiah {
	return (of*value.Rupiah(rate) + whole/2) / whole
}

// floorPart is a share of an amount, rounded down.
func floorPart(of value.Rupiah, rate int64) value.Rupiah {
	return of * value.Rupiah(rate) / whole
}
