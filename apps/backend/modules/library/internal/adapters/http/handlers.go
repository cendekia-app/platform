package http

import (
	"context"
	"errors"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/library/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/library/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

var errNoDatabase = app.Refusal(501, "not-implemented", "Fitur ini belum tersedia")

// known maps what the rules refuse to what a person reads.
var known = map[error]*app.ProblemDetails{
	roster.ErrOff:            app.Refusal(403, "library-off", "Perpustakaan belum dibuka untuk sekolah ini"),
	domain.ErrLibrariansOnly: app.Refusal(403, "library-librarians-only", "Hanya pustakawan yang bisa membuka ini"),
	domain.ErrNoStaff:        app.Refusal(409, "library-no-staff-record", "Akun Anda belum terhubung ke data pegawai"),
	domain.ErrNotFound:       app.Refusal(404, "not-found", "Data tidak ditemukan"),
	domain.ErrCodeTaken:      app.Refusal(409, "library-code-taken", "Kode ini sudah dipakai buku lain"),
	domain.ErrCardUnknown:    app.Refusal(404, "library-card-unknown", "Kartu tidak dikenal di sekolah ini"),
	domain.ErrCardBlocked:    app.Refusal(409, "library-card-blocked", "Kartu ini diblokir. Cari murid lewat nama."),
	domain.ErrBorrowerLeft:   app.Refusal(409, "library-borrower-left", "Peminjam sudah tidak aktif di sekolah ini"),
	domain.ErrCopyUnknown:    app.Refusal(404, "library-copy-unknown", "Kode buku tidak ada di katalog"),
	domain.ErrCopyOut:        app.Refusal(409, "library-copy-out", "Buku ini masih dipinjam"),
	domain.ErrNotLendable:    app.Refusal(409, "library-not-lendable", "Buku ini tidak boleh dipinjam"),
	domain.ErrLimit:          app.Refusal(409, "library-limit", "Jumlah pinjaman sudah penuh"),
	domain.ErrHasLateBook:    app.Refusal(409, "library-borrower-late", "Masih ada buku yang terlambat"),
	domain.ErrNotOut:         app.Refusal(409, "library-not-out", "Buku ini tidak sedang dipinjam"),
	domain.ErrNoRenewal:      app.Refusal(409, "library-no-renewal", "Peminjaman ini tidak bisa diperpanjang"),
	domain.ErrKeyReused:      app.Refusal(422, "idempotency-key-reused", "Permintaan ini sudah dipakai untuk isian lain"),
	domain.ErrUnavailable:    app.Refusal(503, "library-unavailable", "Data perpustakaan belum bisa diperiksa"),
	roster.ErrUnavailable:    app.Refusal(503, "library-unavailable", "Data perpustakaan belum bisa diperiksa"),
}

func problem(err error) error {
	var version *domain.VersionError
	var field *domain.FieldError
	switch {
	case errors.As(err, &version):
		return app.StaleVersion(version.Current)
	case errors.As(err, &field):
		return app.FieldProblem(field.Field, field.Message)
	}
	for reason, p := range known {
		if errors.Is(err, reason) {
			copied := *p
			return &copied
		}
	}
	return app.Failure(503, "Data perpustakaan belum bisa diproses", err)
}

// private runs a use case and shows what it returns to its reader only.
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

func (h Handler) listBooks(ctx context.Context, in *listBooksInput) (*app.PrivateBody[LibraryBookPage], error) {
	return private(h, func() (application.BookPage, error) {
		return h.service.Books(ctx, application.BookFilter{Text: in.Text, After: in.Cursor, Limit: in.Limit})
	}, bookPage)
}

func (h Handler) addBook(ctx context.Context, in *addBookInput) (*app.CreatedBody[LibraryBook], error) {
	return created(h, func() (application.BookDetail, bool, error) {
		return h.service.AddBook(ctx, in.Key, in.Body.book(), in.Body.Copies.copies())
	}, bookBody)
}

func (h Handler) importBooks(ctx context.Context, in *importInput) (*app.PrivateBody[LibraryImport], error) {
	rows := each(in.Body.Rows, func(r NewLibraryBook) application.Row {
		return application.Row{Book: r.book(), Copies: r.Copies.copies()}
	})
	return private(h, func() (application.Imported, error) { return h.service.Import(ctx, rows) }, importBody)
}

func (h Handler) getBook(ctx context.Context, in *BookPath) (*app.PrivateBody[LibraryBook], error) {
	return private(h, func() (application.BookDetail, error) { return h.service.Book(ctx, in.ID) }, bookBody)
}

func (h Handler) saveBook(ctx context.Context, in *saveBookInput) (*app.PrivateBody[LibraryBook], error) {
	next := in.Body.book()
	next.ID = in.ID
	return private(h, func() (application.BookDetail, error) { return h.service.SaveBook(ctx, in.Version(), next) }, bookBody)
}

func (h Handler) addCopies(ctx context.Context, in *addCopiesInput) (*app.PrivateBody[LibraryBook], error) {
	return private(h, func() (application.BookDetail, error) {
		return h.service.AddCopies(ctx, in.ID, in.Version(), in.Body.copies())
	}, bookBody)
}

func (h Handler) saveCopy(ctx context.Context, in *saveCopyInput) (*app.PrivateBody[LibraryBook], error) {
	return private(h, func() (application.BookDetail, error) {
		return h.service.SaveCopy(ctx, in.ID, in.Version(), in.Body.State)
	}, bookBody)
}

func (h Handler) getRules(ctx context.Context, _ *struct{}) (*app.PrivateBody[LendingRules], error) {
	return private(h, func() (application.RulesView, error) { return h.service.Rules(ctx) }, rulesBody)
}

func (h Handler) saveRules(ctx context.Context, in *saveRulesInput) (*app.PrivateBody[LendingRules], error) {
	return private(h, func() (application.RulesView, error) {
		return h.service.SaveRules(ctx, in.Version(), domain.Rules{Pupils: in.Body.Pupils.allowance(), Staff: in.Body.Staff.allowance()})
	}, rulesBody)
}

func (h Handler) people(ctx context.Context, in *peopleInput) (*app.PrivateBody[LibraryPeople], error) {
	return private(h, func() (application.Directory, error) { return h.service.People(ctx, in.Class) }, peopleBody)
}

// cardPrefix stands before the code in a card's QR code (0026). A reader may already have removed it.
const cardPrefix = "CDK1:"

func (h Handler) findBorrower(ctx context.Context, in *lookupInput) (*app.PrivateBody[LibraryAccount], error) {
	card, who := "", domain.Borrower{}
	switch {
	case in.Body.Card != nil:
		card = strings.TrimPrefix(*in.Body.Card, cardPrefix)
	case in.Body.Borrower != nil:
		who = in.Body.Borrower.borrower()
	default:
		return nil, app.FieldProblem("body.card", "Pindai kartu atau pilih peminjam")
	}
	return private(h, func() (application.Account, error) { return h.service.FindReader(ctx, card, who) }, accountBody)
}

func (h Handler) listLoans(ctx context.Context, in *listLoansInput) (*app.PrivateBody[LibraryLoanPage], error) {
	return private(h, func() (application.LoanPage, error) {
		return h.service.Loans(ctx, application.LoansQuery{Late: in.Late, OnlyStaff: in.Staff, Class: in.Class, After: in.Cursor, Limit: in.Limit})
	}, loanPage)
}

func (h Handler) lend(ctx context.Context, in *lendInput) (*app.CreatedBody[LibraryAccount], error) {
	var due value.Date
	if in.Body.DueOn != nil {
		due = *in.Body.DueOn
	}
	return created(h, func() (application.Account, bool, error) {
		return h.service.Lend(ctx, in.Key, application.Request{Borrower: in.Body.Borrower.borrower(), Code: in.Body.Code, DueOn: due, Anyway: in.Body.Anyway})
	}, accountBody)
}

func (h Handler) takeBack(ctx context.Context, in *returnInput) (*app.PrivateBody[LibraryLoan], error) {
	return private(h, func() (application.LoanView, error) { return h.service.Return(ctx, in.Body.Code) }, loanBody)
}

func (h Handler) renew(ctx context.Context, in *renewInput) (*app.PrivateBody[LibraryLoan], error) {
	return private(h, func() (application.LoanView, error) { return h.service.Renew(ctx, in.ID, in.Version()) }, loanBody)
}
