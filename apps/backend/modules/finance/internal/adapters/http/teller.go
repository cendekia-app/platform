package http

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

func (h *Savings) teller(ctx context.Context, in *createTellerDepositInput) (*result[CollectiveDeposit], error) {
	d := domain.Submission{Teller: true, Card: in.Body.CardID}
	d.Key = in.IdempotencyKey
	if in.Body.Note != nil {
		d.Note = *in.Body.Note
	}
	d.Lines = []domain.DepositLine{{AccountID: in.Body.AccountID, Amount: in.Body.Amount}}
	out, err := h.record(ctx, in.response, d)
	if err != nil {
		return nil, err
	}
	return &result[CollectiveDeposit]{Body: out}, nil
}

func (h *Savings) scan(ctx context.Context, in *listSavingsAccountsInput) (*result[SavingsAccountList], error) {
	if h.Cards == nil || in.CardCode == "" {
		return nil, depositProblem(domain.ErrUnavailable)
	}
	if in.Cursor != "" {
		return nil, depositProblem(domain.ErrCursor)
	}
	out := &result[SavingsAccountList]{Body: SavingsAccountList{Items: []SavingsAccount{}}}
	m, c, err := h.Cards.Scan(ctx, in.CardCode)
	if errors.Is(err, domain.ErrAccountNotFound) {
		return out, nil
	}
	if err != nil {
		return nil, depositProblem(err)
	}
	if m.Account != c.Account || in.Status != "" && m.Status != in.Status || in.ClassGroupID != "" && m.Class.String() != in.ClassGroupID || in.StudentID != "" && m.Student.String() != in.StudentID {
		return out, nil
	}
	pending := m.Pending
	out.Body.Items = []SavingsAccount{{ID: m.Account, StudentID: m.Student, StudentName: &m.Name, ClassGroupID: &m.Class, Status: &m.Status, Balance: int64(m.Balance), PendingAmount: &pending, Card: &SavingsCardSummary{ID: c.ID, Status: c.Status, Version: c.Version}}}
	return out, nil
}

// listOrScan serves listSavingsAccounts: a card code is a teller scan, anything
// else is the class-scoped account list.
func (h *Savings) listOrScan(ctx context.Context, in *listSavingsAccountsInput) (*result[SavingsAccountList], error) {
	if in.CardCode != "" {
		return h.scan(ctx, in)
	}
	return h.listAccounts(ctx, in)
}
