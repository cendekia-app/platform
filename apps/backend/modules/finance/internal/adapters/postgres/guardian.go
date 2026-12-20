package postgres

import (
	"context"
	"errors"
	"fmt"
	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/jackc/pgx/v5"
)

func (s Debits) verify(ctx context.Context, x *cashTx, d domain.DebitRequest, c domain.DeskDecision, pin string) error {
	if d.RequestedBy == x.actor.Staff {
		return domain.Refusal("same-person-refused")
	}
	if s.People == nil {
		return domain.ErrUnavailable
	}
	links, err := s.People.GuardiansOf(ctx, d.StudentID)
	if err != nil {
		return err
	}
	for _, g := range links {
		if g.ID != c.Guardian {
			continue
		}
		maker, err := s.People.Staff(ctx, d.RequestedBy, x.day)
		if err != nil {
			return err
		}
		desk, err := s.People.Staff(ctx, x.actor.Staff, x.day)
		if err != nil {
			return err
		}
		if maker.PersonID == (value.ID{}) || desk.PersonID == (value.ID{}) || g.PersonID == (value.ID{}) {
			return domain.ErrUnavailable
		}
		if maker.PersonID == desk.PersonID || maker.PersonID == g.PersonID || desk.PersonID == g.PersonID {
			return domain.Refusal("same-person-refused")
		}
		return s.People.VerifyGuardianPINFor(ctx, g.ID, pin, people.Purpose("finance."+d.Kind))
	}
	return domain.Refusal("guardian-not-linked")
}
func pinOutcome(err error) string {
	var incorrect *people.ErrPINIncorrect
	var locked *people.ErrPINLocked
	switch {
	case errors.As(err, &incorrect):
		return "incorrect"
	case errors.As(err, &locked):
		return "locked"
	case errors.Is(err, people.ErrPINNotSet):
		return "not_set"
	}
	return ""
}

// The PIN only reaches people. In particular, even its digest is excluded from the replay record.
func (s Debits) Decide(ctx context.Context, a domain.CashActor, c domain.DeskDecision, pin string) (domain.DebitRequest, bool, error) {
	row, replay, err := cashWrite(ctx, s.CashStore, a, c.Key, c, true, func(x *cashTx) (domain.DebitRequest, error) {
		d, err := x.pending(ctx, c.ID, c.Kind, c.Version)
		if err != nil {
			return d, err
		}
		if err = s.verify(ctx, x, d, c, pin); err != nil {
			return d, err
		}
		now := s.Repo.clock.Now()
		if err = d.Pending(c.Version, now); err != nil {
			return d, err
		}
		state := "declined"
		var journal *value.ID
		if c.Approve {
			state = "approved"
			id, err := x.postDebit(ctx, d)
			if err != nil {
				return d, err
			}
			journal = &id
			d.PostingDate = &x.day
		}
		d.Approval = &domain.Approval{GuardianID: c.Guardian, DeskStaffID: &a.Staff, Channel: "teller_pin", Decision: &state, DecidedAt: now}
		_, err = x.Exec(ctx, `INSERT INTO debit_approval(id,request_id,channel,decision,guardian_id,desk_staff_id,decided_at) VALUES($1,$2,'teller_pin',$3,$4,$5,$6)`, value.NewID(), d.ID, state, c.Guardian, a.Staff, now)
		if err != nil {
			return d, fmt.Errorf("record decision: %w", err)
		}
		err = x.finishDebit(ctx, &d, state, journal)
		return d, err
	})
	if outcome := pinOutcome(err); outcome != "" {
		failure := s.Repo.write(context.WithoutCancel(ctx), func(tx pgx.Tx) error {
			ctx := context.WithoutCancel(ctx)
			_, e := tx.Exec(ctx, `INSERT INTO pin_failure(id,request_id,guardian_id,desk_staff_id,outcome,at) VALUES($1,$2,$3,$4,$5,$6)`, value.NewID(), c.ID, c.Guardian, a.Staff, outcome, s.Repo.clock.Now())
			if e != nil {
				return fmt.Errorf("record desk failure: %w", e)
			}
			x := cashTx{Tx: tx, store: s.CashStore}
			return x.record(ctx, c.Kind, "pin_failure", c.ID, "", outcome)
		})
		if failure != nil {
			return row, false, failure
		}
	}
	if errors.Is(err, people.ErrNotImplemented) {
		err = domain.ErrUnavailable
	}
	return row, replay, err
}
func (x *cashTx) postDebit(ctx context.Context, d domain.DebitRequest) (value.ID, error) {
	var from value.ID
	var status string
	err := x.QueryRow(ctx, `SELECT status,ledger_account_id FROM savings_account WHERE id=$1 AND student_id=$2 FOR UPDATE`, d.AccountID, d.StudentID).Scan(&status, &from)
	if err != nil {
		return value.ID{}, fmt.Errorf("lock savings: %w", err)
	}
	if status != "active" {
		return value.ID{}, domain.Refusal("account-not-active")
	}
	var to value.ID
	if d.Kind == "deduction" {
		err = x.QueryRow(ctx, "SELECT payable_account_id FROM deduction_purpose WHERE id=$1 AND status='active' FOR SHARE", d.PurposeID).Scan(&to)
		if errors.Is(err, pgx.ErrNoRows) {
			return value.ID{}, domain.Refusal("purpose-inactive")
		}
		if err != nil {
			return value.ID{}, fmt.Errorf("lock purpose: %w", err)
		}
	} else {
		to = *d.PaidFromAccountID
	}
	return x.postOutflow(ctx, d.Kind, d.ID, from, to, d.Amount)
}
func (x *cashTx) postOutflow(ctx context.Context, kind string, ref, liability, other value.ID, n value.Rupiah) (value.ID, error) {
	id, err := x.book.Post(ctx, x.Tx, ledger.Journal{Source: ledger.Source("finance." + kind), SourceRef: ref, RecordedBy: x.actor.Staff, On: x.day, Postings: []ledger.Posting{{Account: liability, Amount: n}, {Account: other, Amount: -n}}})
	var short *ledger.InsufficientBalanceError
	if errors.As(err, &short) {
		if short.Account == liability {
			if kind == "purpose_payment" {
				return id, domain.Refusal("exceeds-payable")
			}
			return id, domain.Refusal("insufficient-balance")
		}
		return id, domain.Refusal("insufficient-cash")
	}
	return id, err
}
