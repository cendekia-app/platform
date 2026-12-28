package domain

import (
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func (c Chart) code(t *testing.T, code string) value.ID {
	t.Helper()
	for _, a := range c.Accounts {
		if a.Code == code {
			return a.ID
		}
	}
	t.Fatalf("no account %s", code)
	return value.ID{}
}

func TestDefaultChart(t *testing.T) {
	c := DefaultChart()
	codes := map[string]bool{}
	for _, a := range c.Accounts {
		if _, err := a.Clean(); err != nil || codes[a.Code] {
			t.Errorf("account %s: %v, twice %v", a.Code, err, codes[a.Code])
		}
		codes[a.Code] = true
	}
	// Every kind of account that finance keeps has one place in the books, on the side it belongs to.
	for _, k := range []ledger.Kind{
		ledger.KindStudentSavings, ledger.KindCustodyCash, ledger.KindBank, ledger.KindSuspense, ledger.KindFeeReceivable, ledger.KindFeeIncome,
		ledger.KindFeeBank, ledger.KindFeeCash, ledger.KindContributionBank, ledger.KindContributionCash, ledger.KindContributionIncome,
		ledger.KindOpeningBalance, ledger.KindFeeUnallocated, ledger.KindDepositClearing, ledger.KindStaffReceivable, ledger.KindPayableRecipient,
		ledger.KindFeeClearing, ledger.KindGatewaySuspense, ledger.KindGatewayExpense, ledger.KindRefundPayable,
	} {
		n := 0
		for _, a := range c.Accounts {
			for _, filled := range a.Filled {
				if filled != k {
					continue
				}
				n++
				if a.Line.Kind().Debit() != (k.NormalSide() == ledger.Debit) {
					t.Errorf("%s is on the wrong side in %s", k, a.Code)
				}
			}
		}
		if n != 1 {
			t.Errorf("%s has %d accounts, want 1", k, n)
		}
	}
	if c.General() == (value.ID{}) {
		t.Error("no general fund")
	}
}

func TestEntryRules(t *testing.T) {
	c := DefaultChart()
	b := Book{FirstMonth: 7, Since: on(t, "2026-07-01")}
	today := on(t, "2027-02-12")
	free, bos := c.Funds[0].ID, c.Funds[1].ID
	cash, books, savings, release := c.code(t, "1130"), c.code(t, "5350"), c.code(t, "2310"), c.code(t, "3210")
	entry := func(day string, lines ...EntryLine) EntryText {
		return EntryText{Day: on(t, day), Memo: " Buku ", Lines: lines}
	}
	buy := []EntryLine{{books, bos, 50_000}, {cash, bos, -50_000}}
	if got, err := entry("2027-02-12", buy...).Check(b, c, today); err != nil || got.Memo != "Buku" {
		t.Errorf("a purchase: %v %v", got, err)
	}
	if _, err := entry("2027-02-12", EntryLine{books, bos, 50_000}, EntryLine{cash, bos, -49_999}).Check(b, c, today); !errors.Is(err, ErrUnbalanced) {
		t.Errorf("does not balance: %v", err)
	}
	if _, err := entry("2027-02-12", EntryLine{release, bos, 5}, EntryLine{release, free, -5}).Check(b, c, today); err != nil {
		t.Errorf("a release: %v", err)
	}
	for name, tc := range map[string]struct {
		text  EntryText
		field string
	}{
		"savings pay":   {entry("2027-02-12", EntryLine{savings, free, 5}, EntryLine{cash, free, -5}), "body.lines[0].accountId"},
		"no fund":       {entry("2027-02-12", EntryLine{books, value.NewID(), 5}, EntryLine{cash, free, -5}), "body.lines[0].fundId"},
		"no amount":     {entry("2027-02-12", EntryLine{books, free, 0}, EntryLine{cash, free, 0}), "body.lines[0].amount"},
		"tomorrow":      {entry("2027-02-13", buy...), "body.day"},
		"too early":     {entry("2026-06-30", buy...), "body.day"},
		"no text":       {EntryText{Day: today, Memo: " ", Lines: buy}, "body.memo"},
		"half release":  {entry("2027-02-12", EntryLine{release, bos, 5}, EntryLine{cash, bos, -5}), "body.lines"},
		"no lines":      {entry("2027-02-12"), "body.lines"},
		"opening sales": {EntryText{Opening: true, Memo: "Saldo", Lines: buy}, "body.lines[0].accountId"},
	} {
		var field *FieldError
		if _, err := tc.text.Check(b, c, today); !errors.As(err, &field) || field.Field != tc.field {
			t.Errorf("%s: %v, want %s", name, err, tc.field)
		}
	}
	closed := on(t, "2027-01-31")
	b.ClosedThrough = &closed
	if _, err := entry("2027-01-31", buy...).Check(b, c, today); !errors.Is(err, ErrMonthClosed) {
		t.Errorf("a closed month: %v", err)
	}
	old := Entry{ID: value.NewID(), EntryText: entry("2027-01-05", buy...)}
	mirror, err := old.Mirror(b, today, "Salah akun")
	if err != nil || mirror.Day != today || mirror.Lines[0].Amount != -50_000 || *mirror.Reverses != old.ID {
		t.Errorf("mirror = %+v %v", mirror, err)
	}
	if _, err := mirror.Mirror(b, today, "Lagi"); !errors.Is(err, ErrReversed) {
		t.Errorf("a mirror of a mirror: %v", err)
	}
}

func TestOpeningBalanceClosesItself(t *testing.T) {
	c := DefaultChart()
	b := Book{FirstMonth: 7, Since: on(t, "2026-07-01")}
	free, bos := c.Funds[0].ID, c.Funds[1].ID
	got, err := EntryText{Opening: true, Memo: "Saldo awal", Lines: []EntryLine{
		{c.code(t, "1130"), free, 700}, {c.code(t, "2110"), free, -200}, {c.code(t, "1140"), bos, 300},
	}}.Check(b, c, on(t, "2027-02-12"))
	if err != nil {
		t.Fatal(err)
	}
	equity := c.code(t, "3110")
	if len(got.Lines) != 5 || got.Lines[3] != (EntryLine{equity, free, -500}) || got.Lines[4] != (EntryLine{equity, bos, -300}) || got.Day.String() != "2026-06-30" {
		t.Errorf("opening = %+v", got)
	}
}

func TestAccountChanges(t *testing.T) {
	c := DefaultChart()
	fees := c.Accounts[0]
	if err := fees.Change(AccountText{Code: "1110", Name: "Kas SPP", Line: Cash}, true); err != nil || fees.Name != "Kas SPP" || fees.Version != 2 {
		t.Errorf("rename: %v %+v", err, fees)
	}
	if err := fees.Change(AccountText{Code: "1110", Name: "Kas SPP", Line: Cash, Archived: true}, false); !errors.Is(err, ErrAccountInUse) {
		t.Errorf("archive what finance fills: %v", err)
	}
	own, _ := c.Account(c.code(t, "5910"))
	if err := own.Change(AccountText{Code: "5910", Name: "Beban lain", Line: OtherIncome}, true); !errors.Is(err, ErrAccountInUse) {
		t.Errorf("another kind: %v", err)
	}
	if err := (&Account{AccountText: AccountText{Line: Cash}}).Change(AccountText{Code: "1130", Name: "Bank", Line: OtherCurrent}, true); !errors.Is(err, ErrAccountInUse) {
		t.Errorf("a used cash account became something else: %v", err)
	}
	if err := own.Change(AccountText{Code: "5910", Name: "Beban lain", Line: Administrative}, true); err != nil {
		t.Errorf("another line of the same kind: %v", err)
	}
}

func TestBudgetSteps(t *testing.T) {
	c := DefaultChart()
	b := NoBudget(2026)
	if err := b.Approve(); err == nil {
		t.Error("an empty plan was approved")
	}
	line := BudgetLine{c.code(t, "5110"), 1_000}
	if err := b.Plan(c, []BudgetLine{line, line}); err == nil {
		t.Error("an account was planned twice")
	}
	if err := b.Plan(c, []BudgetLine{{c.code(t, "1130"), 1}}); err == nil {
		t.Error("cash was planned")
	}
	if err := b.Reopen(); !errors.Is(err, ErrBudgetDraft) {
		t.Errorf("reopen a draft: %v", err)
	}
	if err := errors.Join(b.Plan(c, []BudgetLine{line}), b.Approve()); err != nil {
		t.Error(err)
	}
	if err := b.Plan(c, nil); !errors.Is(err, ErrBudgetApproved) {
		t.Errorf("change an approved plan: %v", err)
	}
	if err := b.Reopen(); err != nil || b.State != BudgetDraft || b.Version != 4 {
		t.Errorf("reopen: %v %+v", err, b)
	}
}
