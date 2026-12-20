package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

func (s Debits) Withdrawal(ctx context.Context, a domain.CashActor, key string, c domain.CreateWithdrawalRequest) (domain.DebitRequest, bool, error) {
	return cashWrite(ctx, s.CashStore, a, key, c, true, func(x *cashTx) (domain.DebitRequest, error) {
		d := domain.DebitRequest{Kind: "withdrawal", PaidFromAccountID: &c.PaidFromAccountID, Note: c.Note, Amount: c.Amount, RequestedAt: s.Repo.clock.Now(), ExpiresAt: x.day.AddDays(1).MidnightUTC().Add(-7*time.Hour - time.Second)}
		enabled := true
		if err := s.policy(ctx, x.day, "withdrawals_enabled", &enabled); err != nil {
			return d, err
		}
		if !enabled {
			return d, domain.Refusal("withdrawals-not-allowed")
		}
		if err := s.limit(ctx, x.day, "withdrawal", c.Amount); err != nil {
			return d, err
		}
		if !d.RequestedAt.Before(d.ExpiresAt) {
			return d, domain.Refusal("request-expired")
		}
		cash, err := x.book.Account(ctx, x.Tx, c.PaidFromAccountID)
		if errors.Is(err, ledger.ErrAccountNotFound) {
			return d, domain.ErrCashMissing
		}
		if err != nil {
			return d, err
		}
		if !canWithdraw(a, cash) {
			return d, domain.Refusal("custody-account-not-yours")
		}
		if _, err = x.debitAccount(ctx, &d, c.AccountID, false); err != nil {
			return d, err
		}
		if err = x.insertDebit(ctx, &d); err != nil {
			return d, err
		}
		return d, s.Repo.publish(ctx, x, domain.WithdrawalRequested, domain.WithdrawalRequestedV1{SchemaVersion: 1, UnitID: x.unit, RequestID: d.ID, RequestedBy: a.Staff, AccountID: d.AccountID, Amount: d.Amount})
	})
}

func canWithdraw(a domain.CashActor, cash ledger.Account) bool {
	own := cash.Holder == ledger.HolderStaff && cash.HolderID == a.Staff && a.Collector
	safe := cash.Holder == ledger.HolderSafe && a.Treasurer
	return cash.Kind == ledger.KindCustodyCash && cash.Status == ledger.AccountOpen && (own || safe)
}
