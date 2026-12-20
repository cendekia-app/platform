package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

func (r *SavingsRepository) write(ctx context.Context, fn func(pgx.Tx) error) error {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		return fn(tx)
	})
	if err != nil {
		return fmt.Errorf("savings transaction: %w", err)
	}
	return nil
}

// read runs fn in a read-only transaction scoped to the caller's unit.
func (r *SavingsRepository) read(ctx context.Context, fn func(pgx.Tx) error) error {
	err := pgx.BeginTxFunc(ctx, r.pool, pgx.TxOptions{AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		return fn(tx)
	})
	if err != nil {
		return fmt.Errorf("savings read: %w", err)
	}
	return nil
}

func (r *SavingsRepository) publish(ctx context.Context, tx pgx.Tx, name string, payload any) error {
	scope, _ := tenancy.From(ctx)
	e, err := event.New(name, scope.Unit, r.clock.Now(), payload)
	if err != nil {
		return err
	}
	return event.Publish(ctx, tx, "finance", e)
}

const currentAccountUnit = "a.unit_id = (SELECT tenancy.current_unit())"

// db.ScopeTx sets only readable_units for a read-only unit. The kernel
// supplies exactly that one ID when Scope.Unit is set.
func accountReadUnit(ctx context.Context) string {
	scope, _ := tenancy.From(ctx)
	if scope.Unit != (value.ID{}) && !scope.Write {
		return "a.unit_id = (SELECT (tenancy.readable_units())[1])"
	}
	return currentAccountUnit
}

const linkedAccount = `SELECT a.id,a.student_id,a.ledger_account_id,a.status,a.version,a.opened_on,a.closed_on,a.frozen_reason,l.balance
 FROM savings_account a JOIN ledger_account l ON (l.unit_id,l.id)=(a.unit_id,a.ledger_account_id)
 WHERE `

func scanAccount(row pgx.Row, a *domain.Account) error {
	err := row.Scan(&a.ID, &a.StudentID, &a.LedgerAccountID, &a.Status, &a.Version, &a.OpenedOn, &a.ClosedOn, &a.FrozenReason, &a.Balance)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrAccountNotFound
	}
	if err != nil {
		return fmt.Errorf("scan savings account: %w", err)
	}
	a.Linked = true
	return nil
}

// AccountOf returns the linked account of a student in this unit.
func (r *SavingsRepository) AccountOf(ctx context.Context, student value.ID) (domain.Account, error) {
	var a domain.Account
	err := db.InTenantBatch(ctx, r.pool, func(b *pgx.Batch) {
		b.Queue(linkedAccount+accountReadUnit(ctx)+" AND a.student_id=$1", student).QueryRow(func(row pgx.Row) error { return scanAccount(row, &a) })
	})
	return a, err
}

// LockAccount keeps status stable until the deposit transaction commits.
func LockAccount(ctx context.Context, tx pgx.Tx, id value.ID) (domain.Account, error) {
	var a domain.Account
	err := scanAccount(tx.QueryRow(ctx, linkedAccount+currentAccountUnit+" AND a.id=$1 FOR UPDATE OF a", id), &a)
	return a, err
}

// Open atomically creates the savings account, ledger link and event.
func (r *SavingsRepository) Open(ctx context.Context, student value.ID, on value.Date, key string) (domain.Account, error) {
	var a domain.Account
	err := r.write(ctx, func(tx pgx.Tx) error {
		var err error
		a, err = r.open(ctx, tx, student, on, key)
		return err
	})
	return a, err
}

func (r *SavingsRepository) open(ctx context.Context, tx pgx.Tx, student value.ID, on value.Date, key string) (domain.Account, error) {
	if err := r.RequireClearance(ctx, tx, value.Today(r.clock)); err != nil {
		return domain.Account{}, err
	}
	book := r.book()
	id, err := book.EnsureAccount(ctx, tx, ledger.AccountSpec{Kind: ledger.KindStudentSavings, Holder: ledger.HolderStudent, HolderID: student})
	if err != nil {
		return domain.Account{}, err
	}
	a := domain.Account{ID: value.NewID(), StudentID: student, LedgerAccountID: id, Linked: true, OpenedOn: on, Status: "active", Version: 1}
	tag, err := tx.Exec(ctx, `INSERT INTO savings_account(id,student_id,ledger_account_id,opened_on,open_key)
 VALUES($1,$2,$3,$4,NULLIF($5,'')) ON CONFLICT DO NOTHING`, a.ID, student, id, on, key)
	if err != nil {
		return domain.Account{}, fmt.Errorf("open account: %w", err)
	}
	if tag.RowsAffected() == 0 {
		if key == "" {
			return domain.Account{}, domain.ErrAccountExists
		}
		err = scanAccount(tx.QueryRow(ctx, linkedAccount+currentAccountUnit+" AND a.open_key=$1", key), &a)
		if errors.Is(err, domain.ErrAccountNotFound) {
			return domain.Account{}, domain.ErrAccountExists
		}
		if err == nil && a.StudentID != student {
			return domain.Account{}, domain.ErrIdempotencyKeyReused
		}
		return a, err
	}
	scope, _ := tenancy.From(ctx)
	return a, r.publish(ctx, tx, domain.SavingsAccountOpened, domain.SavingsAccountOpenedV1{SchemaVersion: 1, AccountID: a.ID, StudentID: student, UnitID: scope.Unit, OpenedOn: on})
}

// Enrolled consumes a roster event once in its unit.
func (r *SavingsRepository) Enrolled(ctx context.Context, e event.Event) error {
	var change roster.EnrolmentChangedV1
	if err := json.Unmarshal(e.Payload, &change); err != nil {
		return fmt.Errorf("decode enrolment: %w", err)
	}
	scope, ok := tenancy.From(ctx)
	if !ok || !scope.Write || scope.Unit != e.UnitID || change.UnitID != scope.Unit || change.StudentID == (value.ID{}) || change.EffectiveOn.IsZero() {
		return tenancy.ErrForbidden
	}
	switch change.Change {
	case "enrolled", "moved", "reopened":
	default:
		return nil
	}
	return event.Once(ctx, r.pool, "finance.open_savings", e, func(ctx context.Context, tx pgx.Tx) error {
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT FROM savings_account
 WHERE unit_id = (SELECT tenancy.current_unit()) AND student_id = $1)`, change.StudentID).Scan(&exists); err != nil {
			return fmt.Errorf("check enrolled student account: %w", err)
		}
		if exists {
			return nil
		}
		// A concurrent legacy insert can still win. Roll back the ledger
		// creation to a savepoint while keeping the inbox acknowledgement.
		err := pgx.BeginFunc(ctx, tx, func(sp pgx.Tx) error {
			_, err := r.open(ctx, sp, change.StudentID, change.EffectiveOn, "")
			return err
		})
		if err != nil && !errors.Is(err, domain.ErrAccountExists) {
			return fmt.Errorf("open enrolled student account: %w", err)
		}
		return nil
	})
}

// PendingCheck runs under the account lock shared with deposit writers.
type PendingCheck func(context.Context, pgx.Tx, value.ID) (bool, error)

// The deposit module ships after the lifecycle migration. Until its table
// exists there are no pending lines. Query errors must still prevent closure.
func hasPendingLines(ctx context.Context, tx pgx.Tx, account value.ID) (bool, error) {
	var present bool
	if err := tx.QueryRow(ctx, `SELECT to_regclass('finance.effective_deposit_line') IS NOT NULL`).Scan(&present); err != nil {
		return false, fmt.Errorf("locate deposit lines: %w", err)
	}
	if !present {
		return false, nil
	}
	var pending bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT FROM finance.effective_deposit_line WHERE account_id=$1 AND status='pending')`, account).Scan(&pending)
	if err != nil {
		return false, fmt.Errorf("check pending deposits: %w", err)
	}
	return pending, nil
}

// ChangeStatus serializes a transition with deposits, ledger closure and card blocking.
func (r *SavingsRepository) ChangeStatus(ctx context.Context, c domain.ChangeStatus) (domain.Account, error) {
	var a domain.Account
	err := r.write(ctx, func(tx pgx.Tx) error {
		var err error
		a, err = LockAccount(ctx, tx, c.AccountID)
		if err != nil {
			return err
		}
		if err = a.ValidateChange(c); err != nil {
			return err
		}
		if c.To == "closed" {
			check := r.Pending
			if check == nil {
				check = hasPendingLines
			}
			exists, err := check(ctx, tx, a.ID)
			if err != nil {
				return err
			}
			if exists {
				return domain.ErrPendingDeposit
			}
			if err = ledger.NewBook(r.pool, r.clock).CloseAccount(ctx, tx, a.LedgerAccountID); errors.Is(err, ledger.ErrBalanceNotZero) {
				return domain.ErrAccountNotEmpty
			} else if err != nil {
				return err
			}
			if _, err = tx.Exec(ctx, `UPDATE savings_card SET status='blocked',blocked_at=$2,blocked_reason='account_closed',version=version+1 WHERE account_id=$1 AND status='active'`, a.ID, r.clock.Now()); err != nil {
				return fmt.Errorf("block savings card: %w", err)
			}
		}
		from := a.Status
		err = tx.QueryRow(ctx, `UPDATE savings_account SET status=$2,version=version+1,
 frozen_reason=CASE WHEN $2='frozen' THEN $3::text END,closed_on=CASE WHEN $2='closed' THEN $4::date END
 WHERE id=$1 RETURNING status,version,frozen_reason,closed_on`, a.ID, c.To, c.Reason, c.On).Scan(&a.Status, &a.Version, &a.FrozenReason, &a.ClosedOn)
		if err != nil {
			return fmt.Errorf("change savings status: %w", err)
		}
		scope, _ := tenancy.From(ctx)
		return r.publish(ctx, tx, domain.SavingsAccountStatusChanged, domain.SavingsAccountStatusChangedV1{SchemaVersion: 1, AccountID: a.ID, UnitID: scope.Unit, From: from, To: c.To, ChangedBy: c.Actor})
	})
	return a, err
}
