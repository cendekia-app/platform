package application

import (
	"fmt"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"slices"
	"strings"
)

const (
	FeeConflict FeeError = "fee-state-conflict"
	FeeInvalid  FeeError = "fee-schedule-invalid"
	FeeNotFound FeeError = "not-found"
	FeeVersion  FeeError = "version-conflict"
	FeeMaker    FeeError = "same-person-refused"
)

type FeeYear struct {
	Start, End, Status string
	Semesters          [][2]string
	Revision           int64
}

func FeeOverlap(a, b *FeePlanScope) bool {
	if a == nil || b == nil {
		return true
	}
	intersects := func(x, y []value.ID) bool {
		if len(x) == 0 || len(y) == 0 {
			return true
		}
		for _, id := range x {
			if slices.Contains(y, id) {
				return true
			}
		}
		return false
	}
	return intersects(a.GradeLevelIDs, b.GradeLevelIDs) && intersects(a.AdmissionYearIDs, b.AdmissionYearIDs)
}

// FeeDates expands the saved calendar once for both relief and billing.
func FeeDates(p FeePlan, y FeeYear) (map[string]FeeInstallmentTerm, error) {
	s := p.Schedule
	start, e := value.ParseDate(s.OpensOn)
	end, err := value.ParseDate(s.ClosesOn)
	if e != nil || err != nil || start.After(end) || s.OpensOn < y.Start || s.ClosesOn > y.End || y.Status != "active" && y.Status != "planned" || strings.TrimSpace(p.Title) == "" || p.Amount <= 0 || p.Amount > 100000000 {
		return nil, FeeInvalid
	}
	canonical := []string{"spp", "admission", "reenrolment"}
	if p.Kind == "activity" {
		if p.FeeCode == "" || slices.Contains(canonical, p.FeeCode) {
			return nil, FeeInvalid
		}
	} else if p.Kind != p.FeeCode || !slices.Contains(canonical, p.Kind) {
		return nil, FeeInvalid
	}
	dates := map[string]FeeInstallmentTerm{}
	valid := func(a, b string) bool {
		_, x := value.ParseDate(a)
		_, z := value.ParseDate(b)
		return x == nil && z == nil && a >= s.OpensOn && a <= b && b <= s.ClosesOn
	}
	if p.Kind == "spp" {
		if s.EligibilityDay == nil || s.DueDay == nil || *s.EligibilityDay < 1 || *s.DueDay > 28 || *s.EligibilityDay > *s.DueDay || s.DueOn != nil || s.EligibilityOn != nil || len(s.Installments) != 0 {
			return nil, FeeInvalid
		}
		for m := start.AddDays(1 - start.MidnightUTC().Day()).MidnightUTC(); !m.After(end.MidnightUTC()); m = m.AddDate(0, 1, 0) {
			month := m.Format("2006-01")
			a, b := fmt.Sprintf("%s-%02d", month, *s.EligibilityDay), fmt.Sprintf("%s-%02d", month, *s.DueDay)
			for _, term := range y.Semesters {
				if valid(a, b) && a >= term[0] && b <= term[1] {
					dates[month] = FeeInstallmentTerm{month, p.Amount, a, b}
				}
			}
		}
		if len(dates) == 0 {
			return nil, FeeInvalid
		}
		return dates, nil
	}
	if s.EligibilityDay != nil || s.DueDay != nil {
		return nil, FeeInvalid
	}
	if len(s.Installments) == 0 {
		if s.EligibilityOn == nil || s.DueOn == nil || !valid(*s.EligibilityOn, *s.DueOn) {
			return nil, FeeInvalid
		}
		dates["once"] = FeeInstallmentTerm{"once", p.Amount, *s.EligibilityOn, *s.DueOn}
		return dates, nil
	}
	if s.EligibilityOn != nil || s.DueOn != nil || p.Kind == "activity" || len(s.Installments) < 2 || len(s.Installments) > 12 {
		return nil, FeeInvalid
	}
	last, remaining := "", p.Amount
	for i, t := range s.Installments {
		if t.Code != fmt.Sprintf("term_%02d", i+1) || !valid(t.EligibilityOn, t.DueOn) || t.DueOn <= last || t.Amount <= 0 || t.Amount > remaining {
			return nil, FeeInvalid
		}
		remaining -= t.Amount
		last = t.DueOn
		dates[t.Code] = t
	}
	if remaining != 0 {
		return nil, FeeInvalid
	}
	return dates, nil
}
func (r FeeReliefTerms) Reduction(gross value.Rupiah) (value.Rupiah, error) {
	if gross <= 0 || gross > 100000000 {
		return 0, FeeInvalid
	}
	switch r.Mode {
	case "amount":
		if r.Amount != nil && *r.Amount > 0 && *r.Amount <= 100000000 && r.BasisPoints == nil {
			return min(*r.Amount, gross), nil
		}
	case "rate":
		if r.Amount == nil && r.BasisPoints != nil && *r.BasisPoints >= 1 && *r.BasisPoints <= 10000 {
			return gross * value.Rupiah(*r.BasisPoints) / 10000, nil
		}
	case "waiver":
		if r.Amount == nil && r.BasisPoints == nil {
			return gross, nil
		}
	}
	return 0, FeeInvalid
}
