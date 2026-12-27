package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/org/internal/domain"
)

// Directory reads organisation data under the request scope.
type Directory struct {
	pool  *pgxpool.Pool
	Clock value.Clock
	// Console reads units for console callers; the app role sees none without a unit.
	Console db.ConsolePool
}

// NewDirectory binds the directory to the org pool.
func NewDirectory(pool *pgxpool.Pool, clock value.Clock) *Directory {
	return &Directory{pool: pool, Clock: clock}
}

// ConsolePool is the login console callers read and write with.
func (d *Directory) ConsolePool() *pgxpool.Pool { return d.Console.Or(d.pool) }

// Bindings identifies the stored foundation of each readable unit.
func (d *Directory) Bindings(ctx context.Context) (map[value.ID]value.ID, error) {
	out := map[value.ID]value.ID{}
	err := db.InTenantBatch(ctx, d.pool, func(b *pgx.Batch) {
		b.Queue("SELECT u.id,i.foundation_id FROM unit u JOIN institution i ON i.id=u.institution_id WHERE u.id=ANY(tenancy.readable_units())").Query(func(rows pgx.Rows) error {
			var id, f value.ID
			_, err := pgx.ForEachRow(rows, []any{&id, &f}, func() error { out[id] = f; return nil })
			if err != nil {
				return fmt.Errorf("collect units: %w", err)
			}
			return nil
		})
	})
	if err != nil {
		return nil, fmt.Errorf("read unit bindings: %w", err)
	}
	return out, nil
}

// Visible relies on the transaction's readable units. An explicit ID filter
// can only narrow that set.
func (d *Directory) Visible(ctx context.Context, ids []value.ID, foundation value.ID) ([]domain.Summary, error) {
	var out []domain.Summary
	err := db.InTenantBatch(ctx, d.pool, func(b *pgx.Batch) {
		b.Queue(`SELECT u.id,u.institution_id,i.foundation_id,u.name,u.level,coalesce(u.npsn,''),coalesce(u.nsm,''),u.time_zone,u.version,f.name
 FROM unit u JOIN institution i ON i.id=u.institution_id JOIN foundation f ON f.id=i.foundation_id
 WHERE u.id=ANY(tenancy.readable_units()) AND ($1::uuid[] IS NULL OR u.id=ANY($1)) AND ($2::uuid IS NULL OR i.foundation_id=$2)
 ORDER BY array_position($3::text[],u.level),u.name,u.id`, ids, nullableID(foundation), domain.Levels).Query(func(rows pgx.Rows) error {
			var err error
			out, err = pgx.CollectRows(rows, pgx.RowToStructByPos[domain.Summary])
			if err != nil {
				return fmt.Errorf("collect units: %w", err)
			}
			return nil
		})
	})
	if err != nil {
		return nil, fmt.Errorf("read visible units: %w", err)
	}
	return out, nil
}

func nullableID(id value.ID) any {
	if id == (value.ID{}) {
		return nil
	}
	return id
}

// FoundationExists is a console-only lookup for billing.
func (d *Directory) FoundationExists(ctx context.Context, id value.ID) (bool, error) {
	var exists bool
	err := db.InConsoleBatch(ctx, d.Console.Or(d.pool), func(b *pgx.Batch) {
		b.Queue("SELECT EXISTS(SELECT 1 FROM org.foundation WHERE id=$1)", id).QueryRow(func(row pgx.Row) error {
			if err := row.Scan(&exists); err != nil {
				return fmt.Errorf("read foundation: %w", err)
			}
			return nil
		})
	})
	return exists, err
}

// Regency distinguishes an unknown jurisdiction from a unit outside the caller's scope.
func (d *Directory) Regency(ctx context.Context, unit value.ID) (string, bool, error) {
	var region string
	var found bool
	queue := func(b *pgx.Batch) {
		b.Queue("SELECT coalesce(max(regency),''),count(*)=1 FROM org.unit WHERE id=$1", unit).QueryRow(func(row pgx.Row) error {
			if err := row.Scan(&region, &found); err != nil {
				return fmt.Errorf("read unit regency: %w", err)
			}
			return nil
		})
	}
	if tenancy.IsConsole(ctx) {
		err := db.InConsoleBatch(ctx, d.Console.Or(d.pool), queue)
		return region, found, err
	}
	err := db.InTenantBatch(ctx, d.pool, queue)
	return region, found, err
}

// BoardDirectory reads only the unit IDs needed to fan out a foundation grant.
type BoardDirectory struct{ Console db.ConsolePool }

func (d BoardDirectory) BoardUnits(ctx context.Context, foundation value.ID) ([]value.ID, error) {
	if d.Console.Pool == nil || tenancy.HasTenantOrigin(ctx) {
		return nil, tenancy.ErrForbidden
	}
	var ids []value.ID
	err := db.InConsoleTx(tenancy.WithConsole(ctx), d.Console.Pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, "SELECT u.id FROM org.unit u JOIN org.institution i ON i.id=u.institution_id WHERE i.foundation_id=$1 ORDER BY u.id", foundation)
		if err != nil {
			return fmt.Errorf("read board units: %w", err)
		}
		ids, err = pgx.CollectRows(rows, pgx.RowTo[value.ID])
		if err != nil {
			return fmt.Errorf("collect board units: %w", err)
		}
		return nil
	})
	return ids, err
}

func (d *Directory) FoundationPeers(ctx context.Context) ([]value.ID, error) {
	scope, ok := tenancy.From(ctx)
	_, signed := tenancy.SubjectFrom(ctx)
	if !ok || signed || scope.Subject != event.RelaySubject || !scope.Write || scope.Unit == (value.ID{}) || len(scope.Units) != 0 {
		return nil, tenancy.ErrForbidden
	}
	var peers []value.ID
	err := db.InTenantBatch(ctx, d.pool, func(b *pgx.Batch) {
		b.Queue("SELECT * FROM org.relay_foundation_peers()").Query(func(rows pgx.Rows) error {
			var err error
			peers, err = pgx.CollectRows(rows, pgx.RowTo[value.ID])
			if err != nil {
				return fmt.Errorf("collect foundation peers: %w", err)
			}
			return nil
		})
	})
	if err != nil {
		return nil, fmt.Errorf("list foundation peers: %w", err)
	}
	return peers, nil
}

// TransferUnits lists the other units of the current unit's foundation by name.
func (d *Directory) TransferUnits(ctx context.Context) ([]domain.TransferUnit, error) {
	var units []domain.TransferUnit
	err := db.InTenantBatch(ctx, d.pool, func(b *pgx.Batch) {
		b.Queue("SELECT id, name FROM org.transfer_units()").Query(func(rows pgx.Rows) error {
			var err error
			units, err = pgx.CollectRows(rows, pgx.RowToStructByPos[domain.TransferUnit])
			if err != nil {
				return fmt.Errorf("collect transfer units: %w", err)
			}
			return nil
		})
	})
	if err != nil {
		return nil, fmt.Errorf("list transfer units: %w", err)
	}
	return units, nil
}
