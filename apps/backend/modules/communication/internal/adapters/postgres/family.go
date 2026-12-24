package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	a "github.com/cendekia-app/platform/apps/backend/modules/communication/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/communication/internal/domain"
)

// ForChild leaves the choice of rows to the family policy: published, and for the school or the child's class.
func (s Store) ForChild(ctx context.Context, after *a.Position, limit int) ([]d.Announcement, error) {
	var at, id any
	if after != nil {
		at, id = after.At, after.ID
	}
	var out []d.Announcement
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT id,title,body,class_name,published_at FROM communication.announcement
 WHERE unit_id=tenancy.family_unit() AND ($1::timestamptz IS NULL OR (published_at,id)<($1,$2::uuid))
 ORDER BY published_at DESC,id DESC LIMIT $3`, at, id, limit)
		if err != nil {
			return failed("query announcements", err)
		}
		out, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (d.Announcement, error) {
			var x d.Announcement
			err := row.Scan(&x.ID, &x.Title, &x.Body, &x.ClassName, &x.PublishedAt)
			return x, failed("scan announcement", err)
		})
		return failed("collect announcements", err)
	})
	return out, failed("read announcements for a child", err)
}
