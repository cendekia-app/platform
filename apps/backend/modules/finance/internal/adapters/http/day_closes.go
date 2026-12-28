package http

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

// dayCloseProblem names the day close refusals; everything else is a cash or deposit problem.
func dayCloseProblem(err error) error {
	if errors.Is(err, domain.ErrLedgerDifference) {
		return cashError(409, "ledger-difference", "Selesaikan selisih buku besar sebelum mengunci tutup kas")
	}
	var denomination domain.DenominationError
	if errors.As(err, &denomination) {
		p := &app.ProblemDetails{Status: 422, Type: "https://cendekia.app/problems/denomination-unknown", Title: "Pecahan uang tidak dikenal",
			Errors: []app.ProblemDetail{{Message: "pecahan ini tidak ada di pengaturan unit", Location: "body.denominations[" + strconv.Itoa(denomination.Index) + "].value"}}}
		return p
	}
	if errors.Is(err, domain.ErrDayOrder) {
		p := &app.ProblemDetails{Status: 409, Type: "https://cendekia.app/problems/day-close-out-of-order", Title: "Tutup kas hari sebelumnya belum dikunci", Detail: err.Error()}
		return p
	}
	for _, p := range []struct {
		err    error
		status int
		title  string
	}{
		{domain.ErrDayFuture, 422, "Tanggal tutup kas belum tiba"},
		{domain.ErrDayClosed, 409, "Hari ini sudah ditutup"},
		{domain.ErrHandoversPending, 409, "Masih ada serah terima yang belum selesai"},
		{domain.ErrStreamCount, 422, "Hitung juga uang biaya sekolah dan sumbangan di brankas"},
		{domain.ErrNoteRequired, 422, "Catatan penutupan kas wajib diisi, minimal 10 karakter"},
		{domain.ErrUnmappedSource, 501, "Fitur ini belum tersedia"},
	} {
		if errors.Is(err, p.err) {
			return cashError(p.status, p.err.Error(), p.title)
		}
	}
	return cashProblem(err)
}

func dayCloseBody(d domain.DayClose) DayClose {
	out := DayClose{ID: d.ID, BusinessDate: d.Date, Status: d.Status,
		CountAttempts: d.Attempts, CreatedBy: d.CreatedBy, CreatedAt: d.Created, Version: d.Version}
	if d.Blind {
		return out
	}
	out.OpeningAmount, out.ExpectedAmount, out.CountedAmount, out.DifferenceAmount = &d.Opening, &d.Expected, &d.Counted, new(d.Difference())
	for _, l := range d.Lines {
		out.Lines = append(out.Lines, DayCloseLine(l))
	}
	for _, c := range d.Denominations {
		out.Denominations = append(out.Denominations, DenominationCount{Value: c.Value, Form: c.Form, Quantity: c.Quantity})
	}
	for _, s := range d.Streams {
		out.Streams = append(out.Streams, DayCloseStream{Stream: s.Stream, OpeningAmount: s.Opening, ExpectedAmount: s.Expected, CountedAmount: s.Counted, DifferenceAmount: s.Difference()})
	}
	if d.Note != "" {
		out.Note = &d.Note
	}
	if d.Status == "locked" {
		out.ReportNumber, out.LockedBy, out.LockedAt = &d.Report, &d.LockedBy, d.Locked
		out.StaffCustodyAtLock = []StaffCustodyAtLock{}
		for _, h := range d.Custody {
			row := StaffCustodyAtLock{CustodyAccountID: h.Account, HolderStaffID: h.Staff}
			if h.Amount != 0 {
				row.Amount = new(h.Amount)
			}
			out.StaffCustodyAtLock = append(out.StaffCustodyAtLock, row)
		}
	}
	return out
}

func domainCounts(in []DenominationCount) []domain.DenominationCount {
	out := make([]domain.DenominationCount, len(in))
	for i, c := range in {
		out[i] = domain.DenominationCount{Denomination: domain.Denomination{Value: c.Value, Form: c.Form}, Quantity: c.Quantity}
	}
	return out
}

func streamCounts(in []DayCloseStreamCount) []domain.StreamCount {
	out := make([]domain.StreamCount, len(in))
	for i, c := range in {
		out[i] = domain.StreamCount{Stream: c.Stream, Amount: c.CountedAmount}
	}
	return out
}

func (h *Savings) changeDayClose(ctx context.Context, c application.DayCloseCommand, response huma.Context) (*result[DayClose], error) {
	row, replay, err := h.DayCloses.Change(ctx, c)
	if err != nil {
		return nil, dayCloseProblem(err)
	}
	if replay && response != nil {
		response.SetHeader("Idempotent-Replayed", "true")
	}
	return &result[DayClose]{Body: dayCloseBody(row)}, nil
}

func (h *Savings) createDayClose(ctx context.Context, in *createDayCloseInput) (*result[DayClose], error) {
	return h.changeDayClose(ctx, application.DayCloseCommand{Action: "create", Key: in.IdempotencyKey, Date: in.Body.BusinessDate, Counts: domainCounts(in.Body.Denominations), Streams: streamCounts(in.Body.Streams)}, in.response)
}

func (h *Savings) recountDayClose(ctx context.Context, in *recountDayCloseInput) (*result[DayClose], error) {
	return h.changeDayClose(ctx, application.DayCloseCommand{Action: "recount", Key: in.IdempotencyKey, ID: in.DayCloseID, Version: cashVersion(in.IfMatch), Counts: domainCounts(in.Body.Denominations), Streams: streamCounts(in.Body.Streams)}, in.response)
}

func (h *Savings) lockDayClose(ctx context.Context, in *lockDayCloseInput) (*result[DayClose], error) {
	c := application.DayCloseCommand{Action: "lock", Key: in.IdempotencyKey, ID: in.DayCloseID, Version: cashVersion(in.IfMatch)}
	if in.Body.Note != nil {
		c.Note = *in.Body.Note
	}
	return h.changeDayClose(ctx, c, in.response)
}

func (h *Savings) getDayClose(ctx context.Context, in *getDayCloseInput) (*pdfOutput, error) {
	rows, err := h.DayCloses.List(ctx, application.DayCloseFilter{ID: in.DayCloseID, Limit: 1})
	if err != nil {
		return nil, dayCloseProblem(err)
	}
	if len(rows) == 0 {
		return nil, cashProblem(domain.ErrCashMissing)
	}
	d := rows[0]
	content := "application/json"
	var body []byte
	if in.Accept == "application/pdf" {
		if d.Status != "locked" {
			return nil, cashError(409, "day-close-not-locked", "Berita acara tersedia setelah kas ditutup")
		}
		content = in.Accept
		body, err = h.closingReport(ctx, d)
		if err == nil {
			read := audit.Read{Operation: "getDayClose", Purpose: "print", TargetType: "finance.day_close", TargetCount: 1, TargetIDs: []value.ID{d.ID}}
			if h.DayCloses.Audit == nil || h.DayCloses.Audit.RecordRead(ctx, read) != nil {
				return nil, app.Problem(503, "Berita acara belum dapat dicetak. Coba lagi sebentar.", nil)
			}
		}
	} else {
		body, err = json.Marshal(dayCloseBody(d))
	}
	if err != nil {
		return nil, dayCloseProblem(err)
	}
	return &pdfOutput{Body: func(c huma.Context) {
		c.SetHeader("Content-Type", content)
		c.SetHeader("Cache-Control", "private, no-store")
		c.SetHeader("Vary", "Accept")
		if content == "application/pdf" {
			c.SetHeader("Content-Disposition", "inline; filename=tutup-kas-"+d.Date.String()+".pdf")
		}
		_, _ = c.BodyWriter().Write(body)
	}}, nil
}

func (h *Savings) listDayCloses(ctx context.Context, in *listDayClosesInput) (*result[DayClosePage], error) {
	q := application.DayCloseFilter{From: in.BusinessDateFrom, To: in.BusinessDateTo, Status: in.Status, Limit: in.Limit}
	if in.Cursor != "" {
		before, err := value.ParseDate(in.Cursor)
		if err != nil {
			return nil, cashProblem(domain.ErrCursor)
		}
		q.Before = before
	}
	rows, err := h.DayCloses.List(ctx, q)
	if err != nil {
		return nil, dayCloseProblem(err)
	}
	out := DayClosePage{Items: []DayClose{}}
	for i, row := range rows {
		if i == int(q.Limit) {
			out.NextCursor = new(rows[i-1].Date.String())
			break
		}
		out.Items = append(out.Items, dayCloseBody(row))
	}
	return &result[DayClosePage]{Body: out}, nil
}

func (h *Savings) businessDay(ctx context.Context, _ *struct{}) (*result[BusinessDay], error) {
	day, err := h.DayCloses.Day(ctx)
	if err != nil {
		return nil, dayCloseProblem(err)
	}
	return &result[BusinessDay]{Body: BusinessDay{Today: day.Today, PostingDate: day.Posting, TodayLocked: day.TodayLocked, OldestUnlockedDate: day.OldestUnlocked, SafeStreams: append([]string{}, day.Streams...)}}, nil
}
