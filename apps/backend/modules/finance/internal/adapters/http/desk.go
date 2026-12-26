package http

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

type pinProblem struct {
	*app.ProblemDetails
	AttemptsLeft *int32     `json:"attemptsLeft,omitempty"`
	LockedUntil  *time.Time `json:"lockedUntil,omitempty"`
}

func markReplay(response huma.Context, replay bool) {
	if replay && response != nil {
		response.SetHeader("Idempotent-Replayed", "true")
	}
}
func (h *Savings) decideDebit(ctx context.Context, c application.DeskCommand, body DeskDecisionRequest, response huma.Context) (application.Deduction, error) {
	a, err := application.CashCaller(ctx, h.Requests.Roles, true)
	if err != nil {
		return application.Deduction{}, requestProblem(err)
	}
	c.GuardianID = body.GuardianID
	d, replay, err := h.Requests.Store.DecideDebit(ctx, a, c, body.PIN)
	markReplay(response, replay)
	if err != nil {
		return d, h.deskProblem(err, response)
	}
	return d, nil
}

// deskProblem explains a refused PIN with what is left to try, and anything else as requestProblem does.
func (h *Savings) deskProblem(err error, response huma.Context) error {
	var wrong *people.ErrPINIncorrect
	var locked *people.ErrPINLocked
	switch {
	case errors.As(err, &wrong):
		return &pinProblem{ProblemDetails: &app.ProblemDetails{Status: 422, Title: "PIN salah", Type: "https://cendekia.app/problems/pin-incorrect"}, AttemptsLeft: &wrong.AttemptsLeft}
	case errors.As(err, &locked):
		seconds := max(1, int((locked.Until.Sub(h.Requests.Clock.Now())+time.Second-1)/time.Second))
		if response != nil {
			response.SetHeader("Retry-After", strconv.Itoa(seconds))
		}
		return &pinProblem{ProblemDetails: &app.ProblemDetails{Status: 429, Title: "PIN terkunci sementara", Type: "https://cendekia.app/problems/pin-locked"}, LockedUntil: &locked.Until}
	case errors.Is(err, people.ErrPINNotSet):
		return cashError(422, "pin-not-set", "Wali belum membuat PIN")
	case errors.Is(err, people.ErrPINRateLimited):
		if response != nil {
			response.SetHeader("Retry-After", "60")
		}
		return cashError(429, "pin-rate-limited", "Terlalu banyak percobaan PIN")
	default:
		return requestProblem(err)
	}
}

func withdrawalBody(d application.Deduction, f debitFacts) Withdrawal {
	out := Withdrawal{ID: d.ID, AccountID: d.AccountID, StudentID: d.StudentID, StudentName: f.Student, RequestedByName: f.Name, RequestedByYou: f.You, Amount: d.Amount, PaidFromAccountID: d.PaidFromAccountID, Status: d.Status, Approval: (*Approval)(d.Approval), PostingDate: d.PostingDate, Note: d.Note, CancelReason: d.CancelReason, RequestedBy: d.RequestedBy, RequestedAt: d.RequestedAt, ExpiresAt: d.ExpiresAt, Version: d.Version}
	if d.ReceiptNumber != "" {
		out.ReceiptNumber = &d.ReceiptNumber
	}
	return out
}

func (h *Savings) createWithdrawal(ctx context.Context, in *createWithdrawalInput) (*result[Withdrawal], error) {
	a, err := application.CashCaller(ctx, h.Requests.Roles, true)
	if err != nil {
		return nil, requestProblem(err)
	}
	b := in.Body
	d, replay, err := h.Requests.Store.Withdraw(ctx, a, application.WithdrawCommand{Key: in.IdempotencyKey, AccountID: b.AccountID, PaidFromAccountID: b.PaidFromAccountID, Amount: b.Amount, Note: b.Note})
	if err != nil {
		return nil, requestProblem(err)
	}
	markReplay(in.response, replay)
	return &result[Withdrawal]{Body: h.writtenWithdrawal(ctx, "createWithdrawal", d)}, nil
}
func (h *Savings) cancelWithdrawal(ctx context.Context, in *cancelWithdrawalInput) (*result[Withdrawal], error) {
	a, err := application.CashCaller(ctx, h.Requests.Roles, true)
	if err != nil {
		return nil, requestProblem(err)
	}
	d, err := h.Requests.Store.CancelDebit(ctx, a, application.Decision{Kind: "withdrawal", ID: in.WithdrawalID, Version: cashVersion(in.IfMatch), Reason: in.Body.Reason})
	if err != nil {
		return nil, requestProblem(err)
	}
	return &result[Withdrawal]{Body: h.writtenWithdrawal(ctx, "cancelWithdrawal", d)}, nil
}

func (h *Savings) getDebit(ctx context.Context, kind string, id value.ID, accept string) (*pdfOutput, error) {
	if id == (value.ID{}) {
		return nil, requestProblem(domain.ErrCashMissing)
	}
	q, err := h.requestScope(ctx, kind+".read", application.RequestQuery{Kind: kind, ID: id, Limit: 1})
	if err != nil {
		return nil, err
	}
	rows, err := h.Requests.Store.Deductions(ctx, q)
	if err != nil {
		return nil, requestProblem(err)
	}
	if len(rows) == 0 {
		return nil, requestProblem(domain.ErrCashMissing)
	}
	d := rows[0]
	var data []byte
	if accept == "application/pdf" {
		data, err = h.debitPDF(ctx, kind, d)
		if err != nil {
			return nil, err
		}
	} else {
		accept = "application/json"
		data, err = h.debitJSON(ctx, kind, d)
		if err != nil {
			return nil, requestProblem(err)
		}
	}
	return &pdfOutput{Body: func(c huma.Context) {
		c.SetHeader("Content-Type", accept)
		c.SetHeader("Cache-Control", "private, no-store")
		c.SetHeader("Vary", "Accept")
		_, _ = c.BodyWriter().Write(data)
	}}, nil
}
func (h *Savings) debitJSON(ctx context.Context, kind string, d application.Deduction) ([]byte, error) {
	op := "getDeduction"
	if kind == "withdrawal" {
		op = "getWithdrawal"
	}
	facts, err := h.viewedDebits(ctx, op, kind, []application.Deduction{d})
	if err != nil {
		return nil, err
	}
	var body any = deductionBody(d, facts[0])
	if kind == "withdrawal" {
		body = withdrawalBody(d, facts[0])
	}
	data, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("render %s: %w", kind, err)
	}
	return data, nil
}
func (h *Savings) debitPDF(ctx context.Context, kind string, d application.Deduction) ([]byte, error) {
	if d.Status != "approved" || d.Approval == nil || d.Approval.DeskStaffID == nil || d.PostingDate == nil {
		return nil, cashError(409, "not-approved", "Permintaan belum disetujui")
	}
	r := h.Receipts
	if r.People == nil || r.Audit == nil {
		return nil, requestProblem(domain.ErrUnavailable)
	}
	student, err := r.People.Student(ctx, d.StudentID)
	if err != nil {
		return nil, requestProblem(err)
	}
	staff, err := r.People.Staff(ctx, *d.Approval.DeskStaffID, *d.PostingDate)
	if err != nil {
		return nil, requestProblem(err)
	}
	op := "getDeduction"
	if kind == "withdrawal" {
		op = "getWithdrawal"
	}
	err = r.Audit.RecordRead(ctx, audit.Read{Operation: op, Purpose: "print", TargetType: "finance." + kind, TargetCount: 1, TargetIDs: []value.ID{d.ID}})
	if err != nil {
		return nil, requestProblem(domain.ErrAuditUnavailable)
	}
	return application.DebitReceipt(d, student.FullName, staff.FullName), nil
}

func (h *Savings) payment(ctx context.Context, c application.PaymentCommand, response huma.Context) (*result[PurposePayment], error) {
	a, err := application.CashCaller(ctx, h.Requests.Roles, true)
	if err != nil {
		return nil, requestProblem(err)
	}
	p, replay, err := h.Requests.Store.Payment(ctx, a, c)
	if err != nil {
		return nil, requestProblem(err)
	}
	markReplay(response, replay)
	return &result[PurposePayment]{Body: h.payments(ctx, []application.PurposePayment{p})[0]}, nil
}
func (h *Savings) createPurposePayment(ctx context.Context, in *createPurposePaymentInput) (*result[PurposePayment], error) {
	b := in.Body
	return h.payment(ctx, application.PaymentCommand{Key: in.IdempotencyKey, Action: "create", Amount: b.Amount, PurposeID: b.PurposeID, PaidFromAccountID: b.PaidFromAccountID, Reference: b.Reference, Recipient: b.Recipient}, in.response)
}
func (h *Savings) approvePurposePayment(ctx context.Context, in *approvePurposePaymentInput) (*result[PurposePayment], error) {
	return h.payment(ctx, application.PaymentCommand{Key: in.IdempotencyKey, Action: "approve", Decision: application.Decision{ID: in.PaymentID, Version: cashVersion(in.IfMatch)}}, in.response)
}
func (h *Savings) rejectPurposePayment(ctx context.Context, in *rejectPurposePaymentInput) (*result[PurposePayment], error) {
	return h.payment(ctx, application.PaymentCommand{Action: "reject", Decision: application.Decision{ID: in.PaymentID, Version: cashVersion(in.IfMatch), Reason: in.Body.Reason}}, nil)
}
func (h *Savings) getDeduction(ctx context.Context, in *getDeductionInput) (*pdfOutput, error) {
	return h.getDebit(ctx, "deduction", in.DeductionID, in.Accept)
}
func (h *Savings) approveDeduction(ctx context.Context, in *approveDeductionInput) (*result[Deduction], error) {
	d, err := h.decideDebit(ctx, application.DeskCommand{ID: in.DeductionID, Kind: "deduction", Action: "approve", Key: in.IdempotencyKey, Version: cashVersion(in.IfMatch)}, in.Body, in.response)
	if err != nil {
		return nil, err
	}
	return &result[Deduction]{Body: h.writtenDeduction(ctx, "approveDeduction", d)}, nil
}
func (h *Savings) declineDeduction(ctx context.Context, in *declineDeductionInput) (*result[Deduction], error) {
	d, err := h.decideDebit(ctx, application.DeskCommand{ID: in.DeductionID, Kind: "deduction", Action: "decline", Key: in.IdempotencyKey, Version: cashVersion(in.IfMatch)}, in.Body, in.response)
	if err != nil {
		return nil, err
	}
	return &result[Deduction]{Body: h.writtenDeduction(ctx, "declineDeduction", d)}, nil
}
func (h *Savings) getWithdrawal(ctx context.Context, in *getWithdrawalInput) (*pdfOutput, error) {
	return h.getDebit(ctx, "withdrawal", in.WithdrawalID, in.Accept)
}
func (h *Savings) approveWithdrawal(ctx context.Context, in *approveWithdrawalInput) (*result[Withdrawal], error) {
	d, err := h.decideDebit(ctx, application.DeskCommand{ID: in.WithdrawalID, Kind: "withdrawal", Action: "approve", Key: in.IdempotencyKey, Version: cashVersion(in.IfMatch)}, in.Body, in.response)
	if err != nil {
		return nil, err
	}
	return &result[Withdrawal]{Body: h.writtenWithdrawal(ctx, "approveWithdrawal", d)}, nil
}
func (h *Savings) declineWithdrawal(ctx context.Context, in *declineWithdrawalInput) (*result[Withdrawal], error) {
	d, err := h.decideDebit(ctx, application.DeskCommand{ID: in.WithdrawalID, Kind: "withdrawal", Action: "decline", Key: in.IdempotencyKey, Version: cashVersion(in.IfMatch)}, in.Body, in.response)
	if err != nil {
		return nil, err
	}
	return &result[Withdrawal]{Body: h.writtenWithdrawal(ctx, "declineWithdrawal", d)}, nil
}
func (h *Savings) listWithdrawals(ctx context.Context, in *listWithdrawalsInput) (*result[WithdrawalPage], error) {
	q, err := h.requestScope(ctx, "withdrawal.read", application.RequestQuery{Kind: "withdrawal", Account: in.AccountID, Cursor: in.Cursor, Limit: in.Limit})
	if err != nil {
		return nil, err
	}
	if in.Status != "" {
		q.Status = []string{in.Status}
	}
	rows, err := h.Requests.Store.Deductions(ctx, q)
	if err != nil {
		return nil, requestProblem(err)
	}
	page := WithdrawalPage{}
	if limit := int(q.Limit); len(rows) > limit {
		next := rows[limit-1].ID.String()
		page.NextCursor, rows = &next, rows[:limit]
	}
	facts, err := h.viewedDebits(ctx, "listWithdrawals", "withdrawal", rows)
	if err != nil {
		return nil, requestProblem(err)
	}
	page.Items = make([]Withdrawal, len(rows))
	for i, d := range rows {
		page.Items[i] = withdrawalBody(d, facts[i])
	}
	return &result[WithdrawalPage]{Body: page}, nil
}
func (h *Savings) listPurposePayments(ctx context.Context, in *listPurposePaymentsInput) (*result[PurposePaymentPage], error) {
	q, err := h.requestScope(ctx, "purpose_payment.read", application.RequestQuery{Purpose: in.PurposeID, Cursor: in.Cursor, Limit: in.Limit})
	if err != nil {
		return nil, err
	}
	if in.Status != "" {
		q.Status = []string{in.Status}
	}
	rows, err := h.Requests.Store.Payments(ctx, q)
	if err != nil {
		return nil, requestProblem(err)
	}
	page := PurposePaymentPage{}
	if limit := int(q.Limit); len(rows) > limit {
		next := rows[limit-1].ID.String()
		page.NextCursor, rows = &next, rows[:limit]
	}
	page.Items = h.payments(ctx, rows)
	return &result[PurposePaymentPage]{Body: page}, nil
}

func (h *Savings) payments(ctx context.Context, rows []application.PurposePayment) []PurposePayment {
	asked := make([]maker, len(rows))
	for i, p := range rows {
		asked[i] = maker{Staff: p.RequestedBy, At: p.RequestedAt}
	}
	out := make([]PurposePayment, len(rows))
	facts := h.makers(ctx, asked)
	for i, p := range rows {
		f := facts[i]
		out[i] = PurposePayment{ID: p.ID, PurposeID: p.PurposeID, Amount: p.Amount, PaidFromAccountID: p.PaidFromAccountID, Recipient: p.Recipient, Reference: p.Reference, Status: p.Status, PostingDate: p.PostingDate, DecisionReason: p.DecisionReason, RequestedBy: p.RequestedBy, RequestedByName: f.Name, RequestedByYou: f.You, RequestedAt: p.RequestedAt, DecidedBy: p.DecidedBy, DecidedAt: p.DecidedAt, Version: p.Version}
	}
	return out
}
