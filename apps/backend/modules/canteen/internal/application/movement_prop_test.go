package application_test

import (
	"testing"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/canteen/internal/domain"
)

// AC-001: whatever happens, nothing is negative, and pocket money plus what stalls are owed equals cash plus bank.
func TestTheBooksAlwaysBalance(t *testing.T) {
	t.Parallel()
	kinds := []string{d.Deposit, d.Allowance, d.Need, d.Returned, d.Sale, d.StallPayment, d.Handover, d.FromBank, d.ToBank}
	rapid.Check(t, func(t *rapid.T) {
		unit := value.NewID()
		people := []value.ID{value.NewID(), value.NewID(), value.NewID()}
		one := func(what string) value.ID { return rapid.SampledFrom(people).Draw(t, what) }
		books := map[ledger.AccountSpec]value.Rupiah{}
		post := func(debit, credit ledger.AccountSpec, amount value.Rupiah) bool {
			before := [2]value.Rupiah{books[debit], books[credit]}
			for side, a := range []ledger.AccountSpec{debit, credit} {
				if !a.Valid() {
					t.Fatalf("no such account %+v", a)
				}
				if (a.Kind.NormalSide() == ledger.Debit) == (side == 0) {
					books[a] += amount
				} else {
					books[a] -= amount
				}
			}
			if debit == credit || books[debit] < 0 || books[credit] < 0 {
				books[debit], books[credit] = before[0], before[1]
				return false
			}
			return true
		}
		var done []d.Movement
		for range rapid.IntRange(1, 60).Draw(t, "steps") {
			student, stall, from := one("student"), one("stall"), one("from")
			m := d.Movement{ID: value.NewID(), Kind: rapid.SampledFrom(kinds).Draw(t, "kind"), Student: &student, Stall: &stall, From: &from,
				Via: rapid.SampledFrom([]string{d.Cash, d.Bank}).Draw(t, "via"), Staff: one("staff"), Amount: value.Rupiah(rapid.Int64Range(1, 50_000).Draw(t, "amount"))}
			if len(done) > 0 && rapid.Bool().Draw(t, "undo") {
				before := done[rapid.IntRange(0, len(done)-1).Draw(t, "which")]
				if before.Correctable() {
					credit, debit := before.Between(unit)
					post(debit, credit, before.Amount)
					continue
				}
				m = before.Refund()
			}
			if debit, credit := m.Between(unit); post(debit, credit, m.Amount) && m.Kind != d.Refund {
				done = append(done, m)
			}
			var owns, owes value.Rupiah
			for a, balance := range books {
				if balance < 0 {
					t.Fatalf("%s is negative: %d", a.Kind, balance)
				}
				if a.Kind.NormalSide() == ledger.Debit {
					owns += balance
				} else {
					owes += balance
				}
			}
			if owns != owes {
				t.Fatalf("cash and bank hold %d, but %d is owed", owns, owes)
			}
		}
	})
}

// AC-002: a purchase is allowed exactly when what counted before it and what counts now fit in the lower limit.
func TestTheLowerLimitCounts(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		amount := func(what string) value.Rupiah { return value.Rupiah(rapid.Int64Range(0, 30_000).Draw(t, what)) }
		maybe := func(what string) *value.Rupiah {
			if !rapid.Bool().Draw(t, what+" is set") {
				return nil
			}
			return new(amount(what))
		}
		p := d.Purse{Balance: amount("balance"), Spent: amount("spent"), School: maybe("school"), Own: maybe("own")}
		counted := amount("counted")
		want := counted == 0 || (p.School == nil || p.Spent+counted <= *p.School) && (p.Own == nil || p.Spent+counted <= *p.Own)
		if p.Allows(counted) != want {
			t.Fatalf("Allows(%d) of %+v is not %t", counted, p, want)
		}
		left := p.Spendable()
		if left < 0 || left > p.Balance || left > 0 && !p.Allows(left) {
			t.Fatalf("spendable %d of %+v", left, p)
		}
		if left < p.Balance && p.Allows(left+1) {
			t.Fatalf("spendable %d is too little for %+v", left, p)
		}
	})
}
