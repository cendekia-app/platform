package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

// FeeReminders decides which units are reminded and who hears of it.
type FeeReminders struct {
	Entitlement entitlement.Service
	Enabled     func(ctx context.Context, unit value.ID) (bool, error)
	Treasurers  func(ctx context.Context) ([]value.ID, error)
}

// SweepFeeReminders tells each unit's treasurers once a day how many bills
// became overdue since they were last told. It skips a unit whose fees are off
// or whose subscription lapsed.
func (r *SavingsRepository) SweepFeeReminders(ctx context.Context, rules FeeReminders) error {
	rows, err := r.pool.Query(ctx, "SELECT * FROM report_sweep_units()")
	if err != nil {
		return fmt.Errorf("fee reminder units: %w", err)
	}
	units, err := pgx.CollectRows(rows, pgx.RowTo[value.ID])
	if err != nil {
		return fmt.Errorf("fee reminder units: %w", err)
	}
	ctx = tenancy.WithActor(ctx, tenancy.Actor{Kind: tenancy.ActorSystem, Subject: event.RelaySubject})
	var failures []error
	for _, unit := range units {
		scoped := tenancy.With(ctx, tenancy.Scope{Subject: event.RelaySubject, Unit: unit, Write: true})
		if err := r.remindUnit(scoped, unit, rules); err != nil {
			failures = append(failures, fmt.Errorf("unit %s: %w", unit, err))
		}
	}
	return errors.Join(failures...)
}

func (r *SavingsRepository) remindUnit(ctx context.Context, unit value.ID, rules FeeReminders) error {
	on, err := rules.Enabled(ctx, unit)
	if err != nil || !on {
		return err
	}
	err = rules.Entitlement.Check(ctx, "finance", true)
	if errors.Is(err, entitlement.ErrModuleNotActive) || errors.Is(err, entitlement.ErrModuleReadOnly) {
		return nil
	}
	if err != nil {
		return err
	}
	staff, err := rules.Treasurers(ctx)
	if err != nil {
		return err
	}
	fees := &FeeRepository{SavingsRepository: r}
	for _, id := range staff {
		if err := fees.RemindOn(ctx, id, value.Today(r.clock)); err != nil {
			return err
		}
	}
	return nil
}

// RemindOn claims the recipient's day and publishes the count in one
// transaction, so a failure leaves nothing claimed and the next sweep retries.
func (r *FeeRepository) RemindOn(ctx context.Context, staff value.ID, day value.Date) error {
	if staff == (value.ID{}) {
		return a.FeeDependency
	}
	return r.write(ctx, func(tx pgx.Tx) error {
		var n int32
		if e := tx.QueryRow(ctx, `SELECT count(*)::int FROM fee_invoice i JOIN fee_invoice_balance b ON b.invoice_id=i.id
 WHERE b.balance>0 AND i.due_on<$1 AND i.due_on>=coalesce((SELECT max(school_day) FROM fee_reminder WHERE recipient_staff_id=$2),'-infinity'::date)`, day, staff).Scan(&n); e != nil {
			return feeStorageError("remind on", e)
		}
		if n == 0 {
			return nil
		}
		tag, e := tx.Exec(ctx, "INSERT INTO fee_reminder(id,school_day,recipient_staff_id,invoice_count) VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING", value.NewID(), day, staff, n)
		if e != nil || tag.RowsAffected() == 0 {
			return feeStorageError("remind on", e)
		}
		scope, _ := tenancy.From(ctx)
		return r.publish(ctx, tx, domain.FeesOverdue, domain.FeesOverdueV1{UnitID: scope.Unit, HolderStaffID: staff, SchoolDay: day, InvoiceCount: n})
	})
}
