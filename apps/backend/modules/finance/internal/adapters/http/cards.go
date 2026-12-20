package http

import (
	"context"
	"errors"
	nethttp "net/http"
	"strconv"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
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
	response       huma.Context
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

func (h *Savings) registerCardContracts(c app.Contracts) {
	app.Handle[issueSavingsCardInput, result[SavingsCard]](c, "unit", "finance.savings_card.create", huma.Operation{
		OperationID: "issueSavingsCard", Method: nethttp.MethodPost, Path: "/savings/accounts/{accountId}/cards",
		Tags: []string{"savings"}, Summary: "Terbitkan kartu tabungan",
		Description:   "Issues a new card with a random 26-character code for an active savings account and blocks any previous active card. Problems: invalid-status.",
		DefaultStatus: nethttp.StatusCreated,
		Errors:        []int{nethttp.StatusConflict},
	}, h.issueCard)
	app.Handle[blockSavingsCardInput, result[SavingsCard]](c, "unit", "finance.savings_card.block", huma.Operation{
		OperationID: "blockSavingsCard", Method: nethttp.MethodPost, Path: "/savings/cards/{cardId}/block",
		Tags: []string{"savings"}, Summary: "Blokir kartu tabungan",
		Description: "Blocks an active savings card with a reason; the account balance stays safe. Problems: invalid-status.",
		Errors:      ifMatchErrors(),
	}, h.blockCard)
	app.Handle[getSavingsCardSheetInput, pdfOutput](c, "unit", "finance.card.read", huma.Operation{
		OperationID: "getSavingsCardSheet", Method: nethttp.MethodGet, Path: "/savings/cards/sheet",
		Tags: []string{"savings"}, Summary: "Cetak lembar kartu tabungan kelas PDF",
		Description: "Renders a PDF sheet of active savings cards with QR codes for every student in the class group.",
		Responses:   pdfResponse(),
	}, h.cardSheet)
}

// Resolve answers 428 when If-Match is missing.
func (in *blockSavingsCardInput) Resolve(huma.Context) []error { return requireIfMatch(in.IfMatch) }

func (in *issueSavingsCardInput) Resolve(ctx huma.Context) []error { in.response = ctx; return nil }

func documentProblem(err error) error {
	var problem *app.ProblemDetails
	if errors.As(accountProblem(err), &problem) {
		return problem
	}
	return app.Problem(503, "Layanan tabungan belum tersedia", nil)
}

func cardResponse(c domain.IssuedCard, err error) (*result[SavingsCard], error) {
	if err != nil {
		return nil, documentProblem(err)
	}
	return &result[SavingsCard]{Body: SavingsCard{ID: c.ID, AccountID: c.Account, Code: c.Code, Status: c.Status, IssuedAt: c.IssuedAt, BlockedAt: c.BlockedAt, Version: c.Version}}, nil
}

func (h *Savings) issueCard(ctx context.Context, in *issueSavingsCardInput) (*result[SavingsCard], error) {
	if h.Documents == nil {
		return nil, unavailable()
	}
	c, err := h.Documents.Issue(ctx, in.AccountID, in.IdempotencyKey)
	if err == nil && c.Replayed {
		in.response.SetHeader("Idempotent-Replayed", "true")
	}
	return cardResponse(c, err)
}

func (h *Savings) blockCard(ctx context.Context, in *blockSavingsCardInput) (*result[SavingsCard], error) {
	if h.Documents == nil {
		return nil, unavailable()
	}
	v, err := strconv.ParseInt(strings.Trim(in.IfMatch, "\""), 10, 32)
	if err != nil {
		return nil, accountProblem(domain.ErrStaleVersion)
	}
	return cardResponse(h.Documents.Block(ctx, in.CardID, int32(v), in.Body.Reason))
}

func (h *Savings) cardSheet(ctx context.Context, in *getSavingsCardSheetInput) (*pdfOutput, error) {
	if h.Documents == nil || h.Documents.Org == nil || h.Documents.Classes == nil || !h.canRead() {
		return nil, unavailable()
	}
	return printable(h.Documents.Sheet(ctx, in.ClassGroupID))
}

func printable(data []byte, err error) (*pdfOutput, error) {
	if err != nil {
		return nil, documentProblem(err)
	}
	return &pdfOutput{Body: func(ctx huma.Context) {
		ctx.SetHeader("Content-Type", "application/pdf")
		ctx.SetHeader("Cache-Control", "private, no-store")
		_, _ = ctx.BodyWriter().Write(data)
	}}, nil
}
