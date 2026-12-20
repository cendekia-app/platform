package http

import (
	"context"
	"encoding/json"
	"reflect"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

func (h *Savings) listDebitTasks(ctx context.Context, in *listSavingsTasksInput) (*result[SavingsTaskPage], error) {
	a, err := h.Debits.Caller(ctx, "task.read", false)
	if err != nil {
		return nil, debitProblem(err)
	}
	rows, err := h.Debits.Store.DebitTasks(ctx, a, in.Limit, in.Cursor)
	if err != nil {
		return nil, debitProblem(err)
	}
	page := SavingsTaskPage{Items: []SavingsTask{}}
	for i, t := range rows {
		if i == int(in.Limit) {
			page.NextCursor = new(rows[i-1].ID.String())
			break
		}
		page.Items = append(page.Items, SavingsTask{Kind: t.Kind, TargetID: &t.ID, Since: t.Since, Amount: t.Amount})
	}
	return &result[SavingsTaskPage]{Body: page}, nil
}

func debitResponses[T any](c app.Contracts) map[string]*huma.Response {
	out := documentResponses()
	out["200"].Content["application/json"].Schema = c.Unit.OpenAPI().Components.Schemas.Schema(reflect.TypeFor[T](), true, "")
	return out
}

func (h *Savings) debitDocument(ctx context.Context, d domain.DebitRequest, accept string) (*pdfOutput, error) {
	if accept == "application/pdf" {
		data, err := h.Debits.Receipt(ctx, d)
		if err != nil {
			return nil, debitProblem(err)
		}
		return printable(data, nil)
	}
	var body any
	if d.Kind == "deduction" {
		body = d.Deduction()
	} else {
		body = d.Withdrawal()
	}
	return &pdfOutput{Body: func(c huma.Context) {
		c.SetHeader("Content-Type", "application/json")
		c.SetHeader("Cache-Control", "private, no-store")
		_ = json.NewEncoder(c.BodyWriter()).Encode(body)
	}}, nil
}
