package domain

import (
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// BudgetState is where a budget stands.
type BudgetState string

const (
	BudgetDraft    BudgetState = "draft"
	BudgetApproved BudgetState = "approved"
)

// BudgetLine plans an income or expense account for a year.
type BudgetLine struct {
	Account value.ID
	Amount  value.Rupiah
}

// Budget is the plan of one year of the books. A year nobody planned is an empty draft.
type Budget struct {
	Year    int32
	State   BudgetState
	Lines   []BudgetLine
	Version int32
}

// NoBudget is the plan of a year before anybody saves one.
func NoBudget(year int32) Budget { return Budget{Year: year, State: BudgetDraft, Version: 1} }

// Plan replaces the amounts of a draft.
func (b *Budget) Plan(c Chart, lines []BudgetLine) error {
	if b.State == BudgetApproved {
		return ErrBudgetApproved
	}
	seen := map[value.ID]bool{}
	for i, l := range lines {
		a, ok := c.Account(l.Account)
		field := fmt.Sprintf("body.lines[%d]", i)
		if !ok || !a.Line.Kind().Planned() || seen[l.Account] {
			return &FieldError{field + ".accountId", "Pilih akun pendapatan atau beban satu kali"}
		}
		if l.Amount <= 0 || l.Amount > maxAmount {
			return &FieldError{field + ".amount", "Isi nominal"}
		}
		seen[l.Account] = true
	}
	b.Lines = lines
	b.Version++
	return nil
}

// Approve fixes the plan.
func (b *Budget) Approve() error {
	if b.State == BudgetApproved {
		return ErrBudgetApproved
	}
	if len(b.Lines) == 0 {
		return &FieldError{"budget", "Isi anggaran dulu"}
	}
	b.State = BudgetApproved
	b.Version++
	return nil
}

// Reopen lets the treasurer change an approved plan.
func (b *Budget) Reopen() error {
	if b.State != BudgetApproved {
		return ErrBudgetDraft
	}
	b.State = BudgetDraft
	b.Version++
	return nil
}
