package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

// DepositStore executes each operation under the tenant scope.
type DepositStore interface {
	Submit(context.Context, domain.Submission) (domain.RecordedDeposit, error)
	Suggestions(context.Context, domain.Selection) (domain.Form, error)
}

// Deposits handles the ledger-backed channels.
type Deposits struct{ Store DepositStore }

// Record validates a whole batch before acquiring any locks.
func (s Deposits) Record(ctx context.Context, d domain.Submission) (domain.RecordedDeposit, error) {
	if err := d.Validate(); err != nil {
		return domain.RecordedDeposit{}, err
	}
	if s.Store == nil {
		return domain.RecordedDeposit{}, domain.ErrUnavailable
	}
	if d.Teller && (len(d.Lines) != 1 || d.Lines[0].AccountID == (value.ID{})) {
		return domain.RecordedDeposit{}, domain.ErrNotRegistered
	}
	return s.Store.Submit(ctx, d)
}

// Suggestions returns one roster page.
func (s Deposits) Suggestions(ctx context.Context, q domain.Selection) (domain.Form, error) {
	if q.Limit < 1 || q.Limit > 200 {
		return domain.Form{}, domain.ErrCursor
	}
	if s.Store == nil {
		return domain.Form{}, domain.ErrUnavailable
	}
	return s.Store.Suggestions(ctx, q)
}

// Access contains the recorder and relations verified for this operation and day.
type Access struct {
	Staff     value.ID
	Role      string
	Classes   []value.ID
	Classless bool
}

// Class resolves an omitted class only for a single homeroom.
func (a Access) Class(requested value.ID) (value.ID, error) {
	if a.Role != "homeroom_teacher" || a.Staff == (value.ID{}) || len(a.Classes) == 0 {
		return value.ID{}, domain.ErrForbidden
	}
	if requested == (value.ID{}) {
		if len(a.Classes) != 1 {
			return value.ID{}, domain.ErrClassRequired
		}
		return a.Classes[0], nil
	}
	for _, id := range a.Classes {
		if id == requested {
			return id, nil
		}
	}
	return value.ID{}, domain.ErrForbidden
}

// ValidateLines rejects the entire submission on the first invalid member.
func ValidateLines(d domain.Submission, class value.ID, accounts map[value.ID]domain.Candidate) error {
	for i, l := range d.Lines {
		c, ok := accounts[l.AccountID]
		if !ok || c.Class != class {
			if d.Teller {
				return domain.ErrNotRegistered
			}
			return domain.ClassMismatch{Index: i}
		}
		switch c.Status {
		case "closed":
			return domain.ErrClosed
		case "active", "frozen":
		default:
			return domain.ErrUnavailable
		}
	}
	return nil
}

// PendingJournal never increases a student's spendable balance before handover.
func PendingJournal(d domain.RecordedDeposit, line domain.RecordedLine, cash, clearing value.ID) ledger.Journal {
	source := ledger.SourceCollectiveDeposit
	if d.Channel == "teller" {
		source = ledger.SourceTellerDeposit
	}
	return ledger.Journal{Source: source, SourceRef: line.ID, On: d.On, RecordedBy: d.Staff,
		Postings: []ledger.Posting{{Account: cash, Amount: line.Amount}, {Account: clearing, Amount: -line.Amount}}}
}
