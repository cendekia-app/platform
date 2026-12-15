package http

import (
	"context"
	"errors"
	nethttp "net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

// SavingsAccount is one student's savings account.
type SavingsAccount struct {
	ID        value.ID `json:"id" format:"uuid" maxLength:"36" example:"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69"`
	StudentID value.ID `json:"studentId" format:"uuid" maxLength:"36" example:"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a70"`
	Balance   int64    `json:"balance" minimum:"0" maximum:"1000000000000" example:"250000" doc:"Saldo dalam rupiah"`
}

// SchemaDescription describes the type in the OpenAPI document.
func (SavingsAccount) SchemaDescription() string {
	return "One student's savings account and its balance in rupiah."
}

type getAccountInput struct {
	AccountID value.ID `path:"accountId" format:"uuid" maxLength:"36" doc:"ID of the savings account." example:"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69"`
}

type getAccountOutput struct {
	Body *SavingsAccount
}

func (h *Savings) registerAccounts(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "getSavingsAccount", Method: nethttp.MethodGet, Path: "/savings/accounts/{accountId}",
		Tags: []string{"savings"}, Summary: "Balance and identity of one savings account",
		Description: "Returns the account if it belongs to the unit in X-Unit-ID; an account of another unit is not found.",
		Errors:      []int{nethttp.StatusBadRequest, nethttp.StatusUnauthorized, nethttp.StatusNotFound},
		Metadata:    map[string]any{"permission": "finance.account.read"},
	}, h.getAccount)
}

func (h *Savings) getAccount(ctx context.Context, in *getAccountInput) (*getAccountOutput, error) {
	acc, err := h.savings.Account(ctx, in.AccountID)
	if errors.Is(err, domain.ErrAccountNotFound) {
		return nil, app.Problem(nethttp.StatusNotFound, domain.ErrAccountNotFound.Error(), nil)
	}
	if err != nil {
		return nil, err
	}
	return &getAccountOutput{Body: &SavingsAccount{ID: acc.ID, StudentID: acc.StudentID, Balance: int64(acc.Balance)}}, nil
}
