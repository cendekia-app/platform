package http

import (
	nethttp "net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// SavingsCardSummary is the card summary embedded in SavingsAccount.
type SavingsCardSummary struct {
	ID      value.ID `json:"id" format:"uuid" maxLength:"36" example:"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a76"`
	Status  string   `json:"status" enum:"active,blocked" example:"active"`
	Version int32    `json:"version" format:"int32" minimum:"1" maximum:"2147483647" doc:"Card version to send in If-Match when blocking the card." example:"1"`
}

// SchemaDescription describes SavingsCardSummary in the OpenAPI document.
func (SavingsCardSummary) SchemaDescription() string {
	return "Summary of a savings account's matched or active card."
}

// SavingsCard is a student's physical savings card carrying a random QR code.
type SavingsCard struct {
	ID        value.ID   `json:"id" format:"uuid" maxLength:"36" example:"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a76"`
	AccountID value.ID   `json:"accountId" format:"uuid" maxLength:"36" example:"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69"`
	Code      string     `json:"code" minLength:"26" maxLength:"26" pattern:"^[A-Z2-7]{26}$" example:"ABCDEFGHIJKLMNOPQRSTUVWXYZ"`
	Status    string     `json:"status" enum:"active,blocked" example:"active"`
	IssuedAt  time.Time  `json:"issuedAt" format:"date-time" example:"2027-01-11T02:15:00Z"`
	BlockedAt *time.Time `json:"blockedAt,omitempty" format:"date-time" nullable:"false" example:"2027-01-12T03:00:00Z"`
	Version   int32      `json:"version" format:"int32" minimum:"1" maximum:"2147483647" example:"1"`
}

// SchemaDescription describes SavingsCard in the OpenAPI document.
func (SavingsCard) SchemaDescription() string {
	return "A student's savings card with its random base32 code and status."
}

// BlockSavingsCardRequest blocks an active savings card with a reason.
type BlockSavingsCardRequest struct {
	Reason string `json:"reason" enum:"lost,damaged,misuse,replaced" example:"lost"`
}

// SchemaDescription describes BlockSavingsCardRequest in the OpenAPI document.
func (BlockSavingsCardRequest) SchemaDescription() string {
	return "Reason for blocking an active savings card."
}

type issueSavingsCardInput struct {
	AccountID      value.ID `path:"accountId" format:"uuid" maxLength:"36" doc:"ID of the savings account." example:"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69"`
	IdempotencyKey string   `header:"Idempotency-Key" required:"true" minLength:"1" maxLength:"64" pattern:"^[A-Za-z0-9_-]+$" doc:"One key per form submission, so a retry never issues a duplicate card." example:"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69"`
}

type blockSavingsCardInput struct {
	CardID  value.ID `path:"cardId" format:"uuid" maxLength:"36" doc:"ID of the savings card." example:"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a76"`
	IfMatch string   `header:"If-Match" minLength:"3" maxLength:"12" pattern:"^\"[1-9][0-9]{0,9}\"$" doc:"Expected card version ETag, for example \"1\". Without it the request answers 428 precondition-required."`
	Body    BlockSavingsCardRequest
}

type getSavingsCardSheetInput struct {
	ClassGroupID value.ID `query:"classGroupId" required:"true" format:"uuid" maxLength:"36" doc:"ID of the class group." example:"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a77"`
	Accept       string   `header:"Accept" enum:"application/pdf" default:"application/pdf" doc:"Requested document media type."`
}

func registerCardContracts(c app.Contracts) {
	app.Stub[issueSavingsCardInput, result[SavingsCard]](c, "unit", "finance.savings_card.create", huma.Operation{
		OperationID: "issueSavingsCard", Method: nethttp.MethodPost, Path: "/savings/accounts/{accountId}/cards",
		Tags: []string{"savings"}, Summary: "Terbitkan kartu tabungan",
		Description:   "Issues a new card with a random 26-character code for an active savings account and blocks any previous active card. Problems: invalid-status.",
		DefaultStatus: nethttp.StatusCreated,
		Errors:        []int{nethttp.StatusConflict},
	})
	app.Stub[blockSavingsCardInput, result[SavingsCard]](c, "unit", "finance.savings_card.block", huma.Operation{
		OperationID: "blockSavingsCard", Method: nethttp.MethodPost, Path: "/savings/cards/{cardId}/block",
		Tags: []string{"savings"}, Summary: "Blokir kartu tabungan",
		Description: "Blocks an active savings card with a reason; the account balance stays safe. Problems: invalid-status.",
		Errors:      ifMatchErrors(),
	})
	app.Stub[getSavingsCardSheetInput, pdfOutput](c, "unit", "finance.card.read", huma.Operation{
		OperationID: "getSavingsCardSheet", Method: nethttp.MethodGet, Path: "/savings/cards/sheet",
		Tags: []string{"savings"}, Summary: "Cetak lembar kartu tabungan kelas PDF",
		Description: "Renders a PDF sheet of active savings cards with QR codes for every student in the class group.",
		Responses:   pdfResponse(),
	})
}

// Resolve answers 428 when If-Match is missing.
func (in *blockSavingsCardInput) Resolve(huma.Context) []error { return requireIfMatch(in.IfMatch) }
