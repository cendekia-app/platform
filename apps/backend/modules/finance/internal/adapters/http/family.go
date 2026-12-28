package http

import (
	"context"
	"errors"
	nethttp "net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

// ChildMovement is one change of the child's balance.
type ChildMovement struct {
	ID           value.ID   `json:"id" format:"uuid" maxLength:"36"`
	PostedOn     value.Date `json:"postedOn" format:"date" maxLength:"10" example:"2027-01-11"`
	Kind         string     `json:"kind" enum:"deposit,deduction,withdrawal,payout,correction_reversal,correction_replacement,migration,other" example:"deposit"`
	Amount       int64      `json:"amount" format:"int64" minimum:"-9007199254740991" maximum:"9007199254740991" doc:"Signed change to the balance; positive raises it." example:"10000"`
	BalanceAfter int64      `json:"balanceAfter" format:"int64" minimum:"0" maximum:"9007199254740991" example:"260000"`
}

// SchemaDescription documents the schema.
func (ChildMovement) SchemaDescription() string { return "One change of the child's savings balance." }

// ChildSavings is the balance with one page of its history.
type ChildSavings struct {
	Balance    int64           `json:"balance" format:"int64" minimum:"0" maximum:"9007199254740991" example:"260000"`
	Status     string          `json:"status" enum:"active,frozen,closed" maxLength:"6"`
	Items      []ChildMovement `json:"items" maxItems:"50" nullable:"false" doc:"Newest first."`
	NextCursor *string         `json:"nextCursor,omitempty" maxLength:"200" pattern:"^[A-Za-z0-9_-]+$" nullable:"false"`
}

// SchemaDescription documents the schema.
func (ChildSavings) SchemaDescription() string {
	return "The savings of a guardian's own child, without money the school has not counted yet."
}

type childSavingsInput struct {
	Limit  int32  `query:"limit" minimum:"1" maximum:"50" default:"20" doc:"Maximum movements per page."`
	Cursor string `query:"cursor" maxLength:"200" pattern:"^[A-Za-z0-9_-]+$" doc:"Opaque token returned by the previous page."`
}

func (h *Savings) registerFamily(c app.Contracts) {
	app.Handle[childSavingsInput, result[ChildSavings]](c, app.ChildScope, "finance.account.read", huma.Operation{
		OperationID: "getChildSavings", Method: nethttp.MethodGet, Path: "/family/savings",
		Tags: []string{"savings"}, Summary: "Tabungan anak saya",
		Description: "The balance of the guardian's own child and what changed it, newest first. The read is audited. Problems: child-not-found, savings-not-opened, invalid-cursor.",
	}, h.childSavings)
}

func (h *Savings) childSavings(ctx context.Context, in *childSavingsInput) (*result[ChildSavings], error) {
	if h.Family.Store == nil {
		return nil, unavailable()
	}
	a, page, err := h.Family.Read(ctx, ledger.Page{Limit: in.Limit, Cursor: in.Cursor})
	if errors.Is(err, domain.ErrAccountNotFound) {
		return nil, &app.ProblemDetails{Status: 404, Type: "https://cendekia.app/problems/savings-not-opened", Title: "Anak ini belum punya tabungan di sekolah"}
	}
	if err != nil {
		return nil, accountProblem(err)
	}
	body := ChildSavings{Balance: int64(a.Balance), Status: a.Status, Items: make([]ChildMovement, len(page.Items))}
	for i, m := range page.Items {
		kind, _, err := domain.MovementKind(m.Source)
		if err != nil {
			kind = "other"
		}
		body.Items[i] = ChildMovement{ID: m.PostingID, PostedOn: m.On, Kind: kind, Amount: int64(m.Change), BalanceAfter: int64(m.BalanceAfter)}
	}
	if page.NextCursor != "" {
		body.NextCursor = &page.NextCursor
	}
	return &result[ChildSavings]{Body: body}, nil
}
