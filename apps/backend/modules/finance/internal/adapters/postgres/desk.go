package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/setting"
)

func (x *cashTx) withdrawalTerms(ctx context.Context, amount value.Rupiah) error {
	enabled := true
	limit := setting.AmountLimit{NoLimit: true}
	if x.store.Settings != nil {
		for key, dst := range map[string]any{"finance.withdrawals_enabled": &enabled, "finance.withdrawal_max_amount": &limit} {
			if err := x.store.Settings.Policy(ctx, key, x.day, dst); err != nil && !errors.Is(err, setting.ErrNotImplemented) {
				return err
			}
		}
	}
	if !enabled {
		return application.ErrWithdrawalOff
	}
	if amount < 1 || amount > 100000000 || !limit.NoLimit && amount > limit.Amount {
		return application.ErrWithdrawalLimit
	}
	return nil
}

func (s CashStore) Withdraw(ctx context.Context, a domain.CashActor, c application.WithdrawCommand) (application.Deduction, bool, error) {
	if err := s.enabled(ctx, "finance.withdrawal"); err != nil {
		return application.Deduction{}, false, err
	}
	return cashWrite(ctx, s, a, c.Key, c, true, func(x *cashTx) (application.Deduction, error) {
		var d application.Deduction
		if err := x.withdrawalTerms(ctx, c.Amount); err != nil {
			return d, err
		}
		var student value.ID
		err := x.QueryRow(ctx, "SELECT student_id FROM savings_account WHERE id=$1 AND status='active' FOR SHARE", c.AccountID).Scan(&student)
		if errors.Is(err, pgx.ErrNoRows) {
			return d, application.ErrAccountInactive
		}
		if err != nil {
			return d, requestFailure("withdrawal account", err)
		}
		var class *value.ID
		if s.Roster != nil {
			group, e := s.Roster.ClassGroupOf(ctx, student, x.day)
			if e != nil {
				return d, e
			}
			class = &group
		}
		var source value.ID
		err = x.QueryRow(ctx, `SELECT id FROM ledger_account WHERE id=$1 AND kind='custody_cash' AND status='open'
 AND (($2 AND holder_kind='safe') OR (holder_kind='staff' AND holder_id=$3 AND $4)) FOR SHARE`, c.PaidFromAccountID, a.Treasurer, a.Staff, a.Teller).Scan(&source)
		if errors.Is(err, pgx.ErrNoRows) {
			return d, application.ErrSource
		}
		if err != nil {
			return d, requestFailure("withdrawal source", err)
		}
		now := s.Repo.clock.Now()
		expiry := x.day.AddDays(1).MidnightUTC().Add(-7 * time.Hour)
		if !now.Before(expiry) {
			return d, application.ErrRequestExpired
		}
		d = application.Deduction{ID: value.NewID(), AccountID: c.AccountID, StudentID: student, PaidFromAccountID: source, Note: c.Note, Amount: c.Amount, Status: "pending_approval", RequestedBy: a.Staff, RequestedAt: now, ExpiresAt: expiry, Version: 1}
		_, err = x.Exec(ctx, `INSERT INTO debit_request(id,kind,account_id,student_id,paid_from_account_id,amount,status,requested_by,requested_at,expires_at,note,class_group_id)
 VALUES($1,'withdrawal',$2,$3,$4,$5,'pending_approval',$6,$7,$8,$9,$10)`, d.ID, c.AccountID, student, source, c.Amount, a.Staff, now, expiry, c.Note, class)
		if err != nil {
			return d, requestFailure("withdrawal", err)
		}
		err = s.Repo.publish(ctx, x.Tx, domain.WithdrawalRequested, domain.WithdrawalRequestedV1{SchemaVersion: 1, UnitID: x.unit, RequestID: d.ID, RequestedBy: a.Staff, AccountID: c.AccountID, Amount: c.Amount})
		if err != nil {
			return d, err
		}
		return d, x.record(ctx, "withdrawal", "create", d.ID, "", d.Status, 1)
	})
}

func (s CashStore) DecideDebit(ctx context.Context, a domain.CashActor, c application.DeskCommand, pin string) (application.Deduction, bool, error) {
	if c.Kind != debitKind(c.Kind) || c.Action != "approve" && c.Action != "decline" {
		return application.Deduction{}, false, domain.ErrInvalidStatus
	}
	if err := s.enabled(ctx, "finance."+c.Kind); err != nil {
		return application.Deduction{}, false, err
	}
	out, replay, err := cashWrite(ctx, s, a, c.Key, c, true, func(x *cashTx) (application.Deduction, error) {
		d, err := readDebit(x.QueryRow(ctx, debitSelect(c.Kind)+" AND d.id=$1 FOR UPDATE OF d", c.ID))
		if err != nil {
			return d, err
		}
		if err = validateDeskRequest(d, c, a, s.Repo.clock.Now()); err != nil {
			return d, err
		}
		if s.People == nil {
			return d, domain.ErrUnavailable
		}
		authority, _, _, err := s.People.GuardianAuthority(ctx, d.StudentID, c.GuardianID, value.Today(s.Repo.clock))
		if errors.Is(err, people.ErrNotFound) || err == nil && authority == (value.ID{}) {
			return d, application.ErrGuardian
		}
		if err != nil {
			return d, err
		}
		if err = s.People.VerifyGuardianPINFor(ctx, c.GuardianID, pin, people.Purpose("finance."+c.Kind)); err != nil {
			return d, err
		}
		return x.commitDecision(ctx, c, d)
	})
	if err != nil {
		if auditErr := s.pinFailure(ctx, a, c, err); auditErr != nil {
			return application.Deduction{}, false, auditErr
		}
	}
	return out, replay, err
}

// The failed decision has rolled back. Never include credentials in this independent audit.
func (s CashStore) pinFailure(ctx context.Context, a domain.CashActor, c application.DeskCommand, cause error) error {
	var outcome string
	var locked *people.ErrPINLocked
	var wrong *people.ErrPINIncorrect
	switch {
	case errors.As(cause, &wrong):
		outcome = "incorrect"
	case errors.As(cause, &locked), errors.Is(cause, people.ErrPINRateLimited):
		outcome = "locked"
	case errors.Is(cause, people.ErrPINNotSet):
		outcome = "not_set"
	default:
		return nil
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	return s.Repo.write(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO pin_failure(id,request_id,guardian_id,desk_staff_id,outcome,at) VALUES($1,$2,$3,$4,$5,$6)`, value.NewID(), c.ID, c.GuardianID, a.Staff, outcome, s.Repo.clock.Now())
		if err != nil {
			return requestFailure("PIN failure", err)
		}
		x := cashTx{Tx: tx, store: s, actor: a}
		return x.record(ctx, c.Kind, "pin_failure", c.ID, "", outcome, 1)
	})
}

func (x *cashTx) commitDecision(ctx context.Context, c application.DeskCommand, d application.Deduction) (application.Deduction, error) {
	var journal *value.ID
	d.Status = "declined"
	if c.Action == "approve" {
		id, err := x.postDebit(ctx, c.Kind, d)
		if err != nil {
			return d, err
		}
		journal = &id
		if x.store.Numbers == nil {
			return d, domain.ErrUnavailable
		}
		d.ReceiptNumber, err = x.store.Numbers.NextNumber(ctx, x.Tx, "finance.receipt", x.day)
		if err != nil {
			return d, err
		}
		d.PostingDate = &x.day
		d.Status = "approved"
	}
	now := x.store.Repo.clock.Now()
	if !now.Before(d.ExpiresAt) {
		return d, application.ErrRequestExpired
	}
	d.Version++
	d.Approval = &application.Approval{Channel: "teller_pin", Decision: &d.Status, GuardianID: c.GuardianID, DeskStaffID: &x.actor.Staff, DecidedAt: now}
	_, err := x.Exec(ctx, `INSERT INTO debit_approval(id,request_id,channel,decision,guardian_id,desk_staff_id,decided_at,receipt_number)
 VALUES($1,$2,'teller_pin',$3,$4,$5,$6,nullif($7,''))`, value.NewID(), c.ID, d.Status, c.GuardianID, x.actor.Staff, now, d.ReceiptNumber)
	if err != nil {
		return d, requestFailure("approval", err)
	}
	_, err = x.Exec(ctx, "UPDATE debit_request SET status=$2,journal_id=$3,posting_date=$4,decided_at=$5,version=version+1 WHERE id=$1", c.ID, d.Status, journal, d.PostingDate, now)
	if err != nil {
		return d, requestFailure("decision", err)
	}
	if err = x.record(ctx, c.Kind, c.Action, d.ID, "pending_approval", d.Status, d.Version); err != nil {
		return d, err
	}
	payload := domain.DebitDecidedV1{SchemaVersion: 1, UnitID: x.unit, RequestedBy: d.RequestedBy, RequestID: d.ID, Kind: c.Kind, AccountID: d.AccountID, StudentID: d.StudentID, Amount: d.Amount, Status: d.Status, Channel: &d.Approval.Channel, GuardianID: &c.GuardianID, PostingDate: d.PostingDate}
	name := domain.WithdrawalPaid
	if c.Kind == "deduction" {
		payload.PurposeID = &d.PurposeID
		name = domain.DeductionApproved
		if d.Status == "declined" {
			name = domain.DeductionDeclined
		}
	} else if d.Status == "declined" {
		return d, nil
	}
	return d, x.store.Repo.publish(ctx, x.Tx, name, payload)
}

func (x *cashTx) postDebit(ctx context.Context, kind string, d application.Deduction) (value.ID, error) {
	var student value.ID
	err := x.QueryRow(ctx, "SELECT ledger_account_id FROM savings_account WHERE id=$1 AND status='active' FOR UPDATE", d.AccountID).Scan(&student)
	if errors.Is(err, pgx.ErrNoRows) {
		return student, application.ErrAccountInactive
	}
	if err != nil {
		return student, requestFailure("debit account", err)
	}
	target := d.PaidFromAccountID
	if kind == "deduction" {
		if _, _, err = x.deductionTerms(ctx, application.BatchCommand{PurposeID: d.PurposeID, Amount: d.Amount}); err != nil {
			return student, err
		}
		err = x.QueryRow(ctx, "SELECT payable_account_id FROM deduction_purpose WHERE id=$1", d.PurposeID).Scan(&target)
		if err != nil {
			return student, requestFailure("payable", err)
		}
	} else if err = x.withdrawalTerms(ctx, d.Amount); err != nil {
		return student, err
	}
	return x.spend(ctx, ledger.Source("finance."+kind), d.ID, student, target, d.Amount)
}

func (x *cashTx) spend(ctx context.Context, source ledger.Source, id, liability, asset value.ID, amount value.Rupiah) (value.ID, error) {
	j, err := x.book.Post(ctx, x.Tx, ledger.Journal{Source: source, SourceRef: id, RecordedBy: x.actor.Staff, On: x.day, Postings: []ledger.Posting{{Account: liability, Amount: amount}, {Account: asset, Amount: -amount}}})
	var short *ledger.InsufficientBalanceError
	if errors.As(err, &short) {
		if short.Account != liability {
			return j, application.ErrSafeBalance
		}
		if source == "finance.payout" {
			return j, application.ErrPayable
		}
		return j, application.ErrStudentBalance
	}
	return j, err
}

func validateDeskRequest(d application.Deduction, c application.DeskCommand, a domain.CashActor, now time.Time) error {
	if d.Status == "expired" || d.Status == "pending_approval" && !now.Before(d.ExpiresAt) {
		return application.ErrRequestExpired
	}
	if d.Status != "pending_approval" {
		return application.ErrRequestClosed
	}
	if d.Version != c.Version {
		return domain.ErrStaleVersion
	}
	if d.RequestedBy == a.Staff {
		return application.ErrMaker
	}
	return nil
}
