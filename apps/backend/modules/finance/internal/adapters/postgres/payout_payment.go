package postgres

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

// PayPayout hands the whole balance of a due account to a guardian (FR-006). A refused PIN rolls the payment back and is
// recorded on its own.
func (s CashStore) PayPayout(ctx context.Context, a domain.CashActor, c domain.PayCommand, pin string) (domain.Payout, bool, error) {
	if err := s.enabled(ctx, payoutFlag); err != nil {
		return domain.Payout{}, false, err
	}
	out, replay, err := cashWrite(ctx, s, a, c.Key, c, true, func(x *cashTx) (domain.Payout, error) {
		account, err := LockAccount(ctx, x.Tx, c.Account)
		if errors.Is(err, domain.ErrAccountNotFound) {
			return domain.Payout{}, domain.ErrCashMissing
		}
		if err != nil {
			return domain.Payout{}, err
		}
		due, err := x.dueFor(ctx, account)
		if err != nil {
			return domain.Payout{}, err
		}
		if err = due.Blocked(); err != nil {
			return domain.Payout{}, err
		}
		if due.Balance != c.Amount {
			return domain.Payout{}, domain.ErrPayoutAmount
		}
		source, err := x.payingCash(ctx, c.PaidFrom)
		if err != nil {
			return domain.Payout{}, err
		}
		if err = x.confirmGuardian(ctx, account.StudentID, c.Guardian, pin, payoutFlag); err != nil {
			return domain.Payout{}, err
		}
		return x.handOver(ctx, account, due, c.Guardian, source)
	})
	if err != nil {
		if auditErr := s.payoutPINFailure(ctx, a, c, err); auditErr != nil {
			return domain.Payout{}, false, auditErr
		}
	}
	return out, replay, err
}

// dueFor finds why the locked account may be paid today. Only the pupil's own class is looked up.
func (x *cashTx) dueFor(ctx context.Context, a domain.Account) (domain.DuePayout, error) {
	if a.Status == "closed" {
		return domain.DuePayout{}, application.ErrAccountInactive
	}
	if x.store.Roster == nil {
		return domain.DuePayout{}, domain.ErrUnavailable
	}
	// Use only the rows we locked. Another batch may be approved while we wait for a cancellation.
	q := application.EveryPayout()
	rows, err := x.Query(ctx, payoutBatchFields+` AND b.status='open' AND b.pay_on<=$1 ORDER BY b.id DESC LIMIT $2 FOR SHARE OF b`, value.Today(x.store.Repo.clock), q.Limit)
	if err != nil {
		return domain.DuePayout{}, requestFailure("lock payouts", err)
	}
	batches, err := pgx.CollectRows(rows, scanPayoutBatch)
	if err != nil {
		return domain.DuePayout{}, requestFailure("lock payouts", err)
	}
	if err := payoutClasses(ctx, x.Tx, batches, q); err != nil {
		return domain.DuePayout{}, err
	}
	var m payoutMembers
	for _, b := range batches {
		class, classErr := x.store.Roster.ClassGroupOf(ctx, a.StudentID, b.PayOn)
		if errors.Is(classErr, roster.ErrNotFound) || errors.Is(classErr, roster.ErrNoCurrentSemester) {
			continue
		}
		if classErr != nil {
			return domain.DuePayout{}, requestFailure("payout class", classErr)
		}
		if slices.ContainsFunc(b.Classes, func(c domain.PayoutClass) bool { return c.Class == class }) {
			m.students, m.batches, m.classes = append(m.students, a.StudentID), append(m.batches, b.ID), append(m.classes, class)
		}
	}
	due, err := x.store.duePayouts(ctx, x.Tx, m, a.ID)
	if err != nil {
		return domain.DuePayout{}, err
	}
	if len(due) == 0 {
		return domain.DuePayout{}, domain.ErrPayoutNotDue
	}
	return due[0], nil
}

// payingCash accepts the safe from a treasurer and a teller's own cash from that teller.
func (x *cashTx) payingCash(ctx context.Context, id value.ID) (value.ID, error) {
	var source value.ID
	err := x.QueryRow(ctx, `SELECT id FROM ledger_account WHERE id=$1 AND kind='custody_cash' AND status='open'
 AND (($2 AND holder_kind='safe') OR (holder_kind='staff' AND holder_id=$3 AND $4)) FOR SHARE`, id, x.actor.Treasurer, x.actor.Staff, x.actor.Teller).Scan(&source)
	if errors.Is(err, pgx.ErrNoRows) {
		return source, application.ErrSource
	}
	return source, requestFailure("paying cash", err)
}

// confirmGuardian checks the verified link, then the PIN. People commits the attempt whatever happens here.
func (x *cashTx) confirmGuardian(ctx context.Context, student, guardian value.ID, pin, purpose string) error {
	if x.store.People == nil {
		return domain.ErrUnavailable
	}
	authority, _, _, err := x.store.People.GuardianAuthority(ctx, student, guardian, value.Today(x.store.Repo.clock))
	if errors.Is(err, people.ErrNotFound) || err == nil && authority == (value.ID{}) {
		return application.ErrGuardian
	}
	if err != nil {
		return err
	}
	return x.store.People.VerifyGuardianPINFor(ctx, guardian, pin, people.Purpose(purpose))
}

func (x *cashTx) handOver(ctx context.Context, account domain.Account, due domain.DuePayout, guardian, source value.ID) (domain.Payout, error) {
	p := domain.Payout{ID: value.NewID(), Account: account.ID, Student: account.StudentID, Batch: due.Batch, Class: due.Class, Reason: due.Reason, Amount: due.Balance,
		PaidFrom: source, PostingDate: x.day, Guardian: guardian, PaidBy: x.actor.Staff, PaidAt: x.store.Repo.clock.Now(), ClosedAccount: due.Left()}
	if x.store.Numbers == nil {
		return p, domain.ErrUnavailable
	}
	journal, err := x.spend(ctx, "finance.savings_payout", p.ID, account.LedgerAccountID, source, p.Amount)
	if err != nil {
		return p, err
	}
	p.ReceiptNumber, err = x.store.Numbers.NextNumber(ctx, x.Tx, "finance.receipt", x.day)
	if err != nil {
		return p, err
	}
	_, err = x.Exec(ctx, `INSERT INTO payout(id,batch_id,account_id,student_id,class_group_id,reason,amount,paid_from_account_id,posting_date,journal_id,receipt_number,guardian_id,paid_by,paid_at,closed_account)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)`,
		p.ID, p.Batch, p.Account, p.Student, p.Class, p.Reason, p.Amount, p.PaidFrom, p.PostingDate, journal, p.ReceiptNumber, p.Guardian, p.PaidBy, p.PaidAt, p.ClosedAccount)
	if err != nil {
		return p, requestFailure("payout", err)
	}
	if p.ClosedAccount {
		if err = x.store.Repo.closeEmpty(ctx, x.Tx, account, x.actor.Staff); err != nil {
			return p, err
		}
	}
	if err = x.record(ctx, "payout", "pay", p.ID, "", "paid", 1); err != nil {
		return p, err
	}
	return p, x.store.Repo.publish(ctx, x.Tx, domain.SavingsPaidOut, domain.SavingsPaidOutV1{SchemaVersion: 1, UnitID: x.unit, PayoutID: p.ID,
		AccountID: p.Account, StudentID: p.Student, Amount: p.Amount, PostingDate: p.PostingDate, Closed: p.ClosedAccount})
}

// pinOutcome names a refused PIN, or "" when the PIN was not the reason.
func pinOutcome(cause error) string {
	var locked *people.ErrPINLocked
	var wrong *people.ErrPINIncorrect
	switch {
	case errors.As(cause, &wrong):
		return "incorrect"
	case errors.As(cause, &locked), errors.Is(cause, people.ErrPINRateLimited):
		return "locked"
	case errors.Is(cause, people.ErrPINNotSet):
		return "not_set"
	}
	return ""
}

func (s CashStore) payoutPINFailure(ctx context.Context, a domain.CashActor, c domain.PayCommand, cause error) error {
	outcome := pinOutcome(cause)
	if outcome == "" {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	return s.Repo.write(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO payout_pin_failure(id,account_id,guardian_id,desk_staff_id,outcome,at) VALUES($1,$2,$3,$4,$5,$6)`, value.NewID(), c.Account, c.Guardian, a.Staff, outcome, s.Repo.clock.Now())
		if err != nil {
			return requestFailure("payout PIN failure", err)
		}
		x := cashTx{Tx: tx, store: s, actor: a}
		return x.record(ctx, "payout", "pin_failure", c.Account, "", outcome, 1)
	})
}
