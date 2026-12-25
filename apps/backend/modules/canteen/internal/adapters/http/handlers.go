package http

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/canteen/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/canteen/internal/domain"
)

var errNoDatabase = app.Refusal(501, "not-implemented", "Fitur ini belum tersedia")

// known maps what the rules refuse to what a person reads.
var known = map[error]*app.ProblemDetails{
	domain.ErrOff:           app.Refusal(403, "canteen-off", "Uang saku dan kantin belum dibuka untuk sekolah ini"),
	domain.ErrNoStaff:       app.Refusal(409, "canteen-no-staff-record", "Akun Anda belum terhubung ke data pegawai"),
	domain.ErrNotFound:      app.Refusal(404, "not-found", "Data tidak ditemukan"),
	domain.ErrKeepersOnly:   app.Refusal(403, "keeper-only", "Hanya petugas uang saku yang bisa membuka ini"),
	domain.ErrBankOnly:      app.Refusal(403, "bank-treasurer-only", "Uang di rekening bank hanya dicatat oleh bendahara"),
	domain.ErrHoldsMoney:    app.Refusal(409, "keeper-holds-money", "Petugas ini masih memegang uang saku"),
	domain.ErrBalanceShort:  app.Refusal(422, "balance-short", "Saldo tidak cukup"),
	domain.ErrCashShort:     app.Refusal(422, "cash-short", "Uang yang tercatat tidak cukup"),
	domain.ErrLimit:         app.Refusal(422, "limit-reached", "Batas jajan hari ini tidak cukup"),
	domain.ErrBalanceHigh:   app.Refusal(422, "balance-too-high", "Saldo paling banyak Rp10.000.000 per murid"),
	domain.ErrTotalHigh:     app.Refusal(422, "pocket-total-too-high", "Jumlah uang saku di sekolah ini harus di bawah Rp1.000.000.000"),
	domain.ErrNameTaken:     app.Refusal(409, "stall-name-taken", "Nama stan ini sudah dipakai"),
	domain.ErrOutside:       app.Refusal(422, "stall-outside", "Stan yang dikelola pihak luar belum bisa menerima uang saku"),
	domain.ErrOwed:          app.Refusal(409, "stall-owed-money", "Stan ini masih punya uang yang belum dibayarkan"),
	domain.ErrCardUnknown:   app.Refusal(404, "card-unknown", "Kartu tidak dikenal di sekolah ini"),
	domain.ErrCardBlocked:   app.Refusal(422, "card-blocked", "Kartu ini sudah diblokir"),
	domain.ErrReturned:      app.Refusal(409, "sale-returned", "Pembelian ini sudah dikembalikan"),
	domain.ErrNotToday:      app.Refusal(409, "sale-not-today", "Pembelian hanya bisa dikembalikan di hari yang sama"),
	domain.ErrTooOld:        app.Refusal(422, "sale-too-old", "Pembelian ini lebih dari 3 hari yang lalu"),
	domain.ErrMenuChanged:   app.Refusal(409, "menu-changed", "Menu atau harganya sudah berubah. Muat ulang menunya"),
	domain.ErrAsked:         app.Refusal(409, "correction-open", "Koreksi untuk catatan ini sudah diajukan"),
	domain.ErrDecided:       app.Refusal(409, "correction-decided", "Koreksi ini sudah diputuskan"),
	domain.ErrOwnRequest:    app.Refusal(403, "correction-own", "Koreksi harus disetujui orang lain"),
	domain.ErrUncorrectable: app.Refusal(409, "correction-not-possible", "Pembelian dikembalikan lewat kasir di hari yang sama"),
	domain.ErrKeyReused:     app.Refusal(422, "idempotency-key-reused", "Permintaan ini sudah dipakai untuk isian lain"),
	domain.ErrBusy:          app.Refusal(503, "canteen-busy", "Kantin sedang ramai. Coba lagi sebentar"),
	domain.ErrUnavailable:   app.Refusal(503, "canteen-unavailable", "Data kantin belum bisa diperiksa"),
}

func problem(err error) error {
	if version, ok := errors.AsType[*domain.VersionError](err); ok {
		return app.StaleVersion(version.Current)
	}
	if field, ok := errors.AsType[*domain.FieldError](err); ok {
		return app.FieldProblem(field.Field, field.Message)
	}
	for reason, p := range known {
		if !errors.Is(err, reason) {
			continue
		}
		copied := *p
		if entry, ok := errors.AsType[*domain.EntryError](err); ok {
			copied.Errors = []app.ProblemDetail{{Location: fmt.Sprintf("body.entries[%d]", entry.Index), Message: p.Title}}
		}
		return &copied
	}
	return app.Failure(503, "Data kantin belum bisa diproses", err)
}

// read runs a use case and shows what it returns to its reader only.
func read[D, T any](h Handler, run func(*application.Service) (D, error), show func(D) T) (*app.PrivateBody[T], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	out, err := run(h.service)
	if err != nil {
		return nil, problem(err)
	}
	return app.Private(show(out)), nil
}

func write(h Handler, run func(*application.Service) error) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	if err := run(h.service); err != nil {
		return nil, problem(err)
	}
	return &noContent{}, nil
}

// record runs a write that a repeated request does not do twice.
func record(h Handler, count int, run func(*application.Service) (bool, error)) (*app.CreatedBody[PocketRecorded], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	replay, err := run(h.service)
	if err != nil {
		return nil, problem(err)
	}
	return app.Created(PocketRecorded{Count: int32(count)}, replay), nil //nolint:gosec // a request holds at most 500
}

func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func (h Handler) rules(ctx context.Context, _ *struct{}) (*app.PrivateBody[PocketRules], error) {
	return read(h, func(s *application.Service) (application.Settings, error) { return s.Settings(ctx) }, func(r application.Settings) PocketRules {
		return PocketRules{PocketLimitForm: PocketLimitForm{r.Limit}, Keepers: staffBody(r.Keepers, r.Names), Version: r.Version}
	})
}

func staffBody(ids []value.ID, names map[value.ID]string) []PocketStaff {
	out := make([]PocketStaff, len(ids))
	for i, id := range ids {
		out[i] = PocketStaff{ID: id, Name: names[id]}
	}
	return out
}

func (h Handler) setRules(ctx context.Context, in *rulesInput) (*noContent, error) {
	return write(h, func(s *application.Service) error {
		return s.SaveSettings(ctx, application.Rules{Limit: in.Body.DailyLimit, Version: in.Version(), Keepers: in.Body.KeeperIDs})
	})
}

func pupilBody(p application.Purse) PocketPupil {
	return PocketPupil{StudentID: p.ID, Name: p.Name, ClassName: p.Class, LeftSchool: !p.Active, Balance: p.Balance, SpentToday: p.Spent, Spendable: p.Spendable(), OwnLimit: p.Own, OwnLimitBy: optional(p.OwnBy)}
}

func movementBody(m application.Kept, staff, stalls map[value.ID]string) PocketMovement {
	out := PocketMovement{
		ID: m.ID, Kind: m.Kind, Amount: m.Amount, Via: optional(m.Via), Note: m.Note, StaffName: staff[m.Staff], Late: m.Late, Day: m.Day, RecordedAt: m.At,
		Correction: optional(m.Corrected), Returned: m.Returned, Correctable: m.Correctable() && (m.Corrected == "" || m.Corrected == domain.Refused), Lines: linesBody(m.Lines),
	}
	if m.Stall != nil {
		out.StallName = stalls[*m.Stall]
	}
	if m.From != nil {
		out.FromStaff = staff[*m.From]
	}
	return out
}

func linesBody(lines []domain.Line) []PocketPurchaseLine {
	out := make([]PocketPurchaseLine, len(lines))
	for i, l := range lines {
		out[i] = PocketPurchaseLine{Name: l.Name, Price: l.Price, Quantity: l.Quantity, Learning: l.Learning}
	}
	return out
}

func movementsBody(rows []application.Kept, staff, stalls map[value.ID]string) []PocketMovement {
	out := make([]PocketMovement, len(rows))
	for i, m := range rows {
		out[i] = movementBody(m, staff, stalls)
	}
	return out
}

func (h Handler) pocket(ctx context.Context, _ *struct{}) (*app.PrivateBody[PocketMoney], error) {
	return read(h, func(s *application.Service) (application.Pocket, error) { return s.Pocket(ctx) }, func(p application.Pocket) PocketMoney {
		out := PocketMoney{
			PocketLimitForm: PocketLimitForm{p.Limit}, CanUseBank: p.Banks, Pupils: make([]PocketPupil, len(p.Pupils)), Pots: make([]PocketPot, len(p.Pots)),
			Transfers: movementsBody(p.Moves, p.Staff, nil), Bank: p.Bank, Owed: p.Owed,
		}
		for i, x := range p.Pupils {
			out.Pupils[i] = pupilBody(x)
		}
		for i, x := range p.Pots {
			out.Pots[i] = PocketPot{StaffID: x.Staff, StaffName: x.Name, Mine: x.Staff == p.Me, Amount: x.Amount}
		}
		return out
	})
}

func (h Handler) pupil(ctx context.Context, in *StudentPath) (*app.PrivateBody[PupilPocketMoney], error) {
	return read(h, func(s *application.Service) (application.PupilPocket, error) { return s.PupilPocket(ctx, in.ID) }, func(p application.PupilPocket) PupilPocketMoney {
		return PupilPocketMoney{PocketPupil: pupilBody(p.Purse), SchoolLimit: p.School, Movements: movementsBody(p.Movements, p.Staff, p.Stalls)}
	})
}

func (h Handler) setLimit(ctx context.Context, in *limitInput) (*noContent, error) {
	return write(h, func(s *application.Service) error { return s.SetPupilLimit(ctx, in.ID, in.Body.DailyLimit) })
}

func (h Handler) give(ctx context.Context, in *batchInput) (*app.CreatedBody[PocketRecorded], error) {
	b := application.Batch{Kind: in.Body.Kind, Via: in.Body.Via, Note: strings.TrimSpace(in.Body.Note), Entries: make([]application.Entry, len(in.Body.Entries))}
	for i, e := range in.Body.Entries {
		b.Entries[i] = application.Entry{Student: e.StudentID, Amount: e.Amount}
	}
	return record(h, len(b.Entries), func(s *application.Service) (bool, error) { return s.Give(ctx, b, in.Key) })
}

func (h Handler) transfer(ctx context.Context, in *transferInput) (*app.CreatedBody[PocketRecorded], error) {
	return record(h, 1, func(s *application.Service) (bool, error) {
		return s.Transfer(ctx, application.Transfer{Kind: in.Body.Kind, From: in.Body.FromStaffID, Amount: in.Body.Amount}, in.Key)
	})
}

func (h Handler) corrections(ctx context.Context, _ *struct{}) (*app.PrivateBody[PocketCorrections], error) {
	return read(h, func(s *application.Service) (application.Requests, error) { return s.Corrections(ctx) }, func(r application.Requests) PocketCorrections {
		out := PocketCorrections{Items: make([]PocketCorrection, len(r.Items))}
		for i, x := range r.Items {
			row := PocketCorrection{ID: x.ID, Movement: movementBody(x.Movement, r.Staff, r.Stalls), Reason: x.Reason, RequestedBy: r.Staff[x.RequestedBy], RequestedAt: x.RequestedAt, Mine: x.RequestedBy == r.Me, State: x.State, DecidedAt: x.DecidedAt}
			if x.Movement.Student != nil {
				row.StudentName = r.Pupils[*x.Movement.Student].Name
			}
			if x.DecidedBy != nil {
				row.DecidedBy = r.Staff[*x.DecidedBy]
			}
			out.Items[i] = row
		}
		return out
	})
}

func (h Handler) ask(ctx context.Context, in *askInput) (*noContent, error) {
	return write(h, func(s *application.Service) error { return s.AskCorrection(ctx, in.ID, in.Body.Reason) })
}

func (h Handler) decide(ctx context.Context, in *decideInput) (*noContent, error) {
	return write(h, func(s *application.Service) error { return s.DecideCorrection(ctx, in.ID, in.Body.Approve) })
}

func (h Handler) month(ctx context.Context, in *monthInput) (*app.PrivateBody[PocketMonth], error) {
	return read(h, func(s *application.Service) (application.Report, error) { return s.Report(ctx, in.first()) }, func(r application.Report) PocketMonth {
		out := PocketMonth{Opening: r.Opening, Closing: r.Closing, LateSales: r.Late, Cash: r.Cash, Bank: r.Bank, Kinds: make([]PocketMonthKind, len(r.Kinds)), Stalls: make([]PocketMonthStall, len(r.Rows))}
		for i, k := range r.Kinds {
			out.Kinds[i] = PocketMonthKind{Kind: k.Kind, Count: k.Count, Amount: k.Sum}
		}
		for i, x := range r.Rows {
			out.Stalls[i] = PocketMonthStall{Name: x.Name, Opening: x.Opening, Sold: x.Sold, Refunded: x.Refunded, Paid: x.Paid, Corrected: x.Corrected, Closing: x.Closing}
		}
		return out
	})
}

func (h Handler) childPocket(ctx context.Context, _ *struct{}) (*app.PrivateBody[ChildPocketMoney], error) {
	if h.family == nil {
		return nil, errNoDatabase
	}
	p, err := h.family.Pocket(ctx)
	if err != nil {
		return nil, problem(err)
	}
	out := ChildPocketMoney{Balance: p.Balance, SpentToday: p.Spent, SchoolLimit: p.School, OwnLimit: p.Own, OwnLimitBy: optional(p.OwnBy), Movements: make([]ChildPocketMovement, len(p.Movements))}
	for i, m := range p.Movements {
		out.Movements[i] = ChildPocketMovement{ID: m.ID, Kind: m.Kind, StallName: m.Stall, Amount: m.Amount, Note: m.Note, Late: m.Late, Day: m.Day, RecordedAt: m.At, Corrected: m.Corrected, Lines: linesBody(m.Lines)}
	}
	return app.Private(out), nil
}

func (h Handler) setChildLimit(ctx context.Context, in *childLimitInput) (*noContent, error) {
	if h.family == nil {
		return nil, errNoDatabase
	}
	if err := h.family.SetLimit(ctx, in.Body.DailyLimit); err != nil {
		return nil, problem(err)
	}
	return &noContent{}, nil
}
