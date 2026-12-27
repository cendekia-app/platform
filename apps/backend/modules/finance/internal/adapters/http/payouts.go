package http

import (
	"context"
	"encoding/json"
	"fmt"
	nethttp "net/http"
	"reflect"
	"strconv"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

type listPayoutBatchesInput struct {
	Status []string `query:"status,explode" enum:"waiting,open,closed,rejected,cancelled" maxItems:"5" doc:"Filter by status."`
	SavingsPageParams
}

type createPayoutBatchInput struct {
	response huma.Context
	SubmissionKey
	Body CreatePayoutBatchRequest
}

func (in *createPayoutBatchInput) Resolve(ctx huma.Context) []error { in.response = ctx; return nil }

type getPayoutBatchInput struct {
	BatchID value.ID `path:"batchId" format:"uuid" maxLength:"36" doc:"Identifier of the payout."`
}

type decidePayoutBatchInput struct {
	ExpectedVersion
	BatchID value.ID `path:"batchId" format:"uuid" maxLength:"36" doc:"Identifier of the payout."`
}

type rejectPayoutBatchInput struct {
	ExpectedVersion
	BatchID value.ID `path:"batchId" format:"uuid" maxLength:"36" doc:"Identifier of the payout."`
	Body    RejectRequest
}

type cancelPayoutBatchInput struct {
	ExpectedVersion
	BatchID value.ID `path:"batchId" format:"uuid" maxLength:"36" doc:"Identifier of the payout."`
	Body    CancelRequest
}

type listDuePayoutsInput struct {
	Q            string `query:"q" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"Part of the pupil's name."`
	ClassGroupID string `query:"classGroupId" format:"uuid" maxLength:"36" doc:"Filter by class group ID."`
	Left         bool   `query:"left" doc:"Only pupils who left the school."`
	Limit        int32  `query:"limit" minimum:"1" maximum:"200" default:"50" doc:"Maximum records per page."`
	Cursor       string `query:"cursor" maxLength:"9" pattern:"^[1-9][0-9]*$" doc:"Opaque token from the previous page."`
}

type listPayoutsInput struct {
	BatchID string `query:"batchId" format:"uuid" maxLength:"36" doc:"Filter by payout ID."`
	SavingsPageParams
}

type payPayoutInput struct {
	response huma.Context
	SubmissionKey
	Body PayPayoutRequest
}

func (in *payPayoutInput) Resolve(ctx huma.Context) []error { in.response = ctx; return nil }

type getPayoutInput struct {
	Accept   string   `header:"Accept" enum:"application/json,application/pdf,*/*" default:"application/json" doc:"Requested representation."`
	PayoutID value.ID `path:"payoutId" format:"uuid" maxLength:"36" doc:"Identifier of the payment."`
}

func (h *Savings) registerPayoutContracts(c app.Contracts) {
	h.registerPayoutBatchContracts(c)
	app.Handle[listDuePayoutsInput, result[DuePayoutPage]](c, "unit", "finance.payout.read", huma.Operation{
		OperationID: "listDuePayouts", Method: nethttp.MethodGet, Path: "/savings/due-payouts",
		Tags: []string{"savings"}, Summary: "Tabungan siap dibayar",
		Description: "List savings that may be handed back today, by pupil name: classes whose payout day has come and pupils who left.",
	}, h.listDuePayouts)
	app.Handle[listPayoutsInput, result[PayoutPage]](c, "unit", "finance.payout.read", huma.Operation{
		OperationID: "listPayouts", Method: nethttp.MethodGet, Path: "/savings/payouts",
		Tags: []string{"savings"}, Summary: "Tabungan yang sudah dibayar",
		Description: "List payments, newest first.",
	}, h.listPayouts)
	app.Handle[payPayoutInput, result[Payout]](c, "unit", "finance.payout_line.pay", huma.Operation{
		OperationID: "payPayout", Method: nethttp.MethodPost, Path: "/savings/payouts",
		Tags: []string{"savings"}, Summary: "Bayarkan tabungan",
		Description:   "Hand the whole balance to a guardian. Problems: payout-not-due, payout-amount-changed, account-frozen, account-not-active, debit-pending, deposit-pending, nothing-to-pay, insufficient-cash, custody-account-not-yours, guardian-not-linked, pin-incorrect, pin-not-set, pin-locked.",
		DefaultStatus: nethttp.StatusCreated,
		RequestBody:   &huma.RequestBody{Description: "Payment request."},
		Errors:        []int{nethttp.StatusConflict},
	}, h.payPayout)
	responses := documentResponses()
	responses["200"].Content["application/json"].Schema = c.Unit.OpenAPI().Components.Schemas.Schema(reflect.TypeFor[Payout](), true, "")
	app.Handle[getPayoutInput, pdfOutput](c, "unit", "finance.payout.read", huma.Operation{
		OperationID: "getPayout", Method: nethttp.MethodGet, Path: "/savings/payouts/{payoutId}",
		Tags: []string{"savings"}, Summary: "Rincian pembayaran tabungan",
		Description: "Get a payment, or its receipt as PDF.",
		Responses:   responses,
	}, h.getPayout)
}

func (h *Savings) registerPayoutBatchContracts(c app.Contracts) {
	app.Handle[listPayoutBatchesInput, result[PayoutBatchPage]](c, "unit", "finance.payout.read", huma.Operation{
		OperationID: "listPayoutBatches", Method: nethttp.MethodGet, Path: "/savings/payout-batches",
		Tags: []string{"savings"}, Summary: "Daftar pembagian tabungan",
		Description: "List payout days, newest first.",
	}, h.listPayoutBatches)
	app.Handle[createPayoutBatchInput, result[PayoutBatch]](c, "unit", "finance.payout_batch.create", huma.Operation{
		OperationID: "createPayoutBatch", Method: nethttp.MethodPost, Path: "/savings/payout-batches",
		Tags: []string{"savings"}, Summary: "Rencanakan pembagian tabungan",
		Description:   "Plan a payout day. Problems: payout-date-past, payout-class-missing, payout-class-busy, payout-nothing.",
		DefaultStatus: nethttp.StatusCreated,
		RequestBody:   &huma.RequestBody{Description: "The day and the classes."},
		Errors:        []int{nethttp.StatusConflict},
	}, h.createPayoutBatch)
	app.Handle[getPayoutBatchInput, result[PayoutBatch]](c, "unit", "finance.payout.read", huma.Operation{
		OperationID: "getPayoutBatch", Method: nethttp.MethodGet, Path: "/savings/payout-batches/{batchId}",
		Tags: []string{"savings"}, Summary: "Rincian pembagian tabungan",
		Description: "Get a payout day.",
	}, h.getPayoutBatch)
	app.Handle[decidePayoutBatchInput, result[PayoutBatch]](c, "unit", "finance.payout_batch.approve", huma.Operation{
		OperationID: "approvePayoutBatch", Method: nethttp.MethodPost, Path: "/savings/payout-batches/{batchId}/approve",
		Tags: []string{"savings"}, Summary: "Setujui pembagian tabungan",
		Description: "Approve a payout day. Problems: payout-state, same-person-refused.",
		Errors:      ifMatchErrors(),
	}, h.approvePayoutBatch)
	app.Handle[rejectPayoutBatchInput, result[PayoutBatch]](c, "unit", "finance.payout_batch.approve", huma.Operation{
		OperationID: "rejectPayoutBatch", Method: nethttp.MethodPost, Path: "/savings/payout-batches/{batchId}/reject",
		Tags: []string{"savings"}, Summary: "Kembalikan pembagian tabungan",
		Description: "Send a payout day back. Problems: payout-state, same-person-refused.",
		RequestBody: &huma.RequestBody{Description: "Reject request."},
		Errors:      ifMatchErrors(),
	}, h.rejectPayoutBatch)
	app.Handle[cancelPayoutBatchInput, result[PayoutBatch]](c, "unit", "finance.payout_batch.cancel", huma.Operation{
		OperationID: "cancelPayoutBatch", Method: nethttp.MethodPost, Path: "/savings/payout-batches/{batchId}/cancel",
		Tags: []string{"savings"}, Summary: "Batalkan pembagian tabungan",
		Description: "Cancel a payout day nobody was paid in. Problems: payout-state, payout-has-payments.",
		RequestBody: &huma.RequestBody{Description: "Cancel request."},
		Errors:      ifMatchErrors(),
	}, h.cancelPayoutBatch)
	app.Handle[decidePayoutBatchInput, result[PayoutBatch]](c, "unit", "finance.payout_batch.close", huma.Operation{
		OperationID: "closePayoutBatch", Method: nethttp.MethodPost, Path: "/savings/payout-batches/{batchId}/close",
		Tags: []string{"savings"}, Summary: "Akhiri pembagian tabungan",
		Description: "End a payout day. Savings nobody collected stay in the pupils' accounts. Problems: payout-state.",
		Errors:      ifMatchErrors(),
	}, h.closePayoutBatch)
}

// classNames labels classes, looking each one up once. A class without a name stays unnamed.
func (h *Savings) classNames(ctx context.Context) func(*value.ID) *string {
	known := map[value.ID]*string{}
	return func(id *value.ID) *string {
		if id == nil || h.Payouts.Classes == nil {
			return nil
		}
		if name, ok := known[*id]; ok {
			return name
		}
		var label *string
		name, err := h.Payouts.Classes.ClassName(ctx, *id)
		if err != nil {
			lookupFailed(ctx, err)
		} else {
			label = &name
		}
		known[*id] = label
		return label
	}
}

func (h *Savings) payoutBatches(ctx context.Context, rows []domain.PayoutBatch) []PayoutBatch {
	asked, decided := make([]maker, len(rows)), make([]maker, 0, len(rows))
	for i, b := range rows {
		asked[i] = maker{Staff: b.RequestedBy, At: b.RequestedAt}
		if b.DecidedBy != nil {
			decided = append(decided, maker{Staff: *b.DecidedBy, At: *b.DecidedAt})
		}
	}
	makers, checkers := h.makers(ctx, asked), make([]makerFacts, len(decided))
	h.nameMakers(ctx, decided, checkers)
	names := h.classNames(ctx)
	out := make([]PayoutBatch, len(rows))
	for i, b := range rows {
		out[i] = PayoutBatch{ID: b.ID, PayOn: b.PayOn, Status: b.Status, Classes: make([]PayoutClass, len(b.Classes)), Reason: b.Reason, RequestedBy: b.RequestedBy,
			RequestedByName: makers[i].Name, RequestedByYou: makers[i].You, RequestedAt: b.RequestedAt, DecidedAt: b.DecidedAt, EndedAt: b.EndedAt, Version: b.Version}
		if b.DecidedBy != nil {
			out[i].DecidedByName, checkers = checkers[0].Name, checkers[1:]
		}
		for j, c := range b.Classes {
			out[i].Classes[j] = PayoutClass{ClassGroupID: c.Class, ClassName: names(&c.Class), RemainingCount: c.Remaining, RemainingAmount: c.RemainingAmount, PaidCount: c.Paid, PaidAmount: c.PaidAmount}
		}
	}
	return out
}

func beforeCursor(cursor string) (value.ID, error) {
	if cursor == "" {
		return value.ID{}, nil
	}
	id, err := value.ParseID(cursor)
	if err != nil {
		return id, cashError(422, "invalid-cursor", "Halaman tidak valid")
	}
	return id, nil
}

func (h *Savings) payoutsReady() error {
	if h.Payouts.Store == nil {
		return requestProblem(domain.ErrUnavailable)
	}
	return nil
}

func (h *Savings) listPayoutBatches(ctx context.Context, in *listPayoutBatchesInput) (*result[PayoutBatchPage], error) {
	if err := h.payoutsReady(); err != nil {
		return nil, err
	}
	before, err := beforeCursor(in.Cursor)
	if err != nil {
		return nil, err
	}
	rows, err := h.Payouts.Batches(ctx, application.PayoutFilter{Status: in.Status, Before: before, Limit: in.Limit + 1})
	if err != nil {
		return nil, requestProblem(err)
	}
	page := PayoutBatchPage{}
	if limit := int(in.Limit); len(rows) > limit {
		next := rows[limit-1].ID.String()
		page.NextCursor, rows = &next, rows[:limit]
	}
	page.Items = h.payoutBatches(ctx, rows)
	return &result[PayoutBatchPage]{Body: page}, nil
}

func (h *Savings) getPayoutBatch(ctx context.Context, in *getPayoutBatchInput) (*result[PayoutBatch], error) {
	if err := h.payoutsReady(); err != nil {
		return nil, err
	}
	rows, err := h.Payouts.Batches(ctx, application.PayoutFilter{ID: in.BatchID, Limit: 1})
	if err == nil && (len(rows) == 0 || in.BatchID == (value.ID{})) {
		err = domain.ErrCashMissing
	}
	if err != nil {
		return nil, requestProblem(err)
	}
	return &result[PayoutBatch]{Body: h.payoutBatches(ctx, rows)[0]}, nil
}

func (h *Savings) createPayoutBatch(ctx context.Context, in *createPayoutBatchInput) (*result[PayoutBatch], error) {
	if err := h.payoutsReady(); err != nil {
		return nil, err
	}
	b, replay, err := h.Payouts.Plan(ctx, domain.PayoutPlan{Key: in.IdempotencyKey, PayOn: in.Body.PayOn, Classes: in.Body.ClassGroupIDs})
	if err != nil {
		return nil, requestProblem(err)
	}
	markReplay(in.response, replay)
	return &result[PayoutBatch]{Body: h.payoutBatches(ctx, []domain.PayoutBatch{b})[0]}, nil
}

func (h *Savings) decidePayout(ctx context.Context, d domain.PayoutDecision, ifMatch string) (*result[PayoutBatch], error) {
	if err := h.payoutsReady(); err != nil {
		return nil, err
	}
	d.Version = cashVersion(ifMatch)
	b, err := h.Payouts.Decide(ctx, d)
	if err != nil {
		return nil, requestProblem(err)
	}
	return &result[PayoutBatch]{Body: h.payoutBatches(ctx, []domain.PayoutBatch{b})[0]}, nil
}

func (h *Savings) approvePayoutBatch(ctx context.Context, in *decidePayoutBatchInput) (*result[PayoutBatch], error) {
	return h.decidePayout(ctx, domain.PayoutDecision{ID: in.BatchID, Action: "approve"}, in.IfMatch)
}

func (h *Savings) rejectPayoutBatch(ctx context.Context, in *rejectPayoutBatchInput) (*result[PayoutBatch], error) {
	return h.decidePayout(ctx, domain.PayoutDecision{ID: in.BatchID, Action: "reject", Reason: in.Body.Reason}, in.IfMatch)
}

func (h *Savings) cancelPayoutBatch(ctx context.Context, in *cancelPayoutBatchInput) (*result[PayoutBatch], error) {
	return h.decidePayout(ctx, domain.PayoutDecision{ID: in.BatchID, Action: "cancel", Reason: in.Body.Reason}, in.IfMatch)
}

func (h *Savings) closePayoutBatch(ctx context.Context, in *decidePayoutBatchInput) (*result[PayoutBatch], error) {
	return h.decidePayout(ctx, domain.PayoutDecision{ID: in.BatchID, Action: "close"}, in.IfMatch)
}

func (h *Savings) listDuePayouts(ctx context.Context, in *listDuePayoutsInput) (*result[DuePayoutPage], error) {
	if err := h.payoutsReady(); err != nil {
		return nil, err
	}
	q := application.PayoutFilter{Query: in.Q, OnlyLeaver: in.Left, Limit: in.Limit}
	if in.ClassGroupID != "" {
		class, err := value.ParseID(in.ClassGroupID)
		if err != nil {
			return nil, requestProblem(domain.ErrInvalidStatus)
		}
		q.Class = class
	}
	if in.Cursor != "" {
		offset, err := strconv.Atoi(in.Cursor)
		if err != nil {
			return nil, cashError(422, "invalid-cursor", "Halaman tidak valid")
		}
		q.Offset = offset
	}
	due, err := h.Payouts.Due(ctx, q)
	if err != nil {
		return nil, requestProblem(err)
	}
	ids := make([]value.ID, len(due.Items))
	for i, d := range due.Items {
		ids[i] = d.Account
	}
	if err = h.recordRead(ctx, "listDuePayouts", "finance.account", ids); err != nil {
		return nil, requestProblem(err)
	}
	page := DuePayoutPage{Items: make([]DuePayout, len(due.Items)), TotalCount: due.Count, TotalAmount: due.Total}
	if due.Next > 0 {
		page.NextCursor = new(strconv.Itoa(due.Next))
	}
	names := h.classNames(ctx)
	for i, d := range due.Items {
		page.Items[i] = DuePayout{AccountID: d.Account, StudentID: d.Student, ClassGroupID: d.Class, ClassName: names(d.Class), BatchID: d.Batch, Reason: d.Reason, LeftOn: d.LeftOn, Amount: d.Balance}
		if d.Name != "" {
			page.Items[i].StudentName = &d.Name
		}
		if blocked := d.Blocked(); blocked != nil {
			page.Items[i].Blocked = new(blocked.Error())
		}
	}
	return &result[DuePayoutPage]{Body: page}, nil
}

// paid names the pupil, class and staff member of each payment.
func (h *Savings) paid(ctx context.Context, rows []domain.Payout, named bool) []Payout {
	by := make([]maker, len(rows))
	pupils := make([]debitFacts, len(rows))
	debits := make([]application.Deduction, len(rows))
	for i, p := range rows {
		by[i], debits[i].StudentID = maker{Staff: p.PaidBy, At: p.PaidAt}, p.Student
	}
	staff := make([]makerFacts, len(rows))
	h.nameMakers(ctx, by, staff)
	if named {
		h.nameStudents(ctx, debits, pupils)
	}
	names := h.classNames(ctx)
	out := make([]Payout, len(rows))
	for i, p := range rows {
		out[i] = Payout{ID: p.ID, AccountID: p.Account, StudentID: p.Student, StudentName: pupils[i].Student, BatchID: p.Batch, ClassGroupID: p.Class, ClassName: names(p.Class), Reason: p.Reason,
			Amount: p.Amount, PostingDate: p.PostingDate, ReceiptNumber: p.ReceiptNumber, GuardianID: p.Guardian, PaidByName: staff[i].Name, PaidAt: p.PaidAt, ClosedAccount: p.ClosedAccount}
	}
	return out
}

func payoutIDs(rows []domain.Payout) []value.ID {
	ids := make([]value.ID, len(rows))
	for i, p := range rows {
		ids[i] = p.ID
	}
	return ids
}

func (h *Savings) listPayouts(ctx context.Context, in *listPayoutsInput) (*result[PayoutPage], error) {
	if err := h.payoutsReady(); err != nil {
		return nil, err
	}
	before, err := beforeCursor(in.Cursor)
	if err != nil {
		return nil, err
	}
	batch, err := beforeCursor(in.BatchID)
	if err != nil {
		return nil, err
	}
	rows, err := h.Payouts.Paid(ctx, application.PayoutFilter{Batch: batch, Before: before, Limit: in.Limit + 1})
	if err != nil {
		return nil, requestProblem(err)
	}
	page := PayoutPage{}
	if limit := int(in.Limit); len(rows) > limit {
		next := rows[limit-1].ID.String()
		page.NextCursor, rows = &next, rows[:limit]
	}
	if err = h.recordRead(ctx, "listPayouts", "finance.payout", payoutIDs(rows)); err != nil {
		return nil, requestProblem(err)
	}
	page.Items = h.paid(ctx, rows, true)
	return &result[PayoutPage]{Body: page}, nil
}

func (h *Savings) payPayout(ctx context.Context, in *payPayoutInput) (*result[Payout], error) {
	if err := h.payoutsReady(); err != nil {
		return nil, err
	}
	b := in.Body
	p, replay, err := h.Payouts.Pay(ctx, domain.PayCommand{Key: in.IdempotencyKey, Account: b.AccountID, PaidFrom: b.PaidFromAccountID, Guardian: b.GuardianID, Amount: b.Amount}, b.PIN)
	if err != nil {
		return nil, h.deskProblem(err, in.response)
	}
	markReplay(in.response, replay)
	rows := []domain.Payout{p}
	// The money has moved, so the receipt still reaches the desk when the read cannot be recorded, without the name.
	named := h.recordRead(ctx, "payPayout", "finance.payout", payoutIDs(rows)) == nil
	return &result[Payout]{Body: h.paid(ctx, rows, named)[0]}, nil
}

func (h *Savings) getPayout(ctx context.Context, in *getPayoutInput) (*pdfOutput, error) {
	if err := h.payoutsReady(); err != nil {
		return nil, err
	}
	rows, err := h.Payouts.Paid(ctx, application.PayoutFilter{ID: in.PayoutID, Limit: 1})
	if err == nil && (len(rows) == 0 || in.PayoutID == (value.ID{})) {
		err = domain.ErrCashMissing
	}
	if err != nil {
		return nil, requestProblem(err)
	}
	kind, data := "application/json", []byte(nil)
	if in.Accept == "application/pdf" {
		kind = in.Accept
		data, err = h.payoutPDF(ctx, rows[0])
	} else {
		data, err = h.payoutJSON(ctx, rows)
	}
	if err != nil {
		return nil, requestProblem(err)
	}
	return &pdfOutput{Body: func(c huma.Context) {
		c.SetHeader("Content-Type", kind)
		c.SetHeader("Cache-Control", "private, no-store")
		c.SetHeader("Vary", "Accept")
		_, _ = c.BodyWriter().Write(data)
	}}, nil
}

func (h *Savings) payoutJSON(ctx context.Context, rows []domain.Payout) ([]byte, error) {
	if err := h.recordRead(ctx, "getPayout", "finance.payout", payoutIDs(rows)); err != nil {
		return nil, err
	}
	data, err := json.Marshal(h.paid(ctx, rows, true)[0])
	if err != nil {
		return nil, fmt.Errorf("render payout: %w", err)
	}
	return data, nil
}

func (h *Savings) payoutPDF(ctx context.Context, p domain.Payout) ([]byte, error) {
	r := h.Receipts
	if r.People == nil || r.Audit == nil {
		return nil, domain.ErrUnavailable
	}
	students, err := r.People.StudentsByIDs(ctx, []people.StudentID{p.Student})
	if err != nil {
		return nil, fmt.Errorf("receipt pupil: %w", err)
	}
	if len(students) == 0 {
		return nil, domain.ErrCashMissing
	}
	staff, err := r.People.Staff(ctx, p.PaidBy, p.PostingDate)
	if err != nil {
		return nil, fmt.Errorf("receipt staff: %w", err)
	}
	err = r.Audit.RecordRead(ctx, audit.Read{Operation: "getPayout", Purpose: "print", TargetType: "finance.payout", TargetCount: 1, TargetIDs: []value.ID{p.ID}})
	if err != nil {
		return nil, domain.ErrAuditUnavailable
	}
	class := ""
	if name := h.classNames(ctx)(p.Class); name != nil {
		class = *name
	}
	return application.PayoutReceipt(p, students[0].FullName, class, staff.FullName), nil
}
