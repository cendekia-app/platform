package http

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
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

func (h *Savings) scan(ctx context.Context, code string) (*result[SavingsAccountList], error) {
	m, c, err := h.Cards.Scan(ctx, code)
	if errors.Is(err, domain.ErrAccountNotFound) {
		return nil, accountProblem(domain.ErrAccountNotFound)
	}
	if err != nil {
		return nil, depositProblem(err)
	}
	if m.Account != c.Account {
		return nil, accountProblem(domain.ErrAccountNotFound)
	}
	out := &result[SavingsAccountList]{}
	pending := m.Pending
	item := SavingsAccount{ID: m.Account, StudentID: m.Student, StudentName: &m.Name, Status: &m.Status, Balance: int64(m.Balance), PendingAmount: &pending, Card: &SavingsCardSummary{ID: c.ID, Status: c.Status, Version: c.Version}}
	if m.Class != (value.ID{}) {
		item.ClassGroupID = &m.Class
	}
	out.Body.Items = []SavingsAccount{item}
	return out, nil
}
