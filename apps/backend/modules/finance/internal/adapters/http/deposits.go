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

// DepositLine is the amount deposited into one account.
type DepositLine struct {
	AccountID value.ID `json:"accountId" format:"uuid" maxLength:"36" example:"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69"`
	Amount    int64    `json:"amount" minimum:"1" maximum:"100000000" example:"10000" doc:"Rupiah, at most Rp 100.000.000 per line"`
}

// SchemaDescription describes the type in the OpenAPI document.
func (DepositLine) SchemaDescription() string { return "The amount one student deposits." }

// CollectiveDepositRequest is a homeroom teacher's deposit for up to 60 students.
type CollectiveDepositRequest struct {
	ClassGroupID *value.ID     `json:"classGroupId,omitempty" format:"uuid" maxLength:"36" doc:"Required only when the teacher is homeroom of more than one class group." nullable:"false"`
	Note         string        `json:"note,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" example:"Setoran Senin"`
	Lines        []DepositLine `json:"lines" minItems:"1" maxItems:"60"`
}

// SchemaDescription describes the type in the OpenAPI document.
func (CollectiveDepositRequest) SchemaDescription() string {
	return "A homeroom teacher's deposit for up to 60 students, recorded all at once or not at all."
}

// CollectiveDeposit is the recorded deposit batch.
type CollectiveDeposit struct {
	Channel      *string             `json:"channel,omitempty" enum:"collective,teller" nullable:"false"`
	ClassGroupID *value.ID           `json:"classGroupId,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	PostedOn     *value.Date         `json:"postedOn,omitempty" format:"date" maxLength:"10" nullable:"false"`
	RecordedBy   *value.ID           `json:"recordedBy,omitempty" format:"uuid" maxLength:"36" doc:"StaffID." nullable:"false"`
	Note         *string             `json:"note,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
	Lines        []DepositLineRecord `json:"lines,omitempty" minItems:"1" maxItems:"60" nullable:"false"`

	ID    value.ID `json:"id" format:"uuid" maxLength:"36" example:"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a71"`
	Total int64    `json:"total" minimum:"1" maximum:"6000000000" example:"10000"`
	Count int32    `json:"count" minimum:"1" maximum:"60" example:"1"`
}

// SchemaDescription describes the type in the OpenAPI document.
func (CollectiveDeposit) SchemaDescription() string {
	return "The recorded deposit batch: its ID, total and number of lines."
}

type depositInput struct {
	response       huma.Context
	IdempotencyKey string `header:"Idempotency-Key" required:"true" minLength:"1" maxLength:"64" pattern:"^[A-Za-z0-9_-]+$" doc:"One key per form submission, so a retry never records the deposit twice." example:"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69"`
	Body           CollectiveDepositRequest
}

func (in *depositInput) Resolve(ctx huma.Context) []error { in.response = ctx; return nil }

type depositOutput struct {
	Body *CollectiveDeposit
}

func (h *Savings) registerDeposits(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "createCollectiveDeposit", Method: nethttp.MethodPost, Path: "/savings/deposits/collective",
		Tags: []string{"savings"}, Summary: "Setoran kolektif oleh wali kelas",
		Description:   "One deposit for many students at once. Either every line is recorded or none is.",
		RequestBody:   &huma.RequestBody{Description: "The deposit lines, at most one per student account."},
		DefaultStatus: nethttp.StatusCreated,
		Errors:        []int{nethttp.StatusBadRequest, nethttp.StatusUnauthorized, nethttp.StatusUnprocessableEntity, nethttp.StatusNotImplemented},
		Metadata:      map[string]any{"permission": "finance.deposit.create"},
		Extensions:    map[string]any{"x-permission": "finance.deposit.create", "x-scope": "unit"},
	}, h.deposit)
}

func (h *Savings) deposit(ctx context.Context, in *depositInput) (*depositOutput, error) {
	d := domain.CollectiveDeposit{Key: in.IdempotencyKey, Note: in.Body.Note, Lines: make([]domain.DepositLine, len(in.Body.Lines))}
	for i, l := range in.Body.Lines {
		d.Lines[i] = domain.DepositLine{AccountID: l.AccountID, Amount: value.Rupiah(l.Amount)}
	}
	// Keep the original unsigned local demo journey separate from signed-in deposits.
	if !h.LocalDemo || in.Body.ClassGroupID != nil {
		request := domain.Submission{CollectiveDeposit: d}
		if in.Body.ClassGroupID != nil {
			request.Class = *in.Body.ClassGroupID
		}
		result, err := h.record(ctx, in.response, request)
		if err != nil {
			return nil, err
		}
		return &depositOutput{Body: &result}, nil
	}
	rc, err := h.savings.Deposit(ctx, d)
	if errors.Is(err, domain.ErrIdempotencyKeyReused) || errors.Is(err, domain.ErrNotCleared) {
		return nil, depositProblem(err)
	}
	if isValidation(err) {
		return nil, app.Problem(nethttp.StatusUnprocessableEntity, "Setoran belum bisa dicatat", err)
	}
	if err != nil {
		return nil, err
	}
	if rc.Replayed {
		in.response.SetHeader("Idempotent-Replayed", "true")
	}
	return &depositOutput{Body: &CollectiveDeposit{
		ID: rc.BatchID, Total: int64(rc.Total),
		Count: int32(rc.Count), //nolint:gosec // a deposit has at most domain.MaxLinesPerDeposit (60) lines.
	}}, nil
}

func isValidation(err error) bool {
	return errors.Is(err, domain.ErrEmptyDeposit) || errors.Is(err, domain.ErrTooManyLines) ||
		errors.Is(err, domain.ErrDuplicateAccount) || errors.Is(err, domain.ErrAccountNotFound) ||
		errors.Is(err, domain.ErrAmountTooLarge) || errors.Is(err, domain.ErrIdempotencyKeyReused) ||
		errors.Is(err, value.ErrNegativeAmount)
}
