package http

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

func (h *Savings) listPurposePayments(ctx context.Context, in *listPurposePaymentsInput) (*result[PurposePaymentPage], error) {
	if _, err := h.Debits.Caller(ctx, "purpose_payment.read", false); err != nil {
		return nil, debitProblem(err)
	}
	page, err := h.Debits.Store.Payments(ctx, in.Status, in.PurposeID, in.Limit, in.Cursor)
	return debitResult(page, false, nil, err)
}

func (h *Savings) payment(ctx context.Context, c domain.PaymentCommand, response huma.Context) (*result[PurposePayment], error) {
	perm := "purpose_payment.approve"
	if c.Action == "create" {
		perm = "purpose_payment.create"
	}
	a, err := h.Debits.Caller(ctx, perm, true)
	if err != nil {
		return nil, debitProblem(err)
	}
	p, r, err := h.Debits.Store.Payment(ctx, a, c)
	return debitResult(p, r, response, err)
}

func (h *Savings) createPurposePayment(ctx context.Context, in *createPurposePaymentInput) (*result[PurposePayment], error) {
	return h.payment(ctx, domain.PaymentCommand{Action: "create", Body: in.Body, Key: in.IdempotencyKey}, in.response)
}

func (h *Savings) approvePurposePayment(ctx context.Context, in *approvePurposePaymentInput) (*result[PurposePayment], error) {
	return h.payment(ctx, domain.PaymentCommand{Action: "approve", ID: in.PaymentID, Version: cashVersion(in.IfMatch), Key: in.IdempotencyKey}, in.response)
}

func (h *Savings) rejectPurposePayment(ctx context.Context, in *rejectPurposePaymentInput) (*result[PurposePayment], error) {
	return h.payment(ctx, domain.PaymentCommand{Action: "reject", ID: in.PaymentID, Version: cashVersion(in.IfMatch), Reason: in.Body.Reason}, nil)
}
