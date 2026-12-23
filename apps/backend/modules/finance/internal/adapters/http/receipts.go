package http

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

func receiptProblem(err error) error {
	if unsafeAmount(err) {
		return depositProblem(err)
	}
	for _, p := range []struct {
		err    error
		status int
		code   string
		title  string
	}{
		{domain.ErrReceiptNotFound, 404, "not-found", domain.ErrReceiptNotFound.Error()},
		{access.ErrForbidden, 403, "forbidden", "Anda tidak punya akses"},
		{domain.ErrAuditUnavailable, 503, "audit-unavailable", domain.ErrAuditUnavailable.Error()},
		{ledger.ErrInvalidCursor, 422, "invalid-cursor", "Halaman daftar tidak valid, muat ulang daftar"},
		{domain.ErrUnavailable, 501, "not-implemented", "Fitur ini belum tersedia"},
	} {
		if errors.Is(err, p.err) {
			return &app.ProblemDetails{Status: p.status, Type: "https://cendekia.app/problems/" + p.code, Title: p.title}
		}
	}
	slog.Error("receipt request failed", "error_type", fmt.Sprintf("%T", err))
	return app.Problem(500, "Bukti setoran belum bisa ditampilkan", nil)
}

func receiptBody(r domain.ReceiptSlip) Receipt {
	status, current, pending := r.Status, r.CurrentStatus, r.Pending
	var class *string
	if r.ClassName != "" {
		class = &r.ClassName
	}
	body := Receipt{DepositID: r.Deposit, ClassName: class, ID: r.ID, Number: r.Number, Kind: "deposit", AccountID: r.Account, StudentName: r.StudentName, Amount: r.Amount,
		BalanceAfter: r.BalanceAfter, LineStatus: &status, CurrentStatus: &current, PendingAmount: &pending, IssuedOn: r.On, Channel: r.Channel, RecordedByName: r.StaffName}
	if r.PendingHidden {
		body.PendingAmount = nil
	}
	if r.Corrects != "" {
		body.Kind = "correction"
		body.LineStatus, body.CurrentStatus = nil, nil
		body.PendingAmount = nil
		body.CorrectsReceiptNumber = &r.Corrects
	}
	return body
}

func optionalUUID(s string) (*value.ID, error) {
	if s == "" {
		return nil, nil
	}
	id, err := uuid.Parse(s)
	if err != nil {
		return nil, fmt.Errorf("parse id: %w", err)
	}
	return &id, nil
}

func (h *Savings) listReceipts(ctx context.Context, in *listReceiptsInput) (*result[ReceiptList], error) {
	f := application.ReceiptFilter{From: in.From, To: in.To}
	if in.Mine {
		if h.Handovers.Roles == nil {
			return nil, unavailable()
		}
		staff, err := h.Handovers.Roles.CurrentStaff(ctx)
		if err != nil {
			return nil, receiptProblem(err)
		}
		if staff == (value.ID{}) {
			return nil, receiptProblem(access.ErrForbidden)
		}
		f.Teller = &staff
	}
	var err error
	if f.Account, err = optionalUUID(in.AccountID); err != nil {
		return nil, app.Problem(422, "ID murid atau setoran tidak valid", nil)
	}
	if f.Deposit, err = optionalUUID(in.DepositID); err != nil {
		return nil, app.Problem(422, "ID murid atau setoran tidak valid", nil)
	}
	rows, next, err := h.Receipts.List(ctx, f, in.Limit, in.Cursor)
	if err != nil {
		return nil, receiptProblem(err)
	}
	body := ReceiptList{Items: make([]Receipt, len(rows))}
	for i, r := range rows {
		body.Items[i] = receiptBody(r)
	}
	if next != "" {
		body.NextCursor = &next
	}
	return &result[ReceiptList]{Body: body}, nil
}

func (h *Savings) getReceipt(ctx context.Context, in *getReceiptInput) (*result[Receipt], error) {
	r, err := h.Receipts.Get(ctx, in.ReceiptID)
	if err != nil {
		return nil, receiptProblem(err)
	}
	return &result[Receipt]{Body: receiptBody(r)}, nil
}

func (h *Savings) getDepositReceipts(ctx context.Context, in *getDepositReceiptsInput) (*pdfOutput, error) {
	slips, err := h.Receipts.Slips(ctx, in.DepositID)
	if err != nil {
		return nil, receiptProblem(err)
	}
	pages := make([]application.SlipText, len(slips))
	for i, s := range slips {
		status := s.Status
		if status == "pending" {
			status = "Menunggu dihitung bendahara"
		}
		pending := s.Pending.String()
		if s.PendingHidden {
			pending = "Menunggu dihitung"
		}
		pages[i] = application.SlipText{Class: s.ClassName, Status: status, Pending: pending, Number: s.Number, Student: s.StudentName, Amount: s.Amount.String(), Day: indonesianDay(s.On),
			Channel: channelLabel(s.Channel), Staff: s.StaffName, Balance: s.BalanceAfter.String(), Copy: s.Copy}
	}
	doc := application.SlipsPDF(pages)
	return &pdfOutput{Body: func(c huma.Context) {
		c.SetHeader("Content-Type", "application/pdf")
		c.SetHeader("Content-Disposition", `inline; filename="struk-setoran.pdf"`)
		c.SetHeader("Cache-Control", "no-store")
		_, _ = c.BodyWriter().Write(doc)
	}}, nil
}

var months = [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}

func indonesianDay(d value.Date) string {
	t := d.MidnightUTC()
	return fmt.Sprintf("%d %s %d", t.Day(), months[t.Month()-1], t.Year())
}

func channelLabel(channel string) string {
	if channel == "teller" {
		return "Loket"
	}
	return "Kolektif"
}
