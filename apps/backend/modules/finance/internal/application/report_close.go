package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

var ErrNoClosedDay = errors.New("belum ada tutup kas")

type ReportBank struct {
	ID      value.ID
	Name    string
	Balance value.Rupiah
}

type ReportClose struct {
	ID                                                                                value.ID
	Date                                                                              value.Date
	Expected, Counted, Savings, Payable, Suspense, Safe, Cash, Receivable, Difference value.Rupiah
	Banks                                                                             []ReportBank
	Nightly                                                                           domain.Reconciliation
}

// Posting amounts use the debit sign. Keep the physical count separate from the
// accounting equation, including when a close posted a shortage settlement.
func (c *ReportClose) Add(kind ledger.Kind, holder string, bank ReportBank) error {
	var target *value.Rupiah
	amount := bank.Balance
	switch kind {
	case ledger.KindPocketMoney, ledger.KindCoopEntry, ledger.KindCoopRegular, ledger.KindCoopVoluntary, ledger.KindCoopFund, ledger.KindCoopStock, ledger.KindCoopResult:
		// The canteen and the cooperative keep their own cash and bank accounts in separate ledgers.
		return nil
	case ledger.KindGatewayExpense, ledger.KindRefundPayable, ledger.KindFeeClearing, ledger.KindGatewaySuspense, ledger.KindFeeReceivable, ledger.KindFeeIncome, ledger.KindFeeCash, ledger.KindFeeBank, ledger.KindContributionBank, ledger.KindContributionCash, ledger.KindContributionIncome, ledger.KindOpeningBalance, ledger.KindFeeUnallocated:
		// Fees and voluntary receipts reconcile independently of savings.
		return nil
	case ledger.KindStudentSavings:
		target = &c.Savings
	case ledger.KindPayableRecipient:
		target = &c.Payable
	case ledger.KindSuspense, ledger.KindDepositClearing:
		target = &c.Suspense
	case ledger.KindCustodyCash:
		if holder == "safe" {
			target = &c.Safe
		} else {
			target = &c.Cash
		}
	case ledger.KindStaffReceivable:
		target = &c.Receivable
	case ledger.KindBank:
		c.Banks = append(c.Banks, bank)
	default:
		return domain.ErrUnavailable
	}
	var err error
	c.Difference, err = ledger.ExactSum(c.Difference, amount)
	if err != nil || target == nil {
		return err
	}
	if target == &c.Savings || target == &c.Payable || target == &c.Suspense {
		amount = -amount
	}
	*target, err = ledger.ExactSum(*target, amount)
	return err
}

func (r Reports) Reconciliation(ctx context.Context, on value.Date, q ReportQuery) (ReportClose, error) {
	var empty ReportClose
	f, err := r.Scope(ctx, "finance.reconciliation.read")
	if err != nil {
		return empty, err
	}
	if !f.All {
		return empty, ErrReportDenied
	}
	if on.IsZero() {
		on = value.Today(r.Clock)
	}
	if on.After(value.Today(r.Clock)) {
		return empty, ErrReportPeriod
	}
	counter, err := CounterStaff(ctx, r.Access, r.Roles)
	if err != nil {
		return empty, fmt.Errorf("reconciliation counter: %w", err)
	}
	c, err := r.Store.ReportClose(ctx, on, counter)
	if err != nil {
		return empty, fmt.Errorf("locked balances: %w", err)
	}
	c.Nightly, err = r.Store.LatestReconciliation(ctx)
	if err != nil {
		return empty, fmt.Errorf("latest check: %w", err)
	}
	if err = r.Record(ctx, q, []value.ID{c.ID}); err != nil {
		return empty, err
	}
	return c, nil
}
