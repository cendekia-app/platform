package application_test

import (
	"errors"
	"slices"
	"testing"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/coop/internal/domain"
)

// books is the ledger and the shelf in memory. It refuses what Postgres refuses.
type books struct {
	unit     value.ID
	accounts map[ledger.AccountSpec]value.Rupiah
	shelf    map[value.ID]d.Shelf
}

func (b *books) post(t *rapid.T, m d.Movement) bool {
	after := map[ledger.AccountSpec]value.Rupiah{}
	var sum value.Rupiah
	for _, l := range m.Legs(b.unit) {
		if !l.Account.Valid() || l.Amount == 0 {
			t.Fatalf("%s posts %d on %+v", m.Kind, l.Amount, l.Account)
		}
		if _, twice := after[l.Account]; twice {
			t.Fatalf("%s posts twice on %s", m.Kind, l.Account.Kind)
		}
		sum += l.Amount
		change := l.Amount
		if l.Account.Kind.NormalSide() == ledger.Credit {
			change = -change
		}
		if after[l.Account] = b.accounts[l.Account] + change; after[l.Account] < 0 && !l.Account.Kind.AllowsNegative() {
			return false
		}
	}
	if sum != 0 {
		t.Fatalf("the journal of %s is off by %d", m.Kind, sum)
	}
	for a, x := range after {
		b.accounts[a] = x
	}
	for _, l := range m.Lines {
		s := b.shelf[l.Variant]
		b.shelf[l.Variant] = d.Shelf{Quantity: s.Quantity + l.Quantity, Worth: s.Worth + l.Cost}
	}
	return true
}

func (b *books) check(t *rapid.T) {
	var owns, owes, worth, stock value.Rupiah
	for a, balance := range b.accounts {
		if balance < 0 && a.Kind != ledger.KindCoopResult {
			t.Fatalf("%s is negative: %d", a.Kind, balance)
		}
		if a.Kind == ledger.KindCoopStock {
			stock += balance
		}
		if a.Kind.NormalSide() == ledger.Debit {
			owns += balance
		} else {
			owes += balance
		}
	}
	for _, s := range b.shelf {
		if s.Quantity < 0 || s.Worth < 0 || s.Quantity == 0 && s.Worth != 0 {
			t.Fatalf("a shelf holds %+v", s)
		}
		worth += s.Worth
	}
	if owns != owes || worth != stock {
		t.Fatalf("owns %d, owes %d; the shelf is worth %d and its account says %d", owns, owes, worth, stock)
	}
}

// AC-001: whatever happens, the books balance, nothing but the result is negative, and an empty shelf is worth nothing.
func TestTheBooksAlwaysBalance(t *testing.T) {
	t.Parallel()
	kinds := []string{d.Entry, d.Regular, d.Voluntary, d.Withdrawal, d.Leaving, d.Goods, d.Goods, d.Count, d.Sale, d.Sale, d.Return, d.Expense, d.Income, d.FundUse, d.Profit, d.Handover, d.FromBank, d.ToBank}
	rapid.Check(t, func(t *rapid.T) {
		people := []value.ID{value.NewID(), value.NewID(), value.NewID()}
		one := func(what string) value.ID { return rapid.SampledFrom(people).Draw(t, what) }
		b := &books{unit: value.NewID(), accounts: map[ledger.AccountSpec]value.Rupiah{}, shelf: map[value.ID]d.Shelf{}}
		var sales []d.Movement
		for range rapid.IntRange(1, 60).Draw(t, "steps") {
			member, from, variant := one("member"), one("from"), one("variant")
			m := d.Movement{ID: value.NewID(), Kind: rapid.SampledFrom(kinds).Draw(t, "kind"), Member: &member, From: &from, Fund: &from, Staff: one("staff"),
				Via: rapid.SampledFrom([]string{d.Cash, d.Bank}).Draw(t, "via"), Amount: value.Rupiah(rapid.Int64Range(1, 90_000).Draw(t, "amount"))}
			n := rapid.Int32Range(1, 9).Draw(t, "pieces")
			switch m.Kind {
			case d.Handover:
				if from == m.Staff {
					continue
				}
			case d.Goods:
				m.Lines = []d.Line{{Variant: variant, Quantity: n, Cost: m.Amount}}
			case d.Count:
				q, cost := b.shelf[variant].Counted(n)
				if q == 0 {
					continue
				}
				m.Lines = []d.Line{{Variant: variant, Quantity: q, Cost: cost}}
			case d.Sale:
				cost, err := b.shelf[variant].Take(n)
				if errors.Is(err, d.ErrStockShort) {
					continue
				}
				m.Lines = []d.Line{{Variant: variant, Quantity: -n, Cost: -cost}}
			case d.Return:
				if len(sales) == 0 {
					continue
				}
				last := sales[len(sales)-1]
				sales = sales[:len(sales)-1]
				m.Amount = last.Amount
				m.Lines = []d.Line{{Variant: last.Lines[0].Variant, Quantity: -last.Lines[0].Quantity, Cost: -last.Lines[0].Cost}}
			case d.Leaving:
				has := func(k ledger.Kind) value.Rupiah {
					return b.accounts[ledger.AccountSpec{Kind: k, Holder: ledger.HolderMember, HolderID: member}]
				}
				m.Saved = d.Savings{Entry: has(ledger.KindCoopEntry), Regular: has(ledger.KindCoopRegular), Voluntary: has(ledger.KindCoopVoluntary)}
				if m.Amount = m.Saved.Total(); m.Amount == 0 {
					continue
				}
			case d.Profit:
				m.Amount = b.accounts[ledger.AccountSpec{Kind: ledger.KindCoopResult, Holder: ledger.HolderUnit}]
				if m.Amount <= 0 {
					continue
				}
				half := m.Amount / 2
				m.Shares, m.Funds = map[value.ID]value.Rupiah{member: half}, map[value.ID]value.Rupiah{from: m.Amount - half}
			}
			if b.post(t, m) && m.Kind == d.Sale {
				sales = append(sales, m)
			}
			b.check(t)
		}
	})
}

// AC-002: a division gives out every rupiah, nobody gets less than zero, and who saved or bought more never gets less.
func TestTheProfitIsGivenOutToTheRupiah(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		amount := value.Rupiah(rapid.Int64Range(1, 1_000_000_000_000).Draw(t, "amount"))
		bases := make([]d.Base, rapid.IntRange(1, 40).Draw(t, "members"))
		for i := range bases {
			bases[i] = d.Base{Member: value.NewID(), Savings: value.Rupiah(rapid.Int64Range(0, 1_000_000_000).Draw(t, "savings")), Purchases: value.Rupiah(rapid.Int64Range(0, 1_000_000_000).Draw(t, "purchases"))}
		}
		bases[0].Savings++
		bases[0].Purchases++
		first := rapid.Int32Range(1, 998).Draw(t, "for savings")
		second := rapid.Int32Range(1, 999-first).Draw(t, "for purchases")
		parts := []d.Part{{Kind: d.BySavings, Name: "a", Permille: first}, {Kind: d.ByPurchases, Name: "b", Permille: second}, {Kind: d.ToFund, Name: "c", Permille: 1000 - first - second}}
		if err := d.CheckParts(parts); err != nil {
			t.Fatal(err)
		}
		parts, shares, err := d.Divide(amount, parts, bases)
		if err != nil {
			t.Fatal(err)
		}
		if got := parts[0].Amount + parts[1].Amount + parts[2].Amount; got != amount {
			t.Fatalf("the parts are %d of %d", got, amount)
		}
		of := map[value.ID]d.Share{}
		var savings, purchases value.Rupiah
		for _, s := range shares {
			if s.FromSavings < 0 || s.FromPurchases < 0 {
				t.Fatalf("a share of %+v", s)
			}
			of[s.Member], savings, purchases = s, savings+s.FromSavings, purchases+s.FromPurchases
		}
		if savings != parts[0].Amount || purchases != parts[1].Amount {
			t.Fatalf("members get %d and %d of %d and %d", savings, purchases, parts[0].Amount, parts[1].Amount)
		}
		for _, a := range bases {
			for _, b := range bases {
				if a.Savings > b.Savings && of[a.Member].FromSavings < of[b.Member].FromSavings || a.Purchases > b.Purchases && of[a.Member].FromPurchases < of[b.Member].FromPurchases {
					t.Fatalf("%+v gets less than %+v", a, b)
				}
			}
		}
	})
}

func TestTheDivisionOfARealCooperative(t *testing.T) {
	t.Parallel()
	// KPRI SMADA divided Rp542.851.488 for 2021: 25% reserve, 20% for savings and the rest elsewhere.
	parts, shares, err := d.Divide(542_851_488, []d.Part{{Kind: d.ToFund, Name: "Dana cadangan", Permille: 250}, {Kind: d.BySavings, Name: "Jasa simpanan", Permille: 200}, {Kind: d.ToFund, Name: "Lainnya", Permille: 550}},
		[]d.Base{{Savings: 700_000}, {Savings: 2_600_000}})
	if err != nil || parts[0].Amount != 135_712_872 || parts[1].Amount != 108_570_298 || shares[0].FromSavings+shares[1].FromSavings != 108_570_298 {
		t.Fatalf("%+v %+v %v", parts, shares, err)
	}
	if _, _, err := d.Divide(100, []d.Part{{Kind: d.ByPurchases, Permille: 1000}}, []d.Base{{Savings: 1}}); !errors.Is(err, d.ErrNobody) {
		t.Errorf("a part for purchases without any: %v", err)
	}
	bad := [][]d.Part{{{Kind: d.ToFund, Name: "a", Permille: 999}}, {{Kind: d.ToFund, Name: "a", Permille: 500}, {Kind: d.ToFund, Name: "a", Permille: 500}}, {{Kind: d.BySavings, Permille: 500}, {Kind: d.BySavings, Permille: 500}}}
	for _, parts := range bad {
		if d.CheckParts(parts) == nil {
			t.Errorf("%+v is accepted", parts)
		}
	}
}

func TestTheLastPieceTakesWhatIsLeft(t *testing.T) {
	t.Parallel()
	s := d.Shelf{Quantity: 3, Worth: 100}
	var costs []value.Rupiah
	for s.Quantity > 0 {
		cost, _ := s.Take(1)
		costs = append(costs, cost)
		s = d.Shelf{Quantity: s.Quantity - 1, Worth: s.Worth - cost}
	}
	if !slices.Equal(costs, []value.Rupiah{33, 33, 34}) {
		t.Errorf("the pieces cost %v", costs)
	}
	if _, err := s.Take(1); !errors.Is(err, d.ErrStockShort) {
		t.Errorf("an empty shelf: %v", err)
	}
	if q, cost := (d.Shelf{}).Counted(4); q != 4 || cost != 0 {
		t.Errorf("gifts come in as %d for %d", q, cost)
	}
}

func TestSizesHaveNames(t *testing.T) {
	t.Parallel()
	if err := d.CheckVariants([]d.Variant{{Label: ""}}); err != nil {
		t.Error(err)
	}
	for _, vs := range [][]d.Variant{{{Label: "M"}, {Label: "m"}}, {{Label: "M"}, {Label: ""}}} {
		if d.CheckVariants(vs) == nil {
			t.Errorf("%+v is accepted", vs)
		}
	}
}
