package http

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/accounting/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/accounting/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

var errNoDatabase = app.Refusal(501, "not-implemented", "Fitur ini belum tersedia")

// known maps what the rules refuse to what a person reads.
var known = map[error]*app.ProblemDetails{
	roster.ErrOff:            app.Refusal(403, "accounting-off", "Akuntansi belum dibuka untuk sekolah ini"),
	domain.ErrNotFound:       app.Refusal(404, "not-found", "Data tidak ditemukan"),
	domain.ErrBooksMissing:   app.Refusal(409, "books-missing", "Pembukuan belum dimulai"),
	domain.ErrBooksOpen:      app.Refusal(409, "books-open", "Pembukuan sudah dimulai. Muat ulang halaman"),
	domain.ErrCodeTaken:      app.Refusal(409, "account-code-taken", "Kode akun sudah dipakai"),
	domain.ErrNameTaken:      app.Refusal(409, "fund-name-taken", "Nama dana sudah dipakai"),
	domain.ErrAccountInUse:   app.Refusal(409, "account-in-use", "Akun ini sudah dipakai, jadi jenisnya tidak bisa diganti"),
	domain.ErrUnbalanced:     app.Refusal(422, "entry-unbalanced", "Jumlah debit dan kredit harus sama"),
	domain.ErrMonthClosed:    app.Refusal(409, "month-closed", "Bulan ini sudah ditutup"),
	domain.ErrMonthOpen:      app.Refusal(409, "month-open", "Belum ada bulan yang ditutup"),
	domain.ErrMonthNotEnded:  app.Refusal(409, "month-not-ended", "Bulan ini belum selesai"),
	domain.ErrOpeningExists:  app.Refusal(409, "opening-exists", "Saldo awal sudah dicatat. Batalkan dulu catatan yang lama"),
	domain.ErrReversed:       app.Refusal(409, "entry-reversed", "Catatan ini sudah dibatalkan"),
	domain.ErrPeriod:         app.Refusal(422, "period-invalid", "Pilih periode dalam satu tahun buku setelah pembukuan dimulai"),
	domain.ErrBudgetApproved: app.Refusal(409, "budget-approved", "Anggaran ini sudah disetujui"),
	domain.ErrBudgetDraft:    app.Refusal(409, "budget-draft", "Anggaran ini belum disetujui"),
	domain.ErrKeyReused:      app.Refusal(422, "idempotency-key-reused", "Permintaan ini sudah dipakai untuk isian lain"),
	domain.ErrTransferMoved:  app.Refusal(409, "transfer-moved", "Status transfer sudah berubah. Muat ulang halaman"),
	domain.ErrTransferEntry:  app.Refusal(409, "entry-of-transfer", "Catatan ini berasal dari transfer antarlembaga. Batalkan dari halaman Transfer"),
	domain.ErrNoUnitAccount:  app.Refusal(409, "unit-account-missing", "Buat dulu akun untuk uang dari atau ke lembaga lain"),
	domain.ErrNotOffice:      app.Refusal(409, "office-only", "Hanya kantor yayasan yang mengatur iuran"),
	domain.ErrUnavailable:    app.Refusal(503, "accounting-unavailable", "Data pembukuan belum bisa diperiksa"),
	roster.ErrUnavailable:    app.Refusal(503, "accounting-unavailable", "Data pembukuan belum bisa diperiksa"),
}

func problem(err error) error {
	var version *domain.VersionError
	var field *domain.FieldError
	var open *domain.DayOpenError
	switch {
	case errors.As(err, &version):
		return app.StaleVersion(version.Current)
	case errors.As(err, &field):
		return app.FieldProblem(field.Field, field.Message)
	case errors.As(err, &open):
		return app.Refusal(409, "finance-day-open", "Kunci dulu tanggal "+open.Day.MidnightUTC().Format("02/01/2006")+" di Tutup kas")
	}
	for reason, p := range known {
		if errors.Is(err, reason) {
			copied := *p
			return &copied
		}
	}
	return app.Failure(503, "Data pembukuan belum bisa diproses", err)
}

func private[D, T any](h Handler, run func() (D, error), show func(D) T) (*app.PrivateBody[T], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	out, err := run()
	if err != nil {
		return nil, problem(err)
	}
	return app.Private(show(out)), nil
}

func created[D, T any](h Handler, run func() (D, bool, error), show func(D) T) (*app.CreatedBody[T], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	out, replay, err := run()
	if err != nil {
		return nil, problem(err)
	}
	return app.Created(show(out), replay), nil
}

func (h Handler) books(ctx context.Context, _ *struct{}) (*app.PrivateBody[Books], error) {
	return private(h, func() (application.Overview, error) { return h.service.Books(ctx) }, booksBody)
}

func (h Handler) openBooks(ctx context.Context, in *openBooksInput) (*app.CreatedBody[Books], error) {
	return created(h, func() (application.Overview, bool, error) {
		return h.service.OpenBooks(ctx, in.Key, in.Body.FirstMonth, in.Body.Since)
	}, booksBody)
}

func (h Handler) addAccount(ctx context.Context, in *addAccountInput) (*app.CreatedBody[BookAccount], error) {
	return created(h, func() (domain.Account, bool, error) {
		return h.service.AddAccount(ctx, in.Key, accountText(in.Body))
	}, account)
}

func (h Handler) saveAccount(ctx context.Context, in *saveAccountInput) (*app.PrivateBody[BookAccount], error) {
	return private(h, func() (domain.Account, error) {
		return h.service.SaveAccount(ctx, in.ID, in.Version(), accountText(in.Body))
	}, account)
}

func (h Handler) addFund(ctx context.Context, in *addFundInput) (*app.CreatedBody[BookFund], error) {
	return created(h, func() (domain.Fund, bool, error) {
		return h.service.AddFund(ctx, in.Key, in.Body.Name, in.Body.Restricted)
	}, fund)
}

func (h Handler) saveFund(ctx context.Context, in *saveFundInput) (*app.PrivateBody[BookFund], error) {
	return private(h, func() (domain.Fund, error) {
		return h.service.SaveFund(ctx, in.ID, in.Version(), domain.FundText{Name: in.Body.Name, Archived: in.Body.Archived})
	}, fund)
}

func (h Handler) closeMonth(ctx context.Context, in *closeMonthInput) (*app.PrivateBody[BookCalendar], error) {
	return private(h, func() (domain.Book, error) { return h.service.CloseMonth(ctx, in.Version(), in.Body.Through) }, calendar)
}

func (h Handler) reopenMonth(ctx context.Context, in *reopenMonthInput) (*app.PrivateBody[BookCalendar], error) {
	return private(h, func() (domain.Book, error) { return h.service.ReopenMonth(ctx, in.Version(), in.Body.Reason) }, calendar)
}

func (h Handler) entries(ctx context.Context, in *listEntriesInput) (*app.PrivateBody[BookEntryList], error) {
	return private(h, func() (application.EntryPage, error) {
		return h.service.Entries(ctx, application.EntryFilter{Search: in.Search, From: in.From, To: in.To, Before: in.Cursor, Limit: in.Limit})
	}, entryList)
}

func (h Handler) addEntry(ctx context.Context, in *addEntryInput) (*app.CreatedBody[BookEntry], error) {
	return created(h, func() (domain.Entry, bool, error) { return h.service.AddEntry(ctx, in.Key, entryText(in.Body)) }, entryBody)
}

func (h Handler) reverseEntry(ctx context.Context, in *reverseEntryInput) (*app.CreatedBody[BookEntry], error) {
	return created(h, func() (domain.Entry, bool, error) {
		return h.service.ReverseEntry(ctx, in.Key, in.ID, in.Body.Reason)
	}, entryBody)
}

func (h Handler) financeEntries(ctx context.Context, in *Between) (*app.PrivateBody[FinanceJournal], error) {
	return private(h, func() ([]application.FinanceEntry, error) { return h.service.FinanceEntries(ctx, in.From, in.To) }, financeJournal)
}

func (h Handler) ledger(ctx context.Context, in *ledgerInput) (*app.PrivateBody[AccountLedger], error) {
	return private(h, func() (application.Ledger, error) { return h.service.Ledger(ctx, in.ID, in.From, in.To) }, ledgerBody)
}

func (h Handler) statements(ctx context.Context, in *Between) (*app.PrivateBody[FinancialStatements], error) {
	return private(h, func() (application.Statements, error) { return h.service.Statements(ctx, in.From, in.To) }, statementsBody)
}

func (h Handler) foundation(ctx context.Context, in *foundationInput) (*app.PrivateBody[FoundationStatements], error) {
	return private(h, func() (application.Group, error) { return h.service.Foundation(ctx, in.From, in.To) }, foundationBody)
}

func (h Handler) budget(ctx context.Context, in *YearPath) (*app.PrivateBody[BookBudget], error) {
	return private(h, func() (application.BudgetView, error) { return h.service.Budget(ctx, in.Year) }, budgetBody)
}

func (h Handler) saveBudget(ctx context.Context, in *saveBudgetInput) (*app.PrivateBody[BookBudget], error) {
	return private(h, func() (application.BudgetView, error) {
		return h.service.SaveBudget(ctx, in.Year, in.Version(), budgetLines(in.Body))
	}, budgetBody)
}

func (h Handler) approveBudget(ctx context.Context, in *moveBudgetInput) (*app.PrivateBody[BookBudget], error) {
	return private(h, func() (application.BudgetView, error) {
		return h.service.ApproveBudget(ctx, in.Year, in.Version())
	}, budgetBody)
}

func (h Handler) reopenBudget(ctx context.Context, in *moveBudgetInput) (*app.PrivateBody[BookBudget], error) {
	return private(h, func() (application.BudgetView, error) {
		return h.service.ReopenBudget(ctx, in.Year, in.Version())
	}, budgetBody)
}
