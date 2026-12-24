package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/preschool/internal/domain"
)

// ChildGate asks a function that knows the child of the request; the table itself is closed to families.
func (s Store) ChildGate(ctx context.Context, since value.Date) (out []d.GateRecord, err error) {
	err = db.InTenantTx(ctx, s.Pool, "read a child's gate", func(tx db.TenantTx) error {
		out, err = db.List(ctx, tx, "read gate records", `SELECT day,kind,recorded_at,collector_name,relationship FROM preschool.family_gate($1)`, []any{since},
			func(row pgx.CollectableRow) (d.GateRecord, error) {
				var r d.GateRecord
				return r, db.Doing("scan gate record", row.Scan(&r.Day, &r.Kind, &r.At, &r.Collector.Name, &r.Collector.Relationship))
			})
		return err
	})
	return out, err
}

// ChildDiary returns the days that were sent, with the notes about the child of the request.
func (s Store) ChildDiary(ctx context.Context, since value.Date) (out []d.SentDay, err error) {
	err = db.InTenantTx(ctx, s.Pool, "read a child's diary", func(tx db.TenantTx) error {
		out, err = db.List(ctx, tx, "read sent days", `SELECT day,activity,note,meal,mood,updated_at FROM preschool.family_diary($1)`, []any{since}, pgx.RowToStructByPos[d.SentDay])
		return err
	})
	return out, err
}
