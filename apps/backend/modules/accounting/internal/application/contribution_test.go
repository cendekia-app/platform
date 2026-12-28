package application

import (
	"context"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/accounting/internal/domain"
)

type posted []FinanceSum

func (p posted) Sums(context.Context, value.Date, value.Date) ([]FinanceSum, error) { return p, nil }

func (p posted) FirstUnlocked(context.Context, value.Date) (*value.Date, error) { return nil, nil }

// A share is asked of what families paid, at the desk and online.
func TestFeesByMonthCountsOnlinePayments(t *testing.T) {
	month, err := value.ParseDate("2027-02-01")
	if err != nil {
		t.Fatal(err)
	}
	day := month.AddDays(9)
	s := &Service{Finance: posted{
		{Day: day, Source: string(ledger.SourceFeePayment), Kind: ledger.KindFeeReceivable, Amount: -200},
		{Day: day, Source: string(ledger.SourceGatewayApplication), Kind: ledger.KindFeeReceivable, Amount: -100},
		{Day: day, Source: string(ledger.SourceGatewayCapture), Kind: ledger.KindFeeClearing, Amount: 100},
		{Day: day, Source: string(ledger.SourceInvoiceReduction), Kind: ledger.KindFeeReceivable, Amount: -50},
	}}
	asked := ContributionView{Out: true, Contribution: d.Contribution{ContributionText: d.ContributionText{Share: 1000, First: month}}}
	got, err := s.feesByMonth(t.Context(), Person{Today: day}, []ContributionView{asked})
	if err != nil || got[month] != 300 {
		t.Errorf("fees of the month = %d, %v, want 300", got[month], err)
	}
}
