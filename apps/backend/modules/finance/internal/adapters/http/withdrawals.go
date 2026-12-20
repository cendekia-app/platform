package http

import (
	"context"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

func (h *Savings) createWithdrawal(ctx context.Context, in *createWithdrawalInput) (*result[Withdrawal], error) {
	a, err := h.Debits.Caller(ctx, "withdrawal.create", true)
	if err != nil {
		return nil, debitProblem(err)
	}
	d, r, err := h.Debits.Store.Withdrawal(ctx, a, in.IdempotencyKey, in.Body)
	if err != nil {
		return nil, debitProblem(err)
	}
	return debitResult(d.Withdrawal(), r, in.response, nil)
}
func (h *Savings) listWithdrawals(ctx context.Context, in *listWithdrawalsInput) (*result[WithdrawalPage], error) {
	q := domain.DebitFilter{Kind: "withdrawal", Account: in.AccountID, Limit: in.Limit, Cursor: in.Cursor}
	if in.Status != "" {
		q.Status = []string{in.Status}
	}
	rows, err := h.Debits.List(ctx, q)
	if err != nil {
		return nil, debitProblem(err)
	}
	page := WithdrawalPage{Items: []Withdrawal{}}
	for i, d := range rows {
		if i == int(in.Limit) {
			page.NextCursor = new(rows[i-1].ID.String())
			break
		}
		page.Items = append(page.Items, d.Withdrawal())
	}
	return &result[WithdrawalPage]{Body: page}, nil
}
func (h *Savings) getWithdrawal(ctx context.Context, in *getWithdrawalInput) (*result[Withdrawal], error) {
	rows, err := h.Debits.List(ctx, domain.DebitFilter{Kind: "withdrawal", ID: in.WithdrawalID, Limit: 1})
	if err != nil {
		return nil, debitProblem(err)
	}
	return &result[Withdrawal]{Body: rows[0].Withdrawal()}, nil
}
func (h *Savings) cancelWithdrawal(ctx context.Context, in *cancelWithdrawalInput) (*result[Withdrawal], error) {
	a, err := h.Debits.Caller(ctx, "withdrawal.cancel", true)
	if err != nil {
		return nil, debitProblem(err)
	}
	d, _, err := h.Debits.Store.Cancel(ctx, a, domain.CancelDebit{ID: in.WithdrawalID, Kind: "withdrawal", Reason: in.Body.Reason, Version: cashVersion(in.IfMatch)})
	if err != nil {
		return nil, debitProblem(err)
	}
	return &result[Withdrawal]{Body: d.Withdrawal()}, nil
}
