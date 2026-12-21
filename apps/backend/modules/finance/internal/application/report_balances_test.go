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
