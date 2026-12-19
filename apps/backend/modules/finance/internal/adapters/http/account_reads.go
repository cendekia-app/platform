package http

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

func (h *Savings) canRead() bool {
	return h.reads != nil && h.reads.Access != nil && h.reads.People != nil && h.reads.Roster != nil
}

// WithReads attaches the class-scoped savings queries.
func (h *Savings) WithReads(r *application.AccountReads) *Savings { h.reads = r; return h }

func viewBody(a application.AccountView) SavingsAccount {
	body := accountBody(a.Account)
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
	q := application.AccountFilter{Status: in.Status, CardCode: in.CardCode}
	for _, target := range []struct {
		s  string
		id *value.ID
	}{{in.ClassGroupID, &q.Class}, {in.StudentID, &q.Student}} {
		if target.s != "" {
			id, err := uuid.Parse(target.s)
			if err != nil || id == uuid.Nil {
				return &result[SavingsAccountList]{Body: SavingsAccountList{Items: []SavingsAccount{}}}, nil
			}
			*target.id = id
		}
	}
	rows, err := h.reads.Visible(ctx, q, "finance.account.read")
	if err != nil {
		return nil, accountProblem(err)
	}
	rows, next, err := application.AccountPage(rows, in.Limit, in.Cursor)
	if err != nil {
		return nil, accountProblem(err)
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
	return &result[SavingsMovementList]{Body: body}, nil
}

func (h *Savings) movement(ctx context.Context, m ledger.Movement) (SavingsMovement, error) {
	row := SavingsMovement{ID: m.PostingID, JournalID: m.JournalID, PostedOn: m.On, RecordedAt: m.RecordedAt, Amount: int64(m.Change), BalanceAfter: int64(m.BalanceAfter)}
	switch m.Source {
	case ledger.SourceCollectiveDeposit:
		row.Kind = "deposit"
		row.Channel = new("collective")
	case ledger.SourceTellerDeposit:
		row.Kind = "deposit"
		row.Channel = new("teller")
	case ledger.SourceDepositCorrection:
		row.Kind = "correction_replacement"
	case ledger.SourceReversal:
		row.Kind = "correction_reversal"
	case ledger.SourceMigration:
		row.Kind = "migration"
	default:
		return row, fmt.Errorf("unsupported savings movement %q", m.Source)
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
