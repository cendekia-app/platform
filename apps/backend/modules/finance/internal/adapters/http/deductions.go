package http

import (
	"context"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

func (h *Savings) createDeductions(ctx context.Context, in *createDeductionsInput) (*result[DeductionBatch], error) {
	a, err := h.Debits.Caller(ctx, "deduction.create", true)
	if err != nil {
		return nil, debitProblem(err)
	}
	b, r, err := h.Debits.Store.Deductions(ctx, a, in.IdempotencyKey, domain.CreateDeductionsRequest(in.Body))
	return debitResult(b, r, in.response, err)
}
func (h *Savings) listDeductions(ctx context.Context, in *listDeductionsInput) (*result[DeductionPage], error) {
	rows, err := h.Debits.List(ctx, domain.DebitFilter{Kind: "deduction", Status: in.Status, Account: in.AccountID, Batch: in.BatchID, Purpose: in.PurposeID, Class: in.ClassGroupID, Limit: in.Limit, Cursor: in.Cursor})
	if err != nil {
		return nil, debitProblem(err)
	}
	page := DeductionPage{Items: []Deduction{}}
	for i, d := range rows {
		if i == int(in.Limit) {
			page.NextCursor = new(rows[i-1].ID.String())
			break
		}
		page.Items = append(page.Items, d.Deduction())
	}
	return &result[DeductionPage]{Body: page}, nil
}
func (h *Savings) getDeduction(ctx context.Context, in *getDeductionInput) (*result[Deduction], error) {
	rows, err := h.Debits.List(ctx, domain.DebitFilter{Kind: "deduction", ID: in.DeductionID, Limit: 1})
	if err != nil {
		return nil, debitProblem(err)
	}
	return &result[Deduction]{Body: rows[0].Deduction()}, nil
}
func (h *Savings) cancelDeduction(ctx context.Context, in *cancelDeductionInput) (*result[Deduction], error) {
	a, err := h.Debits.Caller(ctx, "deduction.cancel", true)
	if err != nil {
		return nil, debitProblem(err)
	}
	d, _, err := h.Debits.Store.Cancel(ctx, a, domain.CancelDebit{ID: in.DeductionID, Kind: "deduction", Reason: in.Body.Reason, Version: cashVersion(in.IfMatch)})
	if err != nil {
		return nil, debitProblem(err)
	}
	return &result[Deduction]{Body: d.Deduction()}, nil
}
