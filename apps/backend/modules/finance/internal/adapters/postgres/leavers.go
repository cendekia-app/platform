package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

// Leavers keeps the savings of pupils who leave until they are handed back (0029 FR-004, FR-005). It listens to people,
// so it also runs while the finance entitlement has lapsed.
type Leavers struct {
	Repo   *SavingsRepository
	Roster interface {
		ClassGroupOf(context.Context, value.ID, value.Date) (value.ID, error)
	}
}

type leaving struct {
	student, entry value.ID
	reason         string
	on             value.Date
}

func ownEvent(ctx context.Context, e event.Event, unit, student value.ID) error {
	scope, ok := tenancy.From(ctx)
	if !ok || !scope.Write || scope.Unit != e.UnitID || unit != scope.Unit || student == (value.ID{}) {
		return tenancy.ErrForbidden
	}
	return nil
}

// StatusChanged handles graduation, withdrawal and the reversal of any leaving entry.
func (l Leavers) StatusChanged(ctx context.Context, e event.Event) error {
	var c people.StudentStatusChangedV1
	if err := json.Unmarshal(e.Payload, &c); err != nil {
		return fmt.Errorf("decode student status: %w", err)
	}
	if err := ownEvent(ctx, e, c.UnitID, c.StudentID); err != nil {
		return err
	}
	switch c.Event {
	case "reinstated":
		if c.ReversesEntryID == nil {
			return nil
		}
		return event.Once(ctx, l.Repo.pool, "finance.savings_leaver", e, func(ctx context.Context, tx pgx.Tx) error {
			return l.Repo.returned(ctx, tx, c.StudentID, *c.ReversesEntryID)
		})
	case domain.LeftGraduated, domain.LeftWithdrawn:
		return l.left(ctx, e, leaving{student: c.StudentID, entry: c.StatusEntryID, reason: c.Event, on: c.EffectiveOn})
	}
	return nil
}

// Transferred handles a pupil moving to another school.
func (l Leavers) Transferred(ctx context.Context, e event.Event) error {
	var c people.StudentTransferredV1
	if err := json.Unmarshal(e.Payload, &c); err != nil {
		return fmt.Errorf("decode student transfer: %w", err)
	}
	if err := ownEvent(ctx, e, c.UnitID, c.StudentID); err != nil {
		return err
	}
	if c.Direction != "out" {
		return nil
	}
	return l.left(ctx, e, leaving{student: c.StudentID, entry: c.StatusEntryID, reason: domain.LeftTransferred, on: c.EffectiveOn})
}

func (l Leavers) left(ctx context.Context, e event.Event, who leaving) error {
	class, err := l.lastClass(ctx, who)
	if err != nil {
		return err
	}
	return event.Once(ctx, l.Repo.pool, "finance.savings_leaver", e, func(ctx context.Context, tx pgx.Tx) error {
		return l.Repo.departed(ctx, tx, who, class)
	})
}

// lastClass is the class on the leaving day, or on the day before when the placement already ended.
func (l Leavers) lastClass(ctx context.Context, who leaving) (*value.ID, error) {
	if l.Roster == nil {
		return nil, nil //nolint:nilnil // A pupil may leave without ever having had a class.
	}
	for _, on := range []value.Date{who.on, who.on.AddDays(-1)} {
		class, err := l.Roster.ClassGroupOf(ctx, who.student, on)
		if err == nil {
			return &class, nil
		}
		if !errors.Is(err, roster.ErrNotFound) && !errors.Is(err, roster.ErrNoCurrentSemester) {
			return nil, fmt.Errorf("class of a leaving student: %w", err)
		}
	}
	return nil, nil //nolint:nilnil // See above.
}

// A reversal may arrive before its departure. Take the lock before reading either
// record so a concurrent delivery sees the first delivery's committed changes.
func lockLeaver(ctx context.Context, tx pgx.Tx, student value.ID) error {
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended(tenancy.current_unit()::text || $1,0))`, "savings_leaver/"+student.String()); err != nil {
		return fmt.Errorf("lock savings departure: %w", err)
	}
	return nil
}

func (r *SavingsRepository) departed(ctx context.Context, tx pgx.Tx, who leaving, class *value.ID) error {
	if err := lockLeaver(ctx, tx, who.student); err != nil {
		return err
	}
	var a domain.Account
	err := scanAccount(tx.QueryRow(ctx, linkedAccount+currentAccountUnit+` AND a.student_id=$1
 AND NOT EXISTS (SELECT FROM savings_reinstatement r WHERE r.unit_id=a.unit_id AND r.student_id=a.student_id AND r.entry_id=$2)
 FOR UPDATE OF a`, who.student, who.entry), &a)
	if errors.Is(err, domain.ErrAccountNotFound) || err == nil && a.Status == "closed" {
		return nil
	}
	if err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `UPDATE savings_account SET left_on=$2,left_entry_id=$3,left_reason=$4,left_class_id=$5,left_at=$6 WHERE id=$1`,
		a.ID, who.on, who.entry, who.reason, class, r.clock.Now()); err != nil {
		return fmt.Errorf("record leaving student: %w", err)
	}
	if who.on.After(value.Today(r.clock)) {
		return nil // SweepLeavers closes it on the day.
	}
	return r.closeLeft(ctx, tx, a)
}

// SweepLeavers closes the empty accounts of pupils whose leaving day has come (0029 FR-004).
func (r *SavingsRepository) SweepLeavers(ctx context.Context) error {
	return r.sweep(ctx, "report_sweep_units", func(ctx context.Context, _ value.ID) error {
		return r.write(ctx, func(tx pgx.Tx) error {
			rows, err := tx.Query(ctx, linkedAccount+currentAccountUnit+" AND a.left_on<=$1 AND a.status<>'closed' AND l.balance=0 ORDER BY a.id FOR UPDATE OF a", value.Today(r.clock))
			if err != nil {
				return fmt.Errorf("find leavers: %w", err)
			}
			accounts, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Account, error) {
				var a domain.Account
				err := scanAccount(row, &a)
				return a, err
			})
			if err != nil {
				return fmt.Errorf("read leavers: %w", err)
			}
			for _, a := range accounts {
				if err := r.closeLeft(ctx, tx, a); err != nil {
					return err
				}
			}
			return nil
		})
	})
}

// closeLeft closes the account of a pupil who left, once nothing is in it and nothing waits.
func (r *SavingsRepository) closeLeft(ctx context.Context, tx pgx.Tx, a domain.Account) error {
	if a.Balance != 0 {
		return nil
	}
	var waiting bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT FROM debit_request WHERE account_id=$1 AND status='pending_approval' AND expires_at>$2)
 OR EXISTS (SELECT FROM effective_deposit_line WHERE account_id=$1 AND status='pending')`, a.ID, r.clock.Now()).Scan(&waiting); err != nil {
		return fmt.Errorf("check open savings requests: %w", err)
	}
	if waiting {
		return nil
	}
	return r.closeEmpty(ctx, tx, a, value.ID{})
}

// closeEmpty closes an account whose money is gone, with its ledger account and card. A zero actor is the system.
func (r *SavingsRepository) closeEmpty(ctx context.Context, tx pgx.Tx, a domain.Account, actor value.ID) error {
	if err := r.closeLedger(ctx, tx, a); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE savings_account SET status='closed',version=version+1,frozen_reason=NULL,closed_on=$2 WHERE id=$1`, a.ID, value.Today(r.clock)); err != nil {
		return fmt.Errorf("close savings account: %w", err)
	}
	return r.statusChanged(ctx, tx, a, "closed", actor)
}

// closeLedger closes the ledger account and blocks the active card.
func (r *SavingsRepository) closeLedger(ctx context.Context, tx pgx.Tx, a domain.Account) error {
	err := r.book().CloseAccount(ctx, tx, a.LedgerAccountID)
	if errors.Is(err, ledger.ErrBalanceNotZero) {
		return domain.ErrAccountNotEmpty
	}
	if err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `UPDATE savings_card SET status='blocked',blocked_at=$2,blocked_reason='account_closed',version=version+1 WHERE account_id=$1 AND status='active'`, a.ID, r.clock.Now()); err != nil {
		return fmt.Errorf("block savings card: %w", err)
	}
	return nil
}

func (r *SavingsRepository) statusChanged(ctx context.Context, tx pgx.Tx, a domain.Account, to string, actor value.ID) error {
	scope, _ := tenancy.From(ctx)
	return r.publish(ctx, tx, domain.SavingsAccountStatusChanged, domain.SavingsAccountStatusChangedV1{SchemaVersion: 1, AccountID: a.ID, UnitID: scope.Unit, From: a.Status, To: to, ChangedBy: actor})
}

// returned takes a pupil whose leaving entry was reversed off the list. Their account opens again when that leaving
// closed it; the blocked card stays blocked and a new one is issued at the desk.
func (r *SavingsRepository) returned(ctx context.Context, tx pgx.Tx, student, entry value.ID) error {
	if err := lockLeaver(ctx, tx, student); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO savings_reinstatement (student_id,entry_id) VALUES ($1,$2) ON CONFLICT DO NOTHING`, student, entry); err != nil {
		return fmt.Errorf("remember reversed savings departure: %w", err)
	}
	var a domain.Account
	err := scanAccount(tx.QueryRow(ctx, linkedAccount+currentAccountUnit+" AND a.student_id=$1 AND a.left_entry_id=$2 FOR UPDATE OF a", student, entry), &a)
	if errors.Is(err, domain.ErrAccountNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `UPDATE savings_account SET left_on=NULL,left_entry_id=NULL,left_reason=NULL,left_class_id=NULL,left_at=NULL WHERE id=$1`, a.ID); err != nil {
		return fmt.Errorf("keep returning student: %w", err)
	}
	if a.Status != "closed" {
		return nil
	}
	if err = r.book().ReopenAccount(ctx, tx, a.LedgerAccountID); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `UPDATE savings_account SET status='active',version=version+1,closed_on=NULL WHERE id=$1`, a.ID); err != nil {
		return fmt.Errorf("reopen savings account: %w", err)
	}
	return r.statusChanged(ctx, tx, a, "active", value.ID{})
}
