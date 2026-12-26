package http

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

func (h *Savings) canRead() bool {
	return h.reads != nil && h.reads.Audit != nil && h.reads.Access != nil && h.reads.People != nil && h.reads.Roster != nil
}

// WithReads attaches the class-scoped savings queries.
func (h *Savings) WithReads(r *application.AccountReads) *Savings { h.reads = r; return h }

func viewBody(a application.AccountView) SavingsAccount {
	body := accountBody(a.Account)
	if !a.PendingHidden {
		body.PendingAmount = &a.Pending
	}
	body.StudentName = &a.Name
	if a.Class != (value.ID{}) {
		body.ClassGroupID = &a.Class
	}
	if a.CardID != (value.ID{}) {
		body.Card = &SavingsCardSummary{ID: a.CardID, Status: a.CardStatus, Version: a.CardVersion}
	}
	return body
}

func (h *Savings) listAccounts(ctx context.Context, in *listSavingsAccountsInput) (*result[SavingsAccountList], error) {
	if !h.canRead() {
		return nil, unavailable()
	}
	q := application.AccountFilter{Status: in.Status}
	for _, target := range []struct {
		s  string
		id *value.ID
	}{{in.ClassGroupID, &q.Class}, {in.StudentID, &q.Student}} {
		if target.s != "" {
			id, err := uuid.Parse(target.s)
			if err != nil {
				return nil, app.Problem(422, "ID kelas atau murid tidak valid", nil)
			}
			if id == uuid.Nil {
				return &result[SavingsAccountList]{Body: SavingsAccountList{Items: []SavingsAccount{}}}, nil
			}
			*target.id = id
		}
	}
	return h.accountPage(ctx, q, in.Limit, in.Cursor, "listSavingsAccounts")
}

// Bound scans per authenticated subject across units on this API instance.
// The invitation limiter is private to auth and also counts shared peer IPs.
type cardWindow struct {
	mu     sync.Mutex
	until  time.Time
	counts map[string]int
}

func (w *cardWindow) allow(subject string, now time.Time) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !now.Before(w.until) {
		w.until = now.Add(time.Minute)
		w.counts = make(map[string]int)
	}
	if w.counts[subject] >= 60 {
		return false
	}
	w.counts[subject]++
	return true
}

func (h *Savings) lookupCard(ctx context.Context, in *lookupSavingsCardInput) (*result[SavingsAccountList], error) {
	if !h.canRead() {
		if h.LocalDemo && h.Cards != nil {
			return h.scan(ctx, in.Body.CardCode)
		}
		return nil, unavailable()
	}
	subject, ok := tenancy.SubjectFrom(ctx)
	if !ok || subject == "" {
		return nil, accountProblem(domain.ErrAccountForbidden)
	}
	if !h.cardLimits.allow(subject, h.reads.Clock.Now()) {
		if err := h.reads.RecordView(ctx, "lookupSavingsCard.rateLimited", nil); err != nil {
			return nil, accountProblem(err)
		}
		return nil, &app.ProblemDetails{Status: 429, Type: "https://cendekia.app/problems/rate-limited", Title: "Terlalu banyak pencarian kartu. Coba lagi sebentar."}
	}
	if h.StudentCards != nil {
		owner, err := h.StudentCards.StudentCard(ctx, in.Body.CardCode)
		if err == nil {
			return h.studentCard(ctx, owner)
		}
		if !errors.Is(err, people.ErrNotFound) {
			return nil, accountProblem(err)
		}
	}
	return h.accountPage(ctx, application.AccountFilter{CardCode: in.Body.CardCode}, 1, "", "lookupSavingsCard")
}

// studentCard opens the account of whoever an identity card belongs to (0026). The card stands in for a savings card
// only to say that it is blocked: a deposit names no card then.
func (h *Savings) studentCard(ctx context.Context, owner people.CardOwner) (*result[SavingsAccountList], error) {
	out, err := h.accountPage(ctx, application.AccountFilter{Student: owner.Student}, 1, "", "lookupSavingsCard")
	if err != nil {
		return nil, err
	}
	if len(out.Body.Items) == 0 {
		return nil, accountProblem(domain.ErrAccountNotFound)
	}
	if owner.Blocked {
		out.Body.Items[0].Card = &SavingsCardSummary{ID: owner.Card, Status: "blocked", Version: owner.Version}
	}
	return out, nil
}

func (h *Savings) accountPage(ctx context.Context, q application.AccountFilter, limit int32, cursor, op string) (*result[SavingsAccountList], error) {
	rows, next, err := h.reads.Page(ctx, q, limit, cursor)
	if err != nil {
		return nil, accountProblem(err)
	}
	// Record even a miss with zero targets. Never include the card code.
	if err := h.reads.RecordView(ctx, op, rows); err != nil {
		return nil, accountProblem(err)
	}
	if q.CardCode != "" && len(rows) == 0 {
		return nil, accountProblem(domain.ErrAccountNotFound)
	}
	body := SavingsAccountList{Items: make([]SavingsAccount, len(rows))}
	for i, a := range rows {
		body.Items[i] = viewBody(a)
	}
	if next != "" {
		body.NextCursor = &next
	}
	return &result[SavingsAccountList]{Body: body}, nil
}

func (h *Savings) movements(ctx context.Context, in *listSavingsMovementsInput) (*result[SavingsMovementList], error) {
	if !h.canRead() {
		return nil, unavailable()
	}
	a, err := h.reads.Detail(ctx, in.AccountID, "finance.account.read")
	if err != nil {
		return nil, accountProblem(err)
	}
	page, err := h.reads.Store.History(ctx, a.LedgerAccountID, in.From, in.To, ledger.Page{Limit: in.Limit, Cursor: in.Cursor})
	if err != nil {
		return nil, accountProblem(err)
	}
	body := SavingsMovementList{Items: make([]SavingsMovement, len(page.Items))}
	for i, m := range page.Items {
		body.Items[i], err = h.movement(ctx, m)
		if err != nil {
			return nil, err
		}
	}
	if page.NextCursor != "" {
		body.NextCursor = &page.NextCursor
	}
	if err := h.reads.RecordView(ctx, "listSavingsMovements", []application.AccountView{a}); err != nil {
		return nil, accountProblem(err)
	}
	return &result[SavingsMovementList]{Body: body}, nil
}

func (h *Savings) movement(ctx context.Context, m ledger.Movement) (SavingsMovement, error) {
	row := SavingsMovement{ID: m.PostingID, JournalID: m.JournalID, PostedOn: m.On, RecordedAt: m.RecordedAt, Amount: int64(m.Change), BalanceAfter: int64(m.BalanceAfter)}
	kind, channel, err := domain.MovementKind(m.Source)
	if err != nil {
		kind = "other"
	}
	row.Kind = kind
	if channel != "" {
		row.Channel = &channel
	}
	if h.reads.Details != nil {
		staff, receipt, channel, err := h.reads.Details(ctx, m)
		if err != nil {
			return row, err
		}
		if channel != "" {
			row.Channel = &channel
		}
		if receipt != "" {
			row.ReceiptNumber = &receipt
		}
		if staff != (value.ID{}) {
			info, err := h.reads.People.Staff(ctx, staff, m.On)
			if err != nil {
				return row, err
			}
			row.RecordedByName = &info.FullName
		}
	}
	return row, nil
}
