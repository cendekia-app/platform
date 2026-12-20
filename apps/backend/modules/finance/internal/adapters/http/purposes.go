package http

import (
	"context"
	"errors"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

func debitProblem(err error) error {
	var refusal domain.Refusal
	if !errors.As(err, &refusal) {
		return cashProblem(err)
	}
	status := 422
	switch refusal {
	case "purpose-change-pending", "no-pending-change", "purpose-inactive", "purpose-state-invalid", "account-not-active", "request-not-pending", "request-expired", "not-approved":
		status = 409
	case "custody-account-not-yours":
		status = 403
	}
	return cashError(status, string(refusal), "Permintaan tidak dapat diproses")
}

func debitResult[T any](v T, replay bool, ctx huma.Context, err error) (*result[T], error) {
	if err != nil {
		return nil, debitProblem(err)
	}
	if replay && ctx != nil {
		ctx.SetHeader("Idempotent-Replayed", "true")
	}
	return &result[T]{Body: v}, nil
}

func (h *Savings) listDeductionPurposes(ctx context.Context, in *listDeductionPurposesInput) (*result[DeductionPurposePage], error) {
	a, err := h.Debits.Caller(ctx, "purpose.read", false)
	if err != nil {
		return nil, debitProblem(err)
	}
	page, err := h.Debits.Store.Purposes(ctx, a, in.Status, in.Limit, in.Cursor)
	return debitResult(page, false, nil, err)
}

func (h *Savings) purpose(ctx context.Context, c domain.PurposeChange, response huma.Context) (*result[DeductionPurpose], error) {
	perm := "purpose.propose"
	if c.Action == "approve" || c.Action == "reject" {
		perm = "purpose.approve"
	}
	a, err := h.Debits.Caller(ctx, perm, true)
	if err != nil {
		return nil, debitProblem(err)
	}
	p, r, err := h.Debits.Store.Purpose(ctx, a, c)
	return debitResult(p, r, response, err)
}

func (h *Savings) createDeductionPurpose(ctx context.Context, in *createDeductionPurposeInput) (*result[DeductionPurpose], error) {
	return h.purpose(ctx, domain.PurposeChange{Action: "propose", Key: in.IdempotencyKey, Name: in.Body.Name, Max: in.Body.MaxAmount}, in.response)
}

func (h *Savings) requestPurposeDeactivation(ctx context.Context, in *requestPurposeDeactivationInput) (*result[DeductionPurpose], error) {
	return h.purpose(ctx, domain.PurposeChange{Action: "deactivate", ID: in.PurposeID, Version: cashVersion(in.IfMatch)}, nil)
}

func (h *Savings) requestPurposeReactivation(ctx context.Context, in *requestPurposeReactivationInput) (*result[DeductionPurpose], error) {
	return h.purpose(ctx, domain.PurposeChange{Action: "reactivate", ID: in.PurposeID, Version: cashVersion(in.IfMatch)}, nil)
}

func (h *Savings) approvePurposeChange(ctx context.Context, in *approvePurposeChangeInput) (*result[DeductionPurpose], error) {
	return h.purpose(ctx, domain.PurposeChange{Action: "approve", ID: in.PurposeID, Version: cashVersion(in.IfMatch)}, nil)
}

func (h *Savings) rejectPurposeChange(ctx context.Context, in *rejectPurposeChangeInput) (*result[DeductionPurpose], error) {
	return h.purpose(ctx, domain.PurposeChange{Action: "reject", ID: in.PurposeID, Version: cashVersion(in.IfMatch), Reason: in.Body.Reason}, nil)
}
