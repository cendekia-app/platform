package http

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

func (h *Savings) listDeposits(ctx context.Context, in *listDepositsInput) (*result[DepositList], error) {
	class, err := optionalUUID(in.ClassGroupID)
	if err != nil {
		return nil, app.Problem(422, "ID kelas tidak valid", nil)
	}
	staff, err := optionalUUID(in.RecordedBy)
	if err != nil {
		return nil, app.Problem(422, "ID petugas tidak valid", nil)
	}
	rows, next, err := h.History.List(ctx, application.DepositFilter{Class: class, Staff: staff, Channel: in.Channel, From: in.From, To: in.To, Limit: in.Limit}, in.Cursor)
	if err != nil {
		return nil, receiptProblem(err)
	}
	body := DepositList{Items: make([]CollectiveDeposit, len(rows))}
	for i, d := range rows {
		body.Items[i] = depositBody(d)
	}
	if next != "" {
		body.NextCursor = &next
	}
	return &result[DepositList]{Body: body}, nil
}

func (h *Savings) getDeposit(ctx context.Context, in *getDepositInput) (*result[CollectiveDeposit], error) {
	rows, _, err := h.History.List(ctx, application.DepositFilter{ID: &in.DepositID, Limit: 1}, "")
	if err != nil {
		return nil, receiptProblem(err)
	}
	if len(rows) == 0 {
		return nil, &app.ProblemDetails{Status: 404, Type: "https://cendekia.app/problems/not-found", Title: "Setoran tidak ditemukan"}
	}
	return &result[CollectiveDeposit]{Body: depositBody(rows[0])}, nil
}
