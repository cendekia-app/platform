package http

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

func (h *Savings) resolveHandover(ctx context.Context, in *resolveHandoverInput) (*result[Handover], error) {
	return h.changeHandover(ctx, domain.HandoverCommand{Action: "resolve", Key: in.IdempotencyKey, ID: in.HandoverID, Version: cashVersion(in.IfMatch), Note: in.Body.Note}, in.response)
}

func (h *Savings) createShortageSettlement(ctx context.Context, in *createShortageSettlementInput) (*result[ShortageSettlement], error) {
	c := application.SettlementCommand{ID: in.DifferenceID, Key: in.IdempotencyKey, Amount: in.Body.Amount, Version: cashVersion(in.IfMatch)}
	if in.Body.Note != nil {
		c.Note = *in.Body.Note
	}
	r, replay, err := h.Differences.Settle(ctx, c)
	if err != nil {
		return nil, cashProblem(err)
	}
	if replay && in.response != nil {
		in.response.SetHeader("Idempotent-Replayed", "true")
	}
	return &result[ShortageSettlement]{Body: ShortageSettlement{ID: r.ID, DifferenceID: r.DifferenceID, Amount: r.Amount, OutstandingAmount: r.Outstanding, BusinessDate: r.On, CreatedAt: r.Created, CreatedBy: r.CreatedBy}}, nil
}

func (h *Savings) listCashDifferences(ctx context.Context, in *listCashDifferencesInput) (*result[CashDifferencePage], error) {
	q := application.DifferenceFilter{Kind: in.Kind, Status: in.Status, Limit: in.Limit}
	var err error
	if in.HolderStaffID != "" {
		q.Holder, err = value.ParseID(in.HolderStaffID)
		if err != nil {
			return nil, cashProblem(domain.ErrCashInvalid)
		}
	}
	if in.Cursor != "" {
		q.After, err = value.ParseID(in.Cursor)
		if err != nil {
			return nil, cashProblem(domain.ErrCursor)
		}
	}
	rows, err := h.Differences.List(ctx, q)
	if err != nil {
		return nil, cashProblem(err)
	}
	page := CashDifferencePage{Items: []CashDifference{}}
	for i, d := range rows {
		if i == int(q.Limit) && i > 0 {
			page.NextCursor = new(rows[i-1].ID.String())
			break
		}
		page.Items = append(page.Items, CashDifference{ID: d.ID, Source: d.Source, SourceID: d.SourceID, CustodyAccountID: d.Cash, HolderStaffID: d.Holder, HolderName: d.HolderName, Kind: d.Kind, Amount: d.Amount, OutstandingAmount: d.Outstanding, Status: d.Status, BusinessDate: d.On, CreatedAt: d.Created, Version: d.Version})
	}
	return &result[CashDifferencePage]{Body: page}, nil
}
