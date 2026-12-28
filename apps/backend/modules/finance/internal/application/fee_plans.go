package application

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

const (
	FeeConflict FeeError = "fee-state-conflict"
	FeeInvalid  FeeError = "fee-schedule-invalid"
	FeeDueEarly FeeError = "fee-due-too-early"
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
	if !p.validWindow(y, start, end, e, err) {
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
	if p.Kind == "spp" {
		return p.months(start, end)
	}
	return p.terms()
}
func (p FeePlan) validWindow(y FeeYear, start, end value.Date, e, err error) bool {
	s := p.Schedule
	if e != nil || err != nil || start.After(end) || s.OpensOn < y.Start || s.ClosesOn > y.End || y.Status != "active" && y.Status != "planned" || strings.TrimSpace(p.Title) == "" || p.Amount <= 0 || p.Amount > 100000000 {
		return false
	}
	return true
}
func (s FeeSchedule) valid(a, b string) bool {
	_, x := value.ParseDate(a)
	_, z := value.ParseDate(b)
	return x == nil && z == nil && a >= s.OpensOn && a <= b && b <= s.ClosesOn
}

// months gives every calendar month of the plan its dates, moved inside the window for the first and the last one.
func (p FeePlan) months(start, end value.Date) (map[string]FeeInstallmentTerm, error) {
	s := p.Schedule
	dates := map[string]FeeInstallmentTerm{}
	if s.EligibilityDay == nil || s.DueDay == nil || *s.EligibilityDay < 1 || *s.DueDay > 28 || *s.EligibilityDay > *s.DueDay || s.DueOn != nil || s.EligibilityOn != nil || len(s.Installments) != 0 {
		return nil, FeeInvalid
	}
	for m := start.AddDays(1 - start.MidnightUTC().Day()).MidnightUTC(); !m.After(end.MidnightUTC()); m = m.AddDate(0, 1, 0) {
		month := m.Format("2006-01")
		from := max(fmt.Sprintf("%s-%02d", month, *s.EligibilityDay), s.OpensOn)
		due := min(max(fmt.Sprintf("%s-%02d", month, *s.DueDay), from), s.ClosesOn)
		if from <= due {
			dates[month] = FeeInstallmentTerm{month, p.Amount, from, due}
		}
	}
	if len(dates) == 0 {
		return nil, FeeInvalid
	}
	return dates, nil
}
func (p FeePlan) terms() (map[string]FeeInstallmentTerm, error) {
	s := p.Schedule
	dates := map[string]FeeInstallmentTerm{}
	if s.EligibilityDay != nil || s.DueDay != nil {
		return nil, FeeInvalid
	}
	if len(s.Installments) == 0 {
		if s.EligibilityOn == nil || s.DueOn == nil || !s.valid(*s.EligibilityOn, *s.DueOn) {
			return nil, FeeInvalid
		}
		dates["once"] = FeeInstallmentTerm{"once", p.Amount, *s.EligibilityOn, *s.DueOn}
		return dates, nil
	}
	return p.installments()
}
func (p FeePlan) installments() (map[string]FeeInstallmentTerm, error) {
	s := p.Schedule
	dates := map[string]FeeInstallmentTerm{}
	if s.EligibilityOn != nil || s.DueOn != nil || p.Kind == "activity" || len(s.Installments) < 2 || len(s.Installments) > 12 {
		return nil, FeeInvalid
	}
	last, remaining := "", p.Amount
	for i, t := range s.Installments {
		if t.Code != fmt.Sprintf("term_%02d", i+1) || !s.valid(t.EligibilityOn, t.DueOn) || t.DueOn <= last || t.Amount <= 0 || t.Amount > remaining {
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
		if r.fixedAmount() {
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
func (r FeeReliefTerms) fixedAmount() bool {
	return r.Amount != nil && *r.Amount > 0 && *r.Amount <= 100000000 && r.BasisPoints == nil
}

var months = [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}

// MonthName is the Indonesian name of a month, as bills and receipts print it.
func MonthName(m time.Month) string { return months[m-1] }

// BillTitle names one bill of the plan: families read "SPP Desember 2026", since every month of a plan shares its title.
func (p FeePlan) BillTitle(occurrence string) string {
	suffix := ""
	title := p.Title
	if at, e := time.Parse("2006-01", occurrence); e == nil {
		title = strings.TrimSuffix(title, " bulanan")
		suffix = fmt.Sprintf(" %s %d", MonthName(at.Month()), at.Year())
	} else if n, found := strings.CutPrefix(occurrence, "term_"); found {
		suffix = ", cicilan " + strings.TrimPrefix(n, "0")
	}
	// A bill's title holds 200 characters, like the plan's.
	if r := []rune(title); len(r)+len(suffix) > 200 {
		title = string(r[:200-len(suffix)])
	}
	return title + suffix
}

// BillDueOn settles when a bill falls due. The earliest day is the later of today and the day the books are open for:
// a scheduled date before it moves there, and a chosen date before it is refused.
func BillDueOn(chosen *string, scheduled, earliest, yearEnd string) (string, error) {
	due := max(scheduled, earliest)
	if chosen != nil {
		due = *chosen
		if _, e := value.ParseDate(due); e != nil || due < scheduled {
			return "", FeeInvalid
		}
		if due < earliest {
			return "", FeeDueEarly
		}
	}
	if due > yearEnd {
		return "", FeeInvalid
	}
	return due, nil
}
