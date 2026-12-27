package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// sweep runs work as the system in every unit the named database function lists. A unit that fails does not stop the
// others. Only the worker's login may list units.
func (r *SavingsRepository) sweep(ctx context.Context, units string, work func(ctx context.Context, unit value.ID) error) error {
	rows, err := r.pool.Query(ctx, "SELECT * FROM "+pgx.Identifier{units}.Sanitize()+"()")
	if err != nil {
		return fmt.Errorf("%s: %w", units, err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[value.ID])
	if err != nil {
		return fmt.Errorf("%s: %w", units, err)
	}
	ctx = tenancy.WithActor(ctx, tenancy.Actor{Kind: tenancy.ActorSystem, Subject: event.RelaySubject})
	var failures []error
	for _, unit := range ids {
		if err := work(tenancy.With(ctx, tenancy.Scope{Subject: event.RelaySubject, Unit: unit, Write: true}), unit); err != nil {
			failures = append(failures, fmt.Errorf("unit %s: %w", unit, err))
		}
	}
	return errors.Join(failures...)
}
