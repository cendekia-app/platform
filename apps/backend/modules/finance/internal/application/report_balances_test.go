package application

import (
	"testing"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

func TestReportClassTransfer(t *testing.T) {
	today := value.Today(value.SystemClock{})
	yesterday := today.AddDays(-1)
	a, b := value.NewID(), value.NewID()
	row := ReportAccount{ID: value.NewID(), Student: value.NewID(), Totals: ReportAmounts{Opening: 10, Closing: 10}}
	for _, p := range []ReportPosting{
		{On: yesterday, Source: ledger.SourceCollectiveDeposit, Change: 40},
		{On: today, Source: ledger.SourceReversal, Change: -40},
		{On: today, Source: ledger.SourceDepositCorrection, Change: 60},
	} {
		if err := row.Append(p); err != nil {
			t.Fatal(err)
		}
	}
	var result ReportResult
	err := result.group([]ReportAccount{row}, []roster.ReportSpan{
		{Class: b, Student: row.Student, From: today, To: today},
		{Class: a, Student: row.Student, From: yesterday, To: yesterday},
	}, value.ID{})
	if err != nil || result.ByClass[a].Closing != 50 || result.ByClass[b].Corrections != 20 || result.Totals.Closing != 70 || row.Postings[1].Balance != 10 {
		t.Fatalf("split: %+v %v", result, err)
	}
}

func TestReportPeriods(t *testing.T) {
	today := value.Today(value.SystemClock{})
	for _, p := range []ReportPeriod{{today, today.AddDays(1)}, {today, today.AddDays(-1)}, {today.AddDays(-366), today}, {}} {
		if p.Validate(today) == nil {
			t.Fatalf("accepted %+v", p)
		}
	}
	if err := (ReportPeriod{today.AddDays(-365), today}).Validate(today); err != nil {
		t.Fatal(err)
	}
}

func TestReportLedgerEquation(t *testing.T) {
	c := ReportClose{Counted: 1199000, Expected: 1200000}
	for _, item := range []struct {
		kind   ledger.Kind
		holder string
		amount value.Rupiah
	}{
		{ledger.KindStudentSavings, "", -5000000}, {ledger.KindPayableRecipient, "", -300000}, {ledger.KindSuspense, "", -5000}, {ledger.KindCustodyCash, "safe", 1200000}, {ledger.KindBank, "", 3900000}, {ledger.KindCustodyCash, "staff", 195000}, {ledger.KindStaffReceivable, "", 10000},
	} {
		if err := c.Add(item.kind, item.holder, ReportBank{Balance: item.amount}); err != nil {
			t.Fatal(err)
		}
	}
	if c.Difference != 0 || c.Cash != 195000 || c.Safe != 1200000 || c.Savings != 5000000 || c.Counted == c.Safe {
		t.Fatalf("physical shortage changed ledger: %+v", c)
	}
}

func TestReportCloseSkipsSeparateLedgers(t *testing.T) {
	for _, kind := range []ledger.Kind{
		ledger.KindPocketMoney, ledger.KindCoopEntry, ledger.KindCoopRegular, ledger.KindCoopVoluntary,
		ledger.KindCoopFund, ledger.KindCoopStock, ledger.KindCoopResult,
	} {
		t.Run(string(kind), func(t *testing.T) {
			var c ReportClose
			amount := value.Rupiah(-1000)
			if kind == ledger.KindCoopStock {
				amount = 1000
			}
			if err := c.Add(kind, "", ReportBank{Balance: amount}); err != nil {
				t.Fatal(err)
			}
			if c.Difference != 0 || c.Savings != 0 || c.Payable != 0 || c.Suspense != 0 || c.Cash != 0 || c.Safe != 0 || c.Receivable != 0 || len(c.Banks) != 0 {
				t.Fatalf("separate ledger changed savings reconciliation: %+v", c)
			}
		})
	}
}

func TestReportStatementTotals(t *testing.T) {
	a := ReportAccount{Totals: ReportAmounts{Opening: 50000, Closing: 50000}}
	for _, p := range []ReportPosting{{Source: ledger.SourceCollectiveDeposit, Change: 30000}, {Source: "finance.deduction", Change: -25000}, {Source: "finance.withdrawal", Change: -10000}, {Source: ledger.SourceDepositCorrection, Change: -5000}} {
		if err := a.Append(p); err != nil {
			t.Fatal(err)
		}
	}
	want := ReportAmounts{Opening: 50000, Deposits: 30000, Deductions: 25000, Withdrawals: 10000, Corrections: -5000, Closing: 40000}
	if a.Totals != want || a.Postings[3].Balance != 40000 {
		t.Fatalf("totals: %+v", a)
	}
}
