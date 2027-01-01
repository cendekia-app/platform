package http

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

func requestProblem(err error) error {
	for _, p := range []struct {
		err         error
		status      int
		kind, title string
	}{
		{domain.ErrStudentLookup, 503, "student-status-unavailable", "Status murid belum bisa diperiksa. Coba lagi sebentar lagi."},
		{domain.ErrStudentNotRegistered, 422, "student-not-registered", "Murid belum terdaftar di sekolah ini"},
		{application.ErrGuardian, 422, "guardian-not-linked", "Wali ini tidak terdaftar untuk murid tersebut"},
		{application.ErrSource, 403, "custody-account-not-yours", "Kas ini bukan milik Anda"},
		{application.ErrPayable, 422, "exceeds-payable", "Jumlah melebihi dana tujuan yang terkumpul"},
		{application.ErrWithdrawalOff, 422, "withdrawals-not-allowed", "Penarikan tidak diizinkan di unit ini"},
		{application.ErrWithdrawalLimit, 422, "amount-above-withdrawal-limit", "Jumlah melebihi batas penarikan"},
		{application.ErrAccountInactive, 409, "account-not-active", "Rekening tabungan tidak aktif"},
		{application.ErrPurposePending, 409, "purpose-change-pending", "Masih ada perubahan yang menunggu persetujuan"},
		{application.ErrPurposeState, 409, "purpose-state-invalid", "Status keperluan tidak sesuai"},
		{application.ErrNoChange, 409, "no-pending-change", "Tidak ada perubahan yang perlu disetujui"},
		{application.ErrMaker, 422, "same-person-refused", "Pengaju tidak dapat memutuskan permintaan sendiri"},
		{application.ErrPurposeTaken, 422, "purpose-name-taken", "Nama tujuan sudah digunakan"},
		{application.ErrPurposeLimit, 422, "amount-above-purpose-limit", "Nominal melebihi batas tujuan"},
		{application.ErrUnitLimit, 422, "amount-above-deduction-limit", "Nominal melebihi batas sekolah"},
		{application.ErrInactivePurpose, 409, "purpose-inactive", "Tujuan potongan tidak aktif"},
		{application.ErrNoAccounts, 422, "no-chargeable-students", "Periksa rekening murid yang dipilih"},
		{application.ErrRequestClosed, 409, "request-not-pending", "Permintaan sudah diputuskan"},
		{application.ErrRequestExpired, 409, "request-expired", "Permintaan sudah kedaluwarsa"},
		{application.ErrLineBusy, 409, "line-in-handover", "Tunggu hingga serah terima selesai"},
		{application.ErrReversed, 409, "already-reversed", "Setoran ini sudah dikoreksi"},
		{application.ErrDepositLimit, 422, "validation-failed", "Nominal melebihi batas setoran sekolah"},
		{application.ErrInvalidCorrection, 422, "correction-no-change", "Nominal koreksi sama dengan setoran"},
		{application.ErrCorrectionExists, 409, "correction-pending", "Koreksi sebelumnya belum diputuskan"},
		{application.ErrStudentBalance, 422, "insufficient-balance", "Saldo murid tidak cukup"},
		{application.ErrSafeBalance, 422, "insufficient-cash", "Uang di kas tidak cukup"},
		{domain.ErrPayoutDatePast, 422, "payout-date-past", "Tanggal pembagian sudah lewat"},
		{domain.ErrPayoutClassAbsent, 422, "payout-class-missing", "Salah satu rombel tidak ditemukan"},
		{domain.ErrPayoutClassBusy, 409, "payout-class-busy", "Salah satu rombel masih punya pembagian berjalan"},
		{domain.ErrPayoutNothing, 422, "payout-nothing", "Belum ada tabungan di rombel ini"},
		{domain.ErrPayoutState, 409, "payout-state", "Status pembagian sudah berubah"},
		{domain.ErrPayoutPaid, 409, "payout-has-payments", "Sudah ada tabungan yang dibayar"},
		{domain.ErrPayoutMaker, 422, "same-person-refused", "Pengaju tidak dapat memutuskan permintaan sendiri"},
		{domain.ErrPayoutNotDue, 409, "payout-not-due", "Murid ini belum bisa dibayar"},
		{domain.ErrPayoutAmount, 409, "payout-amount-changed", "Saldo murid berubah. Periksa lagi jumlahnya."},
		{domain.ErrAccountFrozen, 409, "account-frozen", "Rekening sedang dibekukan"},
		{domain.ErrDebitPending, 409, "debit-pending", "Masih ada permintaan yang menunggu wali"},
		{domain.ErrPayoutUncounted, 409, "deposit-pending", "Masih ada setoran yang belum dihitung"},
		{domain.ErrNothingToPay, 409, "nothing-to-pay", "Saldo murid ini kosong"},
		{domain.ErrAuditUnavailable, 503, "audit-unavailable", "Data belum bisa ditampilkan. Coba lagi sebentar lagi."},
		{domain.ErrInvalidStatus, 422, "invalid-request", "Periksa kembali isian"},
	} {
		if errors.Is(err, p.err) {
			return cashError(p.status, p.kind, p.title)
		}
	}
	return cashProblem(err)
}
func (h *Savings) requestScope(ctx context.Context, perm string, q application.RequestQuery) (application.RequestQuery, error) {
	if q.Cursor != "" {
		if _, err := value.ParseID(q.Cursor); err != nil {
			return q, cashError(422, "invalid-cursor", "Halaman tidak valid")
		}
	}
	f, err := h.Requests.Scope(ctx, perm)
	if err != nil {
		return q, requestProblem(err)
	}
	q.Scope = f
	if perm == "correction.read" {
		if q.Counter, err = h.Requests.Counter(ctx); err != nil {
			return q, requestProblem(err)
		}
	}
	return q, nil
}

func (h *Savings) listDeductionPurposes(ctx context.Context, in *listDeductionPurposesInput) (*result[DeductionPurposePage], error) {
	q, err := h.requestScope(ctx, "purpose.read", application.RequestQuery{Status: in.Status, Cursor: in.Cursor, Limit: in.Limit})
	if err != nil {
		return nil, err
	}
	rows, err := h.Requests.Store.Purposes(ctx, q)
	if err != nil {
		return nil, requestProblem(err)
	}
	page := DeductionPurposePage{}
	if limit := int(q.Limit); len(rows) > limit {
		next := rows[limit-1].ID.String()
		page.NextCursor, rows = &next, rows[:limit]
	}
	if page.Items, err = h.purposes(ctx, rows); err != nil {
		return nil, requestProblem(err)
	}
	return &result[DeductionPurposePage]{Body: page}, nil
}

func (h *Savings) changePurpose(ctx context.Context, c application.PurposeCommand) (*result[DeductionPurpose], error) {
	a, err := application.CashCaller(ctx, h.Requests.Roles, true)
	if err != nil {
		return nil, requestProblem(err)
	}
	p, err := h.Requests.Store.ChangePurpose(ctx, a, c)
	if err != nil {
		return nil, requestProblem(err)
	}
	out, err := h.purposes(ctx, []application.DeductionPurpose{p})
	if err != nil {
		// The change is saved; only the balance could not be cleared for this caller, so it is left out.
		lookupFailed(ctx, err)
		p.PayableBalance = nil
		return &result[DeductionPurpose]{Body: purposeBody(p, makerFacts{})}, nil
	}
	return &result[DeductionPurpose]{Body: out[0]}, nil
}

// purposes shows the money held for a purpose only to those who may read its payments (treasurer, principal, board).
func (h *Savings) purposes(ctx context.Context, rows []application.DeductionPurpose) ([]DeductionPurpose, error) {
	_, err := h.Requests.Scope(ctx, "purpose_payment.read")
	if err != nil && !errors.Is(err, domain.ErrForbidden) {
		return nil, err
	}
	asked := make([]maker, len(rows))
	for i, p := range rows {
		asked[i] = maker{Staff: p.ProposedBy, At: p.ProposedAt}
	}
	out := make([]DeductionPurpose, len(rows))
	facts := h.makers(ctx, asked)
	for i, p := range rows {
		if err != nil {
			p.PayableBalance = nil
		}
		out[i] = purposeBody(p, facts[i])
	}
	return out, nil
}

func purposeBody(p application.DeductionPurpose, f makerFacts) DeductionPurpose {
	return DeductionPurpose{ID: p.ID, Name: p.Name, MaxAmount: p.MaxAmount, Status: p.Status, PendingAction: p.PendingAction, PayableBalance: p.PayableBalance, UseCount: p.UseCount, ProposedBy: p.ProposedBy, ProposedByName: f.Name, ProposedByYou: f.You, ProposedAt: p.ProposedAt, DecidedBy: p.DecidedBy, DecidedAt: p.DecidedAt, DecisionReason: p.DecisionReason, Version: p.Version}
}
func (h *Savings) createDeductionPurpose(ctx context.Context, in *createDeductionPurposeInput) (*result[DeductionPurpose], error) {
	return h.changePurpose(ctx, application.PurposeCommand{Action: "create", Name: in.Body.Name, MaxAmount: in.Body.MaxAmount, Key: in.IdempotencyKey})
}
func deductionBody(d application.Deduction, f debitFacts) Deduction {
	out := Deduction{ID: d.ID, BatchID: d.BatchID, AccountID: d.AccountID, StudentID: d.StudentID, StudentName: f.Student, RequestedByName: f.Name, RequestedByYou: f.You, PurposeID: d.PurposeID, PurposeName: d.PurposeName, Amount: d.Amount, Status: d.Status, Approval: (*Approval)(d.Approval), PostingDate: d.PostingDate, CancelReason: d.CancelReason, RequestedBy: d.RequestedBy, RequestedAt: d.RequestedAt, ExpiresAt: d.ExpiresAt, Version: d.Version}
	if d.ReceiptNumber != "" {
		out.ReceiptNumber = &d.ReceiptNumber
	}
	return out
}
func (h *Savings) createDeductions(ctx context.Context, in *createDeductionsInput) (*result[DeductionBatch], error) {
	a, err := application.CashCaller(ctx, h.Requests.Roles, true)
	if err != nil {
		return nil, requestProblem(err)
	}
	b, err := h.Requests.Store.CreateBatch(ctx, a, application.BatchCommand{Key: in.IdempotencyKey, PurposeID: in.Body.PurposeID, Amount: in.Body.Amount, Note: in.Body.Note, ClassGroupID: in.Body.ClassGroupID, AccountIDs: in.Body.AccountIDs})
	if err != nil {
		return nil, requestProblem(err)
	}
	out := DeductionBatch{ID: b.ID, PurposeID: b.PurposeID, Amount: b.Amount, ClassGroupID: b.ClassGroupID, Count: b.Count, Total: b.Total, Skipped: []SkippedStudent{}}
	facts := h.writtenDebits(ctx, "createDeductions", "deduction", b.Deductions)
	for i, d := range b.Deductions {
		out.Deductions = append(out.Deductions, deductionBody(d, facts[i]))
	}
	for _, s := range b.Skipped {
		out.Skipped = append(out.Skipped, SkippedStudent(s))
	}
	return &result[DeductionBatch]{Body: out}, nil
}

func (h *Savings) listDeductions(ctx context.Context, in *listDeductionsInput) (*result[DeductionPage], error) {
	q, err := h.requestScope(ctx, "deduction.read", application.RequestQuery{Status: in.Status, Account: in.AccountID, Batch: in.BatchID, Purpose: in.PurposeID, Class: in.ClassGroupID, Cursor: in.Cursor, Limit: in.Limit})
	if err != nil {
		return nil, err
	}
	rows, err := h.Requests.Store.Deductions(ctx, q)
	if err != nil {
		return nil, requestProblem(err)
	}
	page := DeductionPage{}
	if limit := int(q.Limit); len(rows) > limit {
		next := rows[limit-1].ID.String()
		page.NextCursor, rows = &next, rows[:limit]
	}
	facts, err := h.viewedDebits(ctx, "listDeductions", "deduction", rows)
	if err != nil {
		return nil, requestProblem(err)
	}
	page.Items = make([]Deduction, len(rows))
	for i, d := range rows {
		page.Items[i] = deductionBody(d, facts[i])
	}
	return &result[DeductionPage]{Body: page}, nil
}
func (h *Savings) cancelDeduction(ctx context.Context, in *cancelDeductionInput) (*result[Deduction], error) {
	a, err := application.CashCaller(ctx, h.Requests.Roles, true)
	if err != nil {
		return nil, requestProblem(err)
	}
	d, err := h.Requests.Store.CancelDebit(ctx, a, application.Decision{ID: in.DeductionID, Version: cashVersion(in.IfMatch), Reason: in.Body.Reason})
	if err != nil {
		return nil, requestProblem(err)
	}
	return &result[Deduction]{Body: h.writtenDeduction(ctx, "cancelDeduction", d)}, nil
}

func (h *Savings) changeCorrection(ctx context.Context, c application.CorrectionCommand) (*result[DepositCorrection], error) {
	a, err := application.CashCaller(ctx, h.Requests.Roles, true)
	if err != nil {
		return nil, requestProblem(err)
	}
	perm := "correction.create"
	if c.Action == "approve" || c.Action == "reject" {
		perm = "correction.approve"
	}
	c.Scope, err = h.Requests.Scope(ctx, perm)
	if err != nil {
		return nil, requestProblem(err)
	}
	r, err := h.Requests.Store.ChangeCorrection(ctx, a, c)
	if errors.Is(err, application.ErrMaker) {
		return nil, cashError(403, "self-approval", "Pengaju tidak dapat menyetujui koreksi sendiri")
	}
	if errors.Is(err, application.ErrRequestClosed) {
		return nil, cashError(409, "correction-not-pending", "Koreksi sudah diproses")
	}
	if err != nil {
		return nil, requestProblem(err)
	}
	out := h.corrections(ctx, []application.DepositCorrection{r})[0]
	if err := h.recordRead(ctx, c.Action+"DepositCorrection", "finance.correction", []value.ID{r.ID}); err != nil {
		// The decision is saved, so the money result still reaches the desk, without the student.
		out.StudentName, out.ClassName = nil, nil
	}
	return &result[DepositCorrection]{Body: out}, nil
}

func (h *Savings) createDepositCorrection(ctx context.Context, in *createDepositCorrectionInput) (*result[DepositCorrection], error) {
	return h.changeCorrection(ctx, application.CorrectionCommand{Key: in.IdempotencyKey, Line: in.Body.DepositLineID, Amount: in.Body.CorrectedAmount, Action: "create", Decision: application.Decision{Reason: in.Body.Reason}})
}
func (h *Savings) listDepositCorrections(ctx context.Context, in *listDepositCorrectionsInput) (*result[DepositCorrectionList], error) {
	q, err := h.requestScope(ctx, "correction.read", application.RequestQuery{Cursor: in.Cursor, Limit: in.Limit})
	if err != nil {
		return nil, err
	}
	if in.Status != "" {
		q.Status = []string{in.Status}
	}
	rows, err := h.Requests.Store.Corrections(ctx, q)
	if err != nil {
		return nil, requestProblem(err)
	}
	page := DepositCorrectionList{}
	if limit := int(q.Limit); len(rows) > limit {
		next := rows[limit-1].ID.String()
		page.NextCursor, rows = &next, rows[:limit]
	}
	if page.Items, err = h.viewedCorrections(ctx, "listDepositCorrections", rows); err != nil {
		return nil, requestProblem(err)
	}
	return &result[DepositCorrectionList]{Body: page}, nil
}
func (h *Savings) getDepositCorrection(ctx context.Context, in *getDepositCorrectionInput) (*result[DepositCorrection], error) {
	if in.CorrectionID == (value.ID{}) {
		return nil, requestProblem(domain.ErrCashMissing)
	}
	q, err := h.requestScope(ctx, "correction.read", application.RequestQuery{ID: in.CorrectionID, Limit: 1})
	if err != nil {
		return nil, err
	}
	rows, err := h.Requests.Store.Corrections(ctx, q)
	if err != nil {
		return nil, requestProblem(err)
	}
	if len(rows) == 0 {
		return nil, requestProblem(domain.ErrCashMissing)
	}
	out, err := h.viewedCorrections(ctx, "getDepositCorrection", rows)
	if err != nil {
		return nil, requestProblem(err)
	}
	return &result[DepositCorrection]{Body: out[0]}, nil
}

// viewedCorrections names the student on each correction, so the read goes on record first (spec 0009 FR-010).
func (h *Savings) viewedCorrections(ctx context.Context, op string, rows []application.DepositCorrection) ([]DepositCorrection, error) {
	ids := make([]value.ID, len(rows))
	for i, r := range rows {
		ids[i] = r.ID
	}
	if err := h.recordRead(ctx, op, "finance.correction", ids); err != nil {
		return nil, err
	}
	return h.corrections(ctx, rows), nil
}

func (h *Savings) corrections(ctx context.Context, rows []application.DepositCorrection) []DepositCorrection {
	asked := make([]maker, len(rows))
	for i, r := range rows {
		asked[i] = maker{Staff: r.RequestedBy, At: r.RequestedAt}
	}
	out := make([]DepositCorrection, len(rows))
	facts := h.makers(ctx, asked)
	for i, r := range rows {
		f := facts[i]
		out[i] = DepositCorrection{ID: r.ID, DepositLineID: r.DepositLineID, AccountID: r.AccountID, StudentName: r.StudentName, ClassName: r.ClassName, OriginalReceiptNumber: r.OriginalReceiptNumber, OriginalAmount: r.OriginalAmount, CorrectedAmount: r.CorrectedAmount, Reason: r.Reason, Status: r.Status, RequestedBy: r.RequestedBy, RequestedByName: f.Name, RequestedByYou: f.You, RequestedAt: r.RequestedAt, DecidedBy: r.DecidedBy, DecidedAt: r.DecidedAt, DecisionReason: r.DecisionReason, ReversalJournalID: r.ReversalJournalID, ReplacementLineID: r.ReplacementLineID, ReceiptID: r.ReceiptID, Version: r.Version}
	}
	return out
}
func (h *Savings) requestPurposeDeactivation(ctx context.Context, in *requestPurposeDeactivationInput) (*result[DeductionPurpose], error) {
	return h.changePurpose(ctx, application.PurposeCommand{Action: "deactivate", ID: in.PurposeID, Version: cashVersion(in.IfMatch)})
}
func (h *Savings) requestPurposeReactivation(ctx context.Context, in *requestPurposeReactivationInput) (*result[DeductionPurpose], error) {
	return h.changePurpose(ctx, application.PurposeCommand{Action: "reactivate", ID: in.PurposeID, Version: cashVersion(in.IfMatch)})
}
func (h *Savings) approvePurposeChange(ctx context.Context, in *approvePurposeChangeInput) (*result[DeductionPurpose], error) {
	return h.changePurpose(ctx, application.PurposeCommand{Action: "approve", ID: in.PurposeID, Version: cashVersion(in.IfMatch)})
}
func (h *Savings) rejectPurposeChange(ctx context.Context, in *rejectPurposeChangeInput) (*result[DeductionPurpose], error) {
	return h.changePurpose(ctx, application.PurposeCommand{Action: "reject", ID: in.PurposeID, Version: cashVersion(in.IfMatch), Reason: in.Body.Reason})
}
func (h *Savings) approveDepositCorrection(ctx context.Context, in *approveDepositCorrectionInput) (*result[DepositCorrection], error) {
	return h.changeCorrection(ctx, application.CorrectionCommand{Action: "approve", Key: in.IdempotencyKey, Decision: application.Decision{ID: in.CorrectionID, Version: cashVersion(in.IfMatch)}})
}
func (h *Savings) cancelDepositCorrection(ctx context.Context, in *cancelDepositCorrectionInput) (*result[DepositCorrection], error) {
	return h.changeCorrection(ctx, application.CorrectionCommand{Action: "cancel", Decision: application.Decision{ID: in.CorrectionID, Version: cashVersion(in.IfMatch)}})
}
func (h *Savings) rejectDepositCorrection(ctx context.Context, in *rejectDepositCorrectionInput) (*result[DepositCorrection], error) {
	return h.changeCorrection(ctx, application.CorrectionCommand{Action: "reject", Decision: application.Decision{ID: in.CorrectionID, Version: cashVersion(in.IfMatch), Reason: in.Body.Reason}})
}
