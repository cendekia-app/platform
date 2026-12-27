package http

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

func (in *createBankAccountInput) Resolve(c huma.Context) []error  { in.response = c; return nil }
func (in *createCashTransferInput) Resolve(c huma.Context) []error { in.response = c; return nil }

func custodyBody(a domain.CustodyAccount) CustodyAccount {
	return CustodyAccount{ID: a.ID, Kind: a.Kind, HolderStaffID: a.Holder, HolderName: a.HolderName, Label: a.Label, BankName: a.Bank, AccountNumberLast4: a.Last4, Balance: a.Balance, Status: a.Status, Version: 1, CreatedAt: a.Created, CanPayWithdrawal: a.CanPayWithdrawal}
}

func (h *Savings) listCustodyAccounts(ctx context.Context, in *listCustodyAccountsInput) (*result[CustodyAccountPage], error) {
	q := application.CustodyFilter{Kind: in.Kind, Status: in.Status, Limit: in.Limit}
	if in.Cursor != "" {
		id, err := value.ParseID(in.Cursor)
		if err != nil {
			return nil, cashProblem(domain.ErrCursor)
		}
		q.After = id
	}
	rows, err := h.Custody.Accounts(ctx, q)
	if err != nil {
		return nil, cashProblem(err)
	}
	page := CustodyAccountPage{Items: []CustodyAccount{}}
	for i, r := range rows {
		if i > 0 && i == int(q.Limit) {
			page.NextCursor = new(rows[i-1].ID.String())
			break
		}
		page.Items = append(page.Items, custodyBody(r))
	}
	return &result[CustodyAccountPage]{Body: page}, nil
}

func (h *Savings) getCustodyAccount(ctx context.Context, in *getCustodyAccountInput) (*result[CustodyAccount], error) {
	rows, err := h.Custody.Accounts(ctx, application.CustodyFilter{ID: in.CustodyAccountID, Limit: 1})
	if err != nil {
		return nil, cashProblem(err)
	}
	if len(rows) == 0 {
		return nil, cashProblem(domain.ErrCashMissing)
	}
	return &result[CustodyAccount]{Body: custodyBody(rows[0])}, nil
}

func (h *Savings) createBankAccount(ctx context.Context, in *createBankAccountInput) (*result[CustodyAccount], error) {
	a, replay, err := h.Custody.CreateBank(ctx, domain.BankCommand{Key: in.IdempotencyKey, Label: in.Body.Label, Bank: in.Body.BankName, Last4: in.Body.AccountNumberLast4})
	if err != nil {
		return nil, cashProblem(err)
	}
	if replay && in.response != nil {
		in.response.SetHeader("Idempotent-Replayed", "true")
	}
	return &result[CustodyAccount]{Body: custodyBody(a)}, nil
}

func transferBody(r domain.CashTransfer) CashTransfer {
	return CashTransfer{ID: r.ID, Kind: r.Kind, FromAccountID: r.From, ToAccountID: r.To, Amount: r.Amount, Reference: r.Reference, BusinessDate: r.On, CreatedBy: r.Actor, CreatedAt: r.Created}
}

func (h *Savings) createCashTransfer(ctx context.Context, in *createCashTransferInput) (*result[CashTransfer], error) {
	r, replay, err := h.Custody.Transfer(ctx, domain.TransferCommand{Key: in.IdempotencyKey, From: in.Body.FromAccountID, To: in.Body.ToAccountID, Amount: in.Body.Amount, Reference: in.Body.Reference})
	if err != nil {
		return nil, cashProblem(err)
	}
	if replay && in.response != nil {
		in.response.SetHeader("Idempotent-Replayed", "true")
	}
	return &result[CashTransfer]{Body: transferBody(r)}, nil
}

func (h *Savings) listCashTransfers(ctx context.Context, in *listCashTransfersInput) (*result[CashTransferPage], error) {
	q := application.CashFilter{From: in.BusinessDateFrom, To: in.BusinessDateTo, Limit: in.Limit}
	if in.Cursor != "" {
		id, err := value.ParseID(in.Cursor)
		if err != nil {
			return nil, cashProblem(domain.ErrCursor)
		}
		q.After = id
	}
	rows, err := h.Custody.Transfers(ctx, q)
	if err != nil {
		return nil, cashProblem(err)
	}
	page := CashTransferPage{Items: []CashTransfer{}}
	for i, r := range rows {
		if i > 0 && i == int(q.Limit) {
			page.NextCursor = new(rows[i-1].ID.String())
			break
		}
		page.Items = append(page.Items, transferBody(r))
	}
	return &result[CashTransferPage]{Body: page}, nil
}
