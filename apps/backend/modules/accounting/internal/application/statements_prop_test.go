package application

import (
	"testing"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/accounting/internal/domain"
)

// NFR-002: whatever is recorded, assets equal liabilities plus net assets, and cash changes by the cash flows.
func TestStatementsAgree(t *testing.T) {
	c := d.DefaultChart()
	start, err := value.ParseDate("2026-07-01")
	if err != nil {
		t.Fatal(err)
	}
	from, to := start.AddDays(100), start.AddDays(200)
	rapid.Check(t, func(t *rapid.T) {
		entries := rapid.IntRange(1, 30).Draw(t, "entries")
		moves := make([]d.Movement, 0, 2*entries)
		for range entries {
			moves = append(moves, drawEntry(t, c, start.AddDays(rapid.IntRange(0, 250).Draw(t, "day")))...)
		}
		agree(t, d.Prepare(c, moves, start, from, to))
	})
}

// 0054 BR-004: adding units up and leaving out what they paid each other keeps both equalities.
func TestStatementsTogetherAgree(t *testing.T) {
	c := d.DefaultChart()
	start, err := value.ParseDate("2026-07-01")
	if err != nil {
		t.Fatal(err)
	}
	rapid.Check(t, func(t *rapid.T) {
		units := rapid.IntRange(0, 4).Draw(t, "units")
		parts := make([]d.Statement, 0, units)
		var in, out value.Rupiah
		for range units {
			entries := rapid.IntRange(1, 15).Draw(t, "entries")
			moves := make([]d.Movement, 0, 2*entries)
			for range entries {
				moves = append(moves, drawEntry(t, c, start.AddDays(rapid.IntRange(0, 250).Draw(t, "day")))...)
			}
			s := d.Prepare(c, moves, start, start.AddDays(100), start.AddDays(200))
			in += s.Activities[d.FromUnits].Free + s.Activities[d.FromUnits].Restricted
			out += s.Activities[d.ToUnits].Free
			parts = append(parts, s)
		}
		total, unmatched := d.Together(parts)
		agree(t, total)
		if unmatched != out-in {
			t.Fatalf("unmatched is %d, sent %d and received %d", unmatched, out, in)
		}
		if a, b := total.Activities[d.FromUnits], total.Activities[d.ToUnits]; (in > 0) == (out > 0) && a.Free+a.Restricted != 0 && b.Free != 0 {
			t.Fatalf("both sides stayed in the total: %+v and %+v", a, b)
		}
	})
}

// drawEntry balances over any accounts and funds, as the domain asks: a release leaves one fund for another.
func drawEntry(t *rapid.T, c d.Chart, day value.Date) []d.Movement {
	fund := rapid.SampledFrom(c.Funds)
	amount := rapid.Custom(func(t *rapid.T) value.Rupiah {
		return value.Rupiah(rapid.Int64Range(-1_000_000_000_000, 1_000_000_000_000).Draw(t, "amount"))
	})
	var out []d.Movement
	var rest value.Rupiah
	cash := false
	add := func(a d.Account, f d.Fund, amount value.Rupiah) {
		out = append(out, d.Movement{Day: day, Account: a.ID, Fund: f.ID, Amount: amount})
		rest += amount
		cash = cash || a.Line == d.Cash
	}
	account := rapid.SampledFrom(c.Accounts).Filter(func(a d.Account) bool { return a.Line != d.Release })
	for range rapid.IntRange(1, 4).Draw(t, "lines") {
		add(account.Draw(t, "account"), fund.Draw(t, "fund"), amount.Draw(t, "amount"))
	}
	add(account.Draw(t, "last"), fund.Draw(t, "last fund"), -rest)
	for _, a := range c.Accounts {
		if a.Line == d.Release && rapid.Bool().Draw(t, "release") {
			moved := amount.Draw(t, "released")
			add(a, c.Funds[1], moved)
			add(a, c.Funds[0], -moved)
		}
	}
	for i := range out {
		out[i].MovesCash = cash
	}
	return out
}

func agree(t *rapid.T, s d.Statement) {
	var assets, claims, flows value.Rupiah
	change := s.Adjusted
	change.Free += s.Released
	change.Restricted -= s.Released
	for _, l := range d.ReportLines() {
		switch l.Kind {
		case d.Asset:
			assets += s.Position[l.Line]
		case d.Liability:
			claims += s.Position[l.Line]
		case d.Income:
			change.Free += s.Activities[l.Line].Free
			change.Restricted += s.Activities[l.Line].Restricted
		case d.Expense:
			change.Free -= s.Activities[l.Line].Free
			if s.Activities[l.Line].Restricted != 0 {
				t.Fatalf("%s is restricted", l.Line)
			}
		case d.Equity:
		}
	}
	for _, f := range s.Flows {
		flows += f
	}
	if assets != claims+s.End.Free+s.End.Restricted {
		t.Fatalf("assets %d, liabilities %d and net assets %+v", assets, claims, s.End)
	}
	if s.End.Free-s.Start.Free != change.Free || s.End.Restricted-s.Start.Restricted != change.Restricted {
		t.Fatalf("net assets went from %+v to %+v, the statement explains %+v", s.Start, s.End, change)
	}
	if s.CashEnd-s.CashStart != flows || s.Position[d.Cash] != s.CashEnd {
		t.Fatalf("cash went from %d to %d, flows are %d", s.CashStart, s.CashEnd, flows)
	}
}
