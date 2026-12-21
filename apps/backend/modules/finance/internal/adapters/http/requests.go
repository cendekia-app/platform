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
		{application.ErrInvalidCorrection, 422, "correction-no-change", "Nominal koreksi sama dengan setoran"},
		{application.ErrCorrectionExists, 409, "correction-pending", "Koreksi sebelumnya belum diputuskan"},
		{application.ErrStudentBalance, 422, "insufficient-balance", "Saldo murid tidak cukup"},
		{application.ErrSafeBalance, 422, "insufficient-cash", "Kas brankas tidak cukup"},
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
	page := DeductionPurposePage{Items: []DeductionPurpose{}}
	for i, r := range rows {
		if i == int(q.Limit) {
			next := rows[i-1].ID.String()
			page.NextCursor = &next
			break
		}
		page.Items = append(page.Items, DeductionPurpose(r))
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
	return &result[DeductionPurpose]{Body: DeductionPurpose(p)}, nil
}
func (h *Savings) createDeductionPurpose(ctx context.Context, in *createDeductionPurposeInput) (*result[DeductionPurpose], error) {
	return h.changePurpose(ctx, application.PurposeCommand{Action: "create", Name: in.Body.Name, MaxAmount: in.Body.MaxAmount, Key: in.IdempotencyKey})
}
func deductionBody(d application.Deduction) Deduction {
	return Deduction{ID: d.ID, BatchID: d.BatchID, AccountID: d.AccountID, StudentID: d.StudentID, StudentName: d.StudentName, PurposeID: d.PurposeID, PurposeName: d.PurposeName, Amount: d.Amount, Status: d.Status, Approval: (*Approval)(d.Approval), PostingDate: d.PostingDate, CancelReason: d.CancelReason, RequestedBy: d.RequestedBy, RequestedAt: d.RequestedAt, ExpiresAt: d.ExpiresAt, Version: d.Version}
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
	for _, d := range b.Deductions {
		out.Deductions = append(out.Deductions, deductionBody(d))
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
	page := DeductionPage{Items: []Deduction{}}
	for i, d := range rows {
		if i == int(q.Limit) {
			next := rows[i-1].ID.String()
			page.NextCursor = &next
			break
		}
		page.Items = append(page.Items, deductionBody(d))
	}
	return &result[DeductionPage]{Body: page}, nil
}
func (h *Savings) getDeduction(ctx context.Context, in *getDeductionInput) (*result[Deduction], error) {
	if in.DeductionID == (value.ID{}) {
		return nil, requestProblem(domain.ErrCashMissing)
	}
	q, err := h.requestScope(ctx, "deduction.read", application.RequestQuery{ID: in.DeductionID, Limit: 1})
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
	if in.Accept == "application/pdf" {
		return nil, cashError(409, "not-approved", "Potongan belum disetujui")
	}
	return &result[Deduction]{Body: deductionBody(rows[0])}, nil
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
	return &result[Deduction]{Body: deductionBody(d)}, nil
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
	return &result[DepositCorrection]{Body: DepositCorrection(r)}, nil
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
	page := DepositCorrectionList{Items: []DepositCorrection{}}
	for i, r := range rows {
		if i == int(q.Limit) {
			next := rows[i-1].ID.String()
			page.NextCursor = &next
			break
		}
		page.Items = append(page.Items, DepositCorrection(r))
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
	return &result[DepositCorrection]{Body: DepositCorrection(rows[0])}, nil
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

func (h *Savings) approveDeduction(ctx context.Context, in *approveDeductionInput) (*result[Deduction], error) {
	result, err := h.getDeduction(ctx, &getDeductionInput{DeductionID: in.DeductionID})
	if err != nil {
		return nil, err
	}
	if result.Body.Status == "expired" || result.Body.Status == "pending_approval" && !h.Requests.Clock.Now().Before(result.Body.ExpiresAt) {
		return nil, requestProblem(application.ErrRequestExpired)
	}
	if result.Body.Status != "pending_approval" {
		return nil, requestProblem(application.ErrRequestClosed)
	}
	return nil, cashError(501, "not-implemented", "Persetujuan belum tersedia")
}
