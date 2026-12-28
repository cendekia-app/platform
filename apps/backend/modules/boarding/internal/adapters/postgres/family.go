package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	a "github.com/cendekia-app/platform/apps/backend/modules/boarding/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/boarding/internal/domain"
)

// Bed asks a function that knows the child of the request; the tables themselves are closed to families.
func (s Store) Bed(ctx context.Context) (*a.Bed, error) {
	var beds []a.Bed
	err := db.InTenantTx(ctx, s.Pool, "read a child's bed", func(tx db.TenantTx) (err error) {
		beds, err = db.List(ctx, tx, "read bed", `SELECT dormitory,room FROM boarding.family_bed()`, nil, pgx.RowToStructByPos[a.Bed])
		return err
	})
	if err != nil || len(beds) == 0 {
		return nil, err
	}
	return &beds[0], nil
}

// ChildVisits leaves out voided visits and who recorded them.
func (s Store) ChildVisits(ctx context.Context, since time.Time) (out []d.Visit, err error) {
	err = db.InTenantTx(ctx, s.Pool, "read a child's health visits", func(tx db.TenantTx) error {
		out, err = db.List(ctx, tx, "read health visits", `SELECT id,visited_at,complaint,care,medicine,outcome,rest_until,facility FROM boarding.family_health($1)`, []any{since},
			func(row pgx.CollectableRow) (d.Visit, error) {
				var v d.Visit
				return v, db.Doing("scan health visit", row.Scan(&v.ID, &v.At, &v.Complaint, &v.Care, &v.Medicine, &v.Outcome, &v.RestUntil, &v.Facility))
			})
		return err
	})
	return out, err
}
