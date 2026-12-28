package http

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/coop/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/coop/internal/domain"
)

var errNoDatabase = app.Refusal(501, "not-implemented", "Fitur ini belum tersedia")

// known maps what the rules refuse to what a person reads.
var known = map[error]*app.ProblemDetails{
	domain.ErrOff:           app.Refusal(403, "coop-off", "Koperasi belum dibuka untuk sekolah ini"),
	domain.ErrNoStaff:       app.Refusal(409, "coop-no-staff-record", "Akun Anda belum terhubung ke data pegawai"),
	domain.ErrNotFound:      app.Refusal(404, "not-found", "Data tidak ditemukan"),
	domain.ErrTaskOnly:      app.Refusal(403, "coop-task-only", "Hanya pengurus dan pengawas koperasi yang bisa membuka ini"),
	domain.ErrOfficerOnly:   app.Refusal(403, "officer-only", "Hanya pengurus koperasi yang bisa mencatat"),
	domain.ErrHoldsMoney:    app.Refusal(409, "officer-holds-money", "Pengurus ini masih memegang uang koperasi"),
	domain.ErrMember:        app.Refusal(409, "already-member", "Orang ini sudah menjadi anggota"),
	domain.ErrSavingsShort:  app.Refusal(422, "savings-short", "Simpanannya tidak cukup"),
	domain.ErrCashShort:     app.Refusal(422, "cash-short", "Uang yang tercatat tidak cukup"),
	domain.ErrStockShort:    app.Refusal(422, "stock-short", "Stoknya tidak cukup"),
	domain.ErrStockLeft:     app.Refusal(409, "stock-left", "Barang ini masih ada di rak. Hitung stoknya sampai nol dulu"),
	domain.ErrPriceChanged:  app.Refusal(409, "price-changed", "Harganya sudah berubah"),
	domain.ErrNameTaken:     app.Refusal(409, "product-name-taken", "Nama barang ini sudah dipakai"),
	domain.ErrSchoolGoods:   app.Refusal(422, "school-goods-off", "Seragam dan buku pelajaran belum bisa dijual di sini"),
	domain.ErrReturned:      app.Refusal(409, "already-returned", "Barang ini sudah dikembalikan"),
	domain.ErrOrderChanged:  app.Refusal(409, "order-changed", "Status pesanan ini sudah berubah"),
	domain.ErrManyOrders:    app.Refusal(409, "too-many-orders", "Selesaikan dulu pesanan yang ada"),
	domain.ErrAsked:         app.Refusal(409, "correction-open", "Koreksi untuk catatan ini sudah diajukan"),
	domain.ErrDecided:       app.Refusal(409, "correction-decided", "Koreksi ini sudah diputuskan"),
	domain.ErrOwnRequest:    app.Refusal(403, "own-request", "Orang lain yang harus menyetujui"),
	domain.ErrUncorrectable: app.Refusal(409, "correction-not-possible", "Catatan ini tidak bisa dibatalkan lagi"),
	domain.ErrYearOpen:      app.Refusal(409, "year-open", "Yang bisa dibagi hanya hasil usaha tahun lalu"),
	domain.ErrNoProfit:      app.Refusal(409, "nothing-to-divide", "Tidak ada hasil usaha yang bisa dibagi"),
	domain.ErrNobody:        app.Refusal(422, "nobody-to-share", "Belum ada anggota yang berhak atas salah satu bagian"),
	domain.ErrDivided:       app.Refusal(409, "profit-divided", "Hasil usaha tahun ini sudah dibagi"),
	domain.ErrProfitChanged: app.Refusal(409, "profit-changed", "Pembagian berubah. Buka lagi dan baca versi terbaru."),
	domain.ErrKeyReused:     app.Refusal(422, "idempotency-key-reused", "Permintaan ini sudah dipakai untuk isian lain"),
	domain.ErrBusy:          app.Refusal(503, "coop-busy", "Koperasi sedang ramai. Coba lagi sebentar"),
	domain.ErrUnavailable:   app.Refusal(503, "coop-unavailable", "Data koperasi belum bisa diperiksa"),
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
	return app.Failure(503, "Data koperasi belum bisa diproses", err)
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
func record(h Handler, count int, run func(*application.Service) (bool, error)) (*app.CreatedBody[CoopRecorded], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	replay, err := run(h.service)
	if err != nil {
		return nil, problem(err)
	}
	return app.Created(CoopRecorded{Count: int32(count)}, replay), nil //nolint:gosec // a request holds at most 500
}

func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func each[T, U any](rows []T, show func(T) U) []U {
	out := make([]U, len(rows))
	for i, x := range rows {
		out[i] = show(x)
	}
	return out
}

func named(ids []value.ID, names map[value.ID]string) []CoopStaff {
	return each(ids, func(id value.ID) CoopStaff { return CoopStaff{ID: id, Name: names[id]} })
}

func (h Handler) rules(ctx context.Context, _ *struct{}) (*app.PrivateBody[CoopRules], error) {
	return read(h, func(s *application.Service) (application.Settings, error) { return s.Settings(ctx) }, func(r application.Settings) CoopRules {
		return CoopRules{Entry: r.Entry, Regular: r.Regular, Officers: named(r.Officers, r.Names), Supervisors: named(r.Supervisors, r.Names), Version: r.Version}
	})
}

func (h Handler) setRules(ctx context.Context, in *rulesInput) (*noContent, error) {
	return write(h, func(s *application.Service) error {
		return s.SaveSettings(ctx, application.Rules{Entry: in.Body.Entry, Regular: in.Body.Regular, Version: in.Version(), Officers: in.Body.OfficerIDs, Supervisors: in.Body.SupervisorIDs})
	})
}

func (h Handler) colleagues(ctx context.Context, _ *struct{}) (*app.PrivateBody[CoopStaffList], error) {
	return read(h, func(s *application.Service) ([]application.Colleague, error) { return s.Colleagues(ctx) }, func(rows []application.Colleague) CoopStaffList {
		return CoopStaffList{Items: each(rows, func(x application.Colleague) CoopStaff { return CoopStaff(x) })}
	})
}

func savedBody(s domain.Savings) CoopSaved {
	return CoopSaved{Entry: s.Entry, Regular: s.Regular, Voluntary: s.Voluntary}
}

func memberBody(m application.Saver) CoopMember {
	return CoopMember{ID: m.ID, Number: m.Number, Name: m.Name, ClassName: m.Class, Pupil: m.Student != nil, JoinedOn: m.JoinedOn, LeftOn: m.LeftOn, Savings: savedBody(m.Savings), Bought: m.Bought, PaidRegular: m.PaidRegular}
}

func (h Handler) members(ctx context.Context, _ *struct{}) (*app.PrivateBody[CoopMembers], error) {
	return read(h, func(s *application.Service) ([]application.Saver, error) { return s.Savers(ctx) }, func(rows []application.Saver) CoopMembers {
		return CoopMembers{Items: each(rows, memberBody)}
	})
}

// movementBody shows a sale with what it took from the shelf as plain numbers. left is nil for anything but a sale.
func movementBody(m application.Kept, staff map[value.ID]string, left map[value.ID]int32) CoopMovement {
	out := CoopMovement{
		ID: m.ID, Kind: m.Kind, Amount: m.Amount, Via: optional(m.Via), Note: m.Note, StaffName: staff[m.Staff], RecordedAt: m.At,
		Correction: optional(m.Corrected), Correctable: m.Correctable() && (m.Corrected == "" || m.Corrected == domain.Refused),
		Lines: each(m.Lines, func(l domain.Line) CoopLine {
			if m.Kind == domain.Sale {
				l.Quantity, l.Cost = -l.Quantity, -l.Cost
			}
			return CoopLine{VariantID: l.Variant, Name: l.Name, Price: l.Price, Quantity: l.Quantity, Cost: l.Cost, Left: left[l.Variant]}
		}),
	}
	if m.From != nil {
		out.FromStaff = staff[*m.From]
	}
	return out
}

func movementsBody(rows []application.Kept, staff map[value.ID]string) []CoopMovement {
	return each(rows, func(m application.Kept) CoopMovement { return movementBody(m, staff, nil) })
}

func accountBody(a application.Account) CoopMemberAccount {
	return CoopMemberAccount{CoopMember: memberBody(a.Saver), Movements: movementsBody(a.Movements, a.Staff), Shares: each(a.Shares, func(x application.YearShare) CoopYearShare {
		return CoopYearShare{Year: x.Year, FromSavings: x.FromSavings, FromPurchases: x.FromPurchases, At: x.At}
	})}
}

func (h Handler) member(ctx context.Context, in *MemberPath) (*app.PrivateBody[CoopMemberAccount], error) {
	return read(h, func(s *application.Service) (application.Account, error) { return s.Account(ctx, in.ID) }, accountBody)
}

func (h Handler) mine(ctx context.Context, _ *struct{}) (*app.PrivateBody[CoopMine], error) {
	return read(h, func(s *application.Service) (application.Mine, error) { return s.Mine(ctx) }, func(m application.Mine) CoopMine {
		out := CoopMine{Task: optional(m.Task), UsualEntry: m.Entry, UsualRegular: m.Regular}
		if m.Account != nil {
			own := accountBody(*m.Account)
			out.Account = &own
		}
		return out
	})
}

func (h Handler) people(ctx context.Context, _ *struct{}) (*app.PrivateBody[CoopPeople], error) {
	return read(h, func(s *application.Service) ([]application.Person, error) { return s.People(ctx) }, func(rows []application.Person) CoopPeople {
		return CoopPeople{Items: each(rows, func(p application.Person) CoopPerson {
			return CoopPerson{StaffID: p.Staff, StudentID: p.Student, Name: p.Name, ClassName: p.Class, MemberID: p.Member, Number: p.Number}
		})}
	})
}

func (h Handler) join(ctx context.Context, in *joinInput) (*app.PrivateBody[CoopJoined], error) {
	return read(h, func(s *application.Service) (application.Member, error) {
		return s.Join(ctx, application.Member{Staff: in.Body.StaffID, Student: in.Body.StudentID, AgreedOn: in.Body.GuardianAgreedOn})
	}, func(m application.Member) CoopJoined { return CoopJoined{ID: m.ID, Number: m.Number} })
}

func (h Handler) leave(ctx context.Context, in *leavingInput) (*app.CreatedBody[CoopRecorded], error) {
	return record(h, 1, func(s *application.Service) (bool, error) { return s.Leave(ctx, in.ID, in.Body.Via, in.Key) })
}

func (h Handler) save(ctx context.Context, in *savingsInput) (*app.CreatedBody[CoopRecorded], error) {
	b := application.Savings{Kind: in.Body.Kind, Via: in.Body.Via, Note: strings.TrimSpace(in.Body.Note), Entries: each(in.Body.Entries, func(e CoopSavingEntry) application.Saving {
		return application.Saving{Member: e.MemberID, Amount: e.Amount}
	})}
	return record(h, len(b.Entries), func(s *application.Service) (bool, error) { return s.Save(ctx, b, in.Key) })
}

func fundBody(f application.Fund) CoopFund { return CoopFund(f) }

func (h Handler) till(ctx context.Context, _ *struct{}) (*app.PrivateBody[CoopCash], error) {
	return read(h, func(s *application.Service) (application.Till, error) { return s.Till(ctx) }, func(t application.Till) CoopCash {
		return CoopCash{Bank: t.Bank, Stock: t.Stock, Result: t.Result, Funds: each(t.Funds, fundBody), Movements: movementsBody(t.Movements, t.Staff), Pots: each(t.Pots, func(p application.Pot) CoopPot {
			return CoopPot{StaffID: p.Staff, StaffName: p.Name, Mine: p.Staff == t.Me, Amount: p.Amount}
		})}
	})
}

func (h Handler) pay(ctx context.Context, in *moneyInput) (*app.CreatedBody[CoopRecorded], error) {
	p := application.Payment{Kind: in.Body.Kind, Amount: in.Body.Amount, Note: strings.TrimSpace(in.Body.Note), From: in.Body.FromStaffID, Fund: in.Body.FundID}
	if in.Body.Via != nil {
		p.Via = *in.Body.Via
	}
	return record(h, 1, func(s *application.Service) (bool, error) { return s.Pay(ctx, p, in.Key) })
}

func (h Handler) corrections(ctx context.Context, _ *struct{}) (*app.PrivateBody[CoopCorrections], error) {
	return read(h, func(s *application.Service) (application.Requests, error) { return s.Corrections(ctx) }, func(r application.Requests) CoopCorrections {
		return CoopCorrections{Items: each(r.Items, func(x application.Asked) CoopCorrection {
			mine := x.RequestedBy == r.Me
			out := CoopCorrection{ID: x.ID, Movement: movementBody(x.Movement, r.Staff, nil), MemberName: x.Member, Reason: x.Reason, RequestedBy: r.Staff[x.RequestedBy], RequestedAt: x.RequestedAt,
				Mine: mine, Decidable: r.MayDecide && !mine && x.State == domain.Asked, State: x.State}
			if x.DecidedBy != nil {
				out.DecidedBy = r.Staff[*x.DecidedBy]
			}
			return out
		})}
	})
}

func (h Handler) ask(ctx context.Context, in *askInput) (*noContent, error) {
	return write(h, func(s *application.Service) error { return s.AskCorrection(ctx, in.ID, in.Body.Reason) })
}

func (h Handler) decide(ctx context.Context, in *decideInput) (*noContent, error) {
	return write(h, func(s *application.Service) error { return s.DecideCorrection(ctx, in.ID, in.Body.Approve) })
}

func (h Handler) year(ctx context.Context, in *YearPath) (*app.PrivateBody[CoopYear], error) {
	return read(h, func(s *application.Service) (application.Year, error) { return s.Year(ctx, in.Year) }, func(y application.Year) CoopYear {
		var cash value.Rupiah
		for _, x := range y.Cash {
			cash += x
		}
		out := CoopYear{Opening: y.Opening, Sales: y.Sales, Returned: y.Returned, Cost: y.Cost, Differences: y.Differences, Income: y.Income, Expenses: y.Expenses, Corrected: y.Corrected, Divided: y.Divided, Result: y.Result,
			Cash: cash, Bank: y.Bank, Stock: y.Stock, Savings: savedBody(y.Savings), Funds: each(y.Funds, fundBody), Divisible: y.Open}
		if y.Division != nil {
			out.Profit = profitBody(y)
		}
		return out
	})
}

func profitBody(y application.Year) *CoopProfit {
	x := y.Division
	out := &CoopProfit{Version: x.Version, Amount: x.Amount, PreparedBy: y.Staff[x.PreparedBy], MeetingOn: x.MeetingOn, Approvable: y.Open && y.MayDecide && x.PreparedBy != y.Me,
		Parts: each(x.Parts, func(p domain.Part) CoopProfitPart { return CoopProfitPart(p) }),
		Shares: each(x.Shares, func(s domain.Share) CoopProfitShare {
			m := y.Members[s.Member]
			return CoopProfitShare{MemberID: s.Member, Number: m.Number, Name: m.Name, ClassName: m.Class, FromSavings: s.FromSavings, FromPurchases: s.FromPurchases}
		})}
	if x.ApprovedBy != nil {
		out.ApprovedBy = y.Staff[*x.ApprovedBy]
	}
	return out
}

func (h Handler) prepare(ctx context.Context, in *prepareInput) (*noContent, error) {
	parts := each(in.Body.Parts, func(p CoopProfitPartForm) domain.Part {
		return domain.Part{Kind: p.Kind, Name: strings.TrimSpace(p.Name), Permille: p.Permille}
	})
	return write(h, func(s *application.Service) error { return s.PrepareProfit(ctx, in.Year, parts) })
}

func (h Handler) approve(ctx context.Context, in *approveInput) (*noContent, error) {
	return write(h, func(s *application.Service) error {
		return s.ApproveProfit(ctx, in.Year, in.Body.Version, in.Body.MeetingOn, in.Body.Amount)
	})
}
