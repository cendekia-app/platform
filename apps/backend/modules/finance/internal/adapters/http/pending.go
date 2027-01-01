package http

import (
	"context"
	"errors"
	"fmt"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

func (h *Savings) suggestions(ctx context.Context, in *listDepositSuggestionsInput) (*result[DepositSuggestionList], error) {
	q := domain.Selection{Limit: in.Limit, Cursor: in.Cursor}
	var err error
	if in.ClassGroupID != "" {
		q.Class, err = value.ParseID(in.ClassGroupID)
	} else {
		q.Account, err = value.ParseID(in.AccountID)
	}
	if err != nil {
		return nil, depositProblem(domain.ErrClassRequired)
	}
	form, err := h.Deposits.Suggestions(ctx, q)
	if err != nil {
		return nil, depositProblem(err)
	}
	page := DepositSuggestionList{PostedOn: form.On, Items: make([]DepositSuggestion, len(form.Items))}
	if form.Next != "" {
		page.NextCursor = &form.Next
	}
	for i, s := range form.Items {
		item := DepositSuggestion{AccountID: s.Account, StudentID: s.Student, StudentName: s.Name, AccountStatus: s.Status, Basis: s.Basis, DepositedTodayAmount: s.Today}
		if s.Amount > 0 {
			v := s.Amount
			item.SuggestedAmount = &v
		}
		page.Items[i] = item
	}
	return &result[DepositSuggestionList]{Body: page}, nil
}

func (h *Savings) record(ctx context.Context, response huma.Context, d domain.Submission) (CollectiveDeposit, error) {
	r, err := h.Deposits.Record(ctx, d)
	if errors.Is(err, ledger.ErrBusy) {
		response.SetHeader("Retry-After", "2")
	}
	if err != nil {
		return CollectiveDeposit{}, depositProblem(err)
	}
	if r.Replayed {
		response.SetHeader("Idempotent-Replayed", "true")
	}
	return depositBody(r), nil
}

func depositBody(r domain.RecordedDeposit) CollectiveDeposit {
	out := CollectiveDeposit{ID: r.ID, RecordedBy: &r.Staff, PostedOn: &r.On, Channel: &r.Channel, Lines: make([]DepositLineRecord, len(r.Lines))}
	if r.Class != (value.ID{}) {
		out.ClassGroupID = &r.Class
	}
	if r.Note != "" {
		out.Note = &r.Note
	}
	for i, l := range r.Lines {
		if l.Status == "" {
			l.Status = "pending"
		}
		out.Lines[i] = DepositLineRecord{AccountID: l.AccountID, DepositLineID: l.ID, JournalID: l.Journal, ReceiptID: l.Receipt, ReceiptNumber: l.Number, Amount: l.Amount, Status: l.Status, CorrectedAmount: l.Corrected}
		out.Count++
		out.Total += int64(l.Amount)
	}
	return out
}

func depositProblem(err error) error {
	if unsafeAmount(err) {
		return cashError(422, "amount-out-of-range", "Nilai rupiah melebihi batas")
	}
	return depositFailure(err)
}

// lineFailure names the refused line of a submission, or returns nil if the error is not about one line.
func lineFailure(err error) *app.ProblemDetails {
	var mismatch domain.ClassMismatch
	var over domain.LineOverLimit
	var kind, title, location string
	switch {
	case errors.Is(err, access.ErrNotFound):
		// An account outside the caller's roster is "not found", whatever else is wrong with its line.
		return nil
	case errors.As(err, &mismatch):
		kind, title = "student-not-in-class", "Ada murid yang bukan anggota kelas ini"
		location = fmt.Sprintf("body.lines[%d].accountId", mismatch.Index)
	case errors.As(err, &over):
		kind, title = "validation-failed", "Nominal melebihi batas setoran sekolah"
		location = fmt.Sprintf("body.lines[%d].amount", over.Index)
	default:
		return nil
	}
	return &app.ProblemDetails{
		Status: 422, Type: "https://cendekia.app/problems/" + kind, Title: title,
		Errors: []app.ProblemDetail{{Location: location, Message: title}},
	}
}

func depositFailure(err error) error {
	const checkStudent = "Setoran belum dicatat. Minta operator memeriksa rombel pada tanggal buku."
	problem := func(status int, kind, title string) *app.ProblemDetails {
		return &app.ProblemDetails{Status: status, Type: "https://cendekia.app/problems/" + kind, Title: title}
	}
	if p := lineFailure(err); p != nil {
		return p
	}
	switch {
	case errors.Is(err, domain.ErrNotCleared):
		return cashProblem(err)
	case errors.Is(err, domain.ErrChannelDisabled):
		return problem(422, "channel-not-enabled", "Cara setoran ini tidak dipakai di sekolah ini")
	case errors.Is(err, domain.ErrNotRegistered):
		return problem(422, "student-not-registered", checkStudent)
	case errors.Is(err, domain.ErrStudentLookup):
		return problem(503, "student-status-unavailable", checkStudent)
	case errors.Is(err, domain.ErrCardBlocked):
		return problem(409, "card-blocked", "Kartu diblokir. Saldo tetap aman.")
	case errors.Is(err, access.ErrNotFound):
		return problem(404, "not-found", "Kelas tidak ditemukan")
	case errors.Is(err, domain.ErrUnavailable):
		return problem(501, "not-implemented", "Fitur ini belum tersedia")
	case errors.Is(err, domain.ErrForbidden):
		return problem(403, "forbidden", "Anda tidak punya akses")
	case errors.Is(err, domain.ErrClosed), errors.Is(err, ledger.ErrAccountClosed):
		return problem(409, "account-closed", "Rekening sudah ditutup")
	case errors.Is(err, domain.ErrClassRequired):
		return problem(422, "class-group-required", "Pilih kelas terlebih dahulu")
	case errors.Is(err, domain.ErrCursor):
		return problem(422, "invalid-cursor", "Muat ulang daftar murid")
	case errors.Is(err, domain.ErrIdempotencyKeyReused):
		return problem(422, "idempotency-key-reused", "Kunci sudah dipakai untuk setoran lain")
	case errors.Is(err, ledger.ErrBusy):
		return problem(503, "ledger-busy", "Sistem sedang sibuk. Coba lagi sebentar.")
	case isValidation(err):
		return problem(422, "validation-failed", "Periksa kembali setoran")
	default:
		return err
	}
}
