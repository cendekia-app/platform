package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/communication/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/communication/internal/domain"
)

// ForChild leaves the choice of rows to the family policy: published, and for the school or the child's class.
func (s Store) ForChild(ctx context.Context, after *a.Position, limit int) ([]a.ChildAnnouncement, error) {
	var at, id any
	if after != nil {
		at, id = after.At, after.ID
	}
	var out []a.ChildAnnouncement
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT id,title,body,class_name,published_at,EXISTS (SELECT FROM communication.announcement_opening o WHERE o.unit_id=a.unit_id AND o.announcement_id=a.id)
 FROM communication.announcement a
 WHERE unit_id=tenancy.family_unit() AND ($1::timestamptz IS NULL OR (published_at,id)<($1,$2::uuid))
 ORDER BY published_at DESC,id DESC LIMIT $3`, at, id, limit)
		if err != nil {
			return failed("query announcements", err)
		}
		out, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (a.ChildAnnouncement, error) {
			var x a.ChildAnnouncement
			err := row.Scan(&x.ID, &x.Title, &x.Body, &x.ClassName, &x.PublishedAt, &x.Opened)
			return x, failed("scan announcement", err)
		})
		return failed("collect announcements", err)
	})
	return out, failed("read announcements for a child", err)
}

func (s Store) Opened(ctx context.Context, id value.ID, at time.Time) error {
	return failed("open announcement", pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		var visible bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT FROM communication.announcement WHERE unit_id=tenancy.family_unit() AND id=$1)`, id).Scan(&visible); err != nil {
			return failed("find announcement", err)
		}
		if !visible {
			return d.ErrNotFound
		}
		if _, self := tenancy.PupilFrom(ctx); self {
			return nil
		}
		_, err := tx.Exec(ctx, `INSERT INTO communication.announcement_opening(unit_id,announcement_id,guardian_id,opened_at)
 VALUES(tenancy.family_unit(),$1,tenancy.family_guardian(),$2) ON CONFLICT DO NOTHING`, id, at)
		return failed("record opening", err)
	}))
}
