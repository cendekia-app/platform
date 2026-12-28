package http

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

func cashError(status int, kind, title string) error {
	return &app.ProblemDetails{Status: status, Type: "https://cendekia.app/problems/" + kind, Title: title}
}
func cashProblem(err error) error {
	if errors.Is(err, domain.ErrClosed) {
		return cashError(422, "account-closed", "Rekening murid dibekukan atau sudah ditutup")
	}
	switch {
	case errors.Is(err, domain.ErrStaleVersion):
		return accountProblem(err)
	case errors.Is(err, entitlement.ErrModuleNotActive):
		return cashError(403, "module-not-active", "Modul belum aktif")
	case errors.Is(err, entitlement.ErrModuleReadOnly):
		return cashError(403, "module-read-only", "Modul hanya bisa dibaca")
	case errors.Is(err, domain.ErrCustodyDisabled):
		return cashError(403, "cash-custody-disabled", "Fitur ini belum diaktifkan untuk sekolah")
	case errors.Is(err, domain.ErrNotCleared):
		return cashError(409, "savings-not-cleared", "Tabungan belum dapat digunakan di sekolah ini")
	}
	for _, p := range []struct {
		err    error
		status int
		title  string
	}{
		{domain.ErrCashMissing, 404, "Data tidak ditemukan"},
		{domain.ErrNothing, 422, "Tidak ada uang yang perlu diserahkan"},
		{domain.ErrAlreadyOpen, 409, "Serah terima sebelumnya belum selesai"},
		{domain.ErrNotStaffCash, 422, "Akun kas ini bukan milik petugas"},
		{domain.ErrNotDisputed, 409, "Serah terima ini tidak dalam status selisih"},
		{domain.ErrOverpayment, 422, "Pelunasan melebihi sisa kekurangan"},
		{domain.ErrNotShortage, 422, "Hanya kekurangan yang bisa dilunasi"},
		{domain.ErrNotCountable, 409, "Serah terima ini tidak bisa dihitung lagi"},
		{domain.ErrSelfCount, 422, "Pemegang uang tidak boleh menghitung sendiri"},
		{domain.ErrWindow, 409, "Koreksi hanya bisa pada hari yang sama"},
		{domain.ErrWrongLine, 422, "Setoran ini bukan bagian dari serah terima"},
		{domain.ErrUnchanged, 422, "Jumlah koreksi sama dengan jumlah tercatat"},
		{domain.ErrNotOpen, 409, "Serah terima ini sudah dihitung"},
		{domain.ErrTransferPair, 422, "Pemindahan ini tidak diizinkan"},
		{domain.ErrCustodyClosed, 409, "Akun kas sudah ditutup"},
		{domain.ErrCashShort, 422, "Uang di kas tidak cukup"},
		{domain.ErrCashInvalid, 422, "Periksa kembali data kas"},
	} {
		if errors.Is(err, p.err) {
			return cashError(p.status, p.err.Error(), p.title)
		}
	}
	return depositProblem(err)
}

func handoverBody(row domain.Handover, a domain.CashActor) Handover {
	expected, difference := row.VisibleAmounts(a)
	out := Handover{CashDifferenceID: row.DifferenceID, ID: row.ID, CustodyAccountID: row.Cash, HolderStaffID: row.Holder, BusinessDate: row.On, Status: row.State, ExpectedAmount: expected, DifferenceAmount: difference, CorrectionCount: row.Corrections, CreatedAt: row.Created, CreatedBy: row.Creator, ClosedAt: row.Closed, Version: row.Version}
	out.HolderName = row.HolderName
	if row.State == "disputed" && row.Holder == a.Staff && a.Collector {
		for _, l := range row.CorrectionLines {
			out.CorrectionLines = append(out.CorrectionLines, CorrectionLine{DepositLineID: l.ID, ReceiptNumber: l.Receipt, Amount: l.Amount})
		}
	}
	if expected == nil {
		return out
	}
	if row.State == "disputed" {
		out.ClassNames = row.ClassNames
	}
	for _, c := range row.Counts[max(0, len(row.Counts)-20):] {
		out.Counts = append(out.Counts, HandoverCount{CountedAmount: c.Amount, CountedBy: c.Staff, CountedAt: c.At})
	}
	return out
}

func cashVersion(match string) int32 {
	v, err := strconv.ParseInt(strings.Trim(match, "\""), 10, 32)
	if err != nil {
		return 0
	}
	return int32(v)
}

func (h *Savings) changeHandover(ctx context.Context, c domain.HandoverCommand, response huma.Context) (*result[Handover], error) {
	row, a, replay, err := h.Handovers.Change(ctx, c)
	if err != nil {
		return nil, cashProblem(err)
	}
	if replay && response != nil {
		response.SetHeader("Idempotent-Replayed", "true")
	}
	return &result[Handover]{Body: handoverBody(row, a)}, nil
}

func (h *Savings) createHandover(ctx context.Context, in *createHandoverInput) (*result[Handover], error) {
	c := domain.HandoverCommand{Action: "create", Cash: in.Body.CustodyAccountID, Key: in.IdempotencyKey}
	if in.Body.Note != nil {
		c.Note = *in.Body.Note
	}
	return h.changeHandover(ctx, c, in.response)
}

func (h *Savings) countHandover(ctx context.Context, in *countHandoverInput) (*result[Handover], error) {
	return h.changeHandover(ctx, domain.HandoverCommand{Action: "count", ID: in.HandoverID, Key: in.IdempotencyKey, Version: cashVersion(in.IfMatch), Amount: in.Body.CountedAmount}, in.response)
}

func (h *Savings) correctHandoverDeposit(ctx context.Context, in *correctHandoverDepositInput) (*result[Handover], error) {
	return h.changeHandover(ctx, domain.HandoverCommand{Action: "correct", ID: in.HandoverID, Key: in.IdempotencyKey, Version: cashVersion(in.IfMatch), Amount: in.Body.CorrectAmount, Line: in.Body.DepositLineID, Note: in.Body.Reason}, in.response)
}

func (h *Savings) cancelHandover(ctx context.Context, in *cancelHandoverInput) (*result[Handover], error) {
	return h.changeHandover(ctx, domain.HandoverCommand{Action: "cancel", ID: in.HandoverID, Version: cashVersion(in.IfMatch)}, nil)
}

func (h *Savings) getHandover(ctx context.Context, in *getHandoverInput) (*result[Handover], error) {
	rows, a, err := h.Handovers.List(ctx, application.CashFilter{ID: in.HandoverID, Limit: 1})
	if err != nil {
		return nil, cashProblem(err)
	}
	if len(rows) == 0 {
		return nil, cashProblem(domain.ErrCashMissing)
	}
	return &result[Handover]{Body: handoverBody(rows[0], a)}, nil
}

func (h *Savings) listHandovers(ctx context.Context, in *listHandoversInput) (*result[HandoverPage], error) {
	q := application.CashFilter{Limit: in.Limit, States: in.Status, From: in.BusinessDateFrom, To: in.BusinessDateTo}
	var err error
	if in.CustodyAccountID != "" {
		q.Cash, err = value.ParseID(in.CustodyAccountID)
		if err != nil {
			return nil, cashProblem(domain.ErrCashInvalid)
		}
	}
	if in.Cursor != "" {
		q.After, err = value.ParseID(in.Cursor)
		if err != nil {
			return nil, cashProblem(domain.ErrCursor)
		}
	}
	rows, a, err := h.Handovers.List(ctx, q)
	if err != nil {
		return nil, cashProblem(err)
	}
	out := HandoverPage{Items: []Handover{}}
	for i, row := range rows {
		if i == int(q.Limit) {
			out.NextCursor = new(rows[i-1].ID.String())
			break
		}
		out.Items = append(out.Items, handoverBody(row, a))
	}
	return &result[HandoverPage]{Body: out}, nil
}
