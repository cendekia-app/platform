package http

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

type pinIncorrect struct {
	app.ProblemDetails
	AttemptsLeft int32 `json:"attemptsLeft"`
}

func (h *Savings) decide(ctx context.Context, c domain.DeskDecision, in DeskDecisionRequest, response huma.Context) (domain.DebitRequest, error) {
	a, err := h.Debits.Caller(ctx, c.Kind+".approve", true)
	if err != nil {
		return domain.DebitRequest{}, debitProblem(err)
	}
	c.Guardian = in.GuardianID
	d, r, err := h.Debits.Store.Decide(ctx, a, c, in.PIN)
	var wrong *people.ErrPINIncorrect
	var locked *people.ErrPINLocked
	switch {
	case errors.As(err, &wrong):
		return d, &pinIncorrect{ProblemDetails: app.ProblemDetails{Type: "https://cendekia.app/problems/pin-incorrect", Status: 422, Title: "PIN tidak sesuai"}, AttemptsLeft: wrong.AttemptsLeft}
	case errors.As(err, &locked):
		seconds := max(1, min(1800, int(locked.Until.Sub(h.Debits.Clock.Now()).Round(time.Second)/time.Second)))
		if response != nil {
			response.SetHeader("Retry-After", strconv.Itoa(seconds))
		}
		return d, cashError(429, "pin-locked", "PIN terkunci sementara")
	case errors.Is(err, people.ErrPINNotSet):
		return d, cashError(422, "pin-not-set", "PIN belum dibuat")
	case err != nil:
		return d, debitProblem(err)
	}
	if r && response != nil {
		response.SetHeader("Idempotent-Replayed", "true")
	}
	return d, nil
}

func (h *Savings) approveDeduction(ctx context.Context, in *approveDeductionInput) (*result[Deduction], error) {
	d, err := h.decide(ctx, domain.DeskDecision{Kind: "deduction", ID: in.DeductionID, Key: in.IdempotencyKey, Version: cashVersion(in.IfMatch), Approve: true}, in.Body, in.response)
	if err != nil {
		return nil, err
	}
	return &result[Deduction]{Body: d.Deduction()}, nil
}

func (h *Savings) declineDeduction(ctx context.Context, in *declineDeductionInput) (*result[Deduction], error) {
	d, err := h.decide(ctx, domain.DeskDecision{Kind: "deduction", ID: in.DeductionID, Key: in.IdempotencyKey, Version: cashVersion(in.IfMatch), Approve: false}, in.Body, in.response)
	if err != nil {
		return nil, err
	}
	return &result[Deduction]{Body: d.Deduction()}, nil
}

func (h *Savings) approveWithdrawal(ctx context.Context, in *approveWithdrawalInput) (*result[Withdrawal], error) {
	d, err := h.decide(ctx, domain.DeskDecision{Kind: "withdrawal", ID: in.WithdrawalID, Key: in.IdempotencyKey, Version: cashVersion(in.IfMatch), Approve: true}, in.Body, in.response)
	if err != nil {
		return nil, err
	}
	return &result[Withdrawal]{Body: d.Withdrawal()}, nil
}

func (h *Savings) declineWithdrawal(ctx context.Context, in *declineWithdrawalInput) (*result[Withdrawal], error) {
	d, err := h.decide(ctx, domain.DeskDecision{Kind: "withdrawal", ID: in.WithdrawalID, Key: in.IdempotencyKey, Version: cashVersion(in.IfMatch), Approve: false}, in.Body, in.response)
	if err != nil {
		return nil, err
	}
	return &result[Withdrawal]{Body: d.Withdrawal()}, nil
}
