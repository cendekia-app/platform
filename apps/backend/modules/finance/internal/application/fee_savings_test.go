package application

import (
	"testing"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
)

func TestFeeAccountsExcludedFromSavingsClose(t *testing.T) {
	var c ReportClose
	for _, kind := range []ledger.Kind{ledger.KindFeeIncome, ledger.KindFeeCash, ledger.KindFeeBank, ledger.KindFeeReceivable, ledger.KindContributionIncome, ledger.KindContributionBank, ledger.KindContributionCash, ledger.KindOpeningBalance} {
		if err := c.Add(kind, "staff", ReportBank{Balance: 100}); err != nil {
			t.Fatal(err)
		}
	}
	if c.Difference != 0 || len(c.Banks) != 0 || c.Cash != 0 || c.Savings != 0 || c.Safe != 0 || c.Receivable != 0 {
		t.Fatal("fee balance in savings close")
	}
}
