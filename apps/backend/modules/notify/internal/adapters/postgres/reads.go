package postgres

import (
	"context"
	"encoding/base64"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	a "github.com/cendekia-app/platform/apps/backend/modules/notify/internal/application"
)

const noticeColumns = `id,template,title,body,link_path,CASE WHEN read_at IS NULL THEN 'unread' ELSE 'read' END,created_at,read_at,version`
const deliveryColumns = `id,template,recipient_staff_id,COALESCE(left(address,1)||'***@'||split_part(address,'@',2),''),status,attempts,error_code,queued_at,sent_at,final_at,retry_of,version`

func cursor(raw string) (*value.ID, error) {
	if raw == "" {
		return nil, nil
	}
	data, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil || len(data) != 16 {
		return nil, a.ErrCursor
	}
	id := value.ID(data)
	return &id, nil
}
func next(id value.ID) *string {
	str := base64.RawURLEncoding.EncodeToString(id[:])
	return &str
}

func (s *Store) List(ctx context.Context, f a.Filter) (page a.NotificationPage, err error) {
	staff, err := s.Access.CurrentStaff(ctx)
	if errors.Is(err, access.ErrForbidden) { // no staff record here, so nothing is addressed to them
		page.Items = []a.Notification{}
		return page, nil
	}
	if err != nil {
		return page, err
	}
	after, err := cursor(f.Cursor)
	if err != nil {
		return page, err
	}
	err = s.scoped(ctx, func(tx pgx.Tx) error {
		rows, e := tx.Query(ctx, `SELECT `+noticeColumns+` FROM notification WHERE recipient_staff_id=$1
  AND ($2='' OR (read_at IS NULL)=($2='unread'))
  AND ($3::uuid IS NULL OR (created_at,id)<(SELECT created_at,id FROM notification WHERE id=$3 AND recipient_staff_id=$1))
  ORDER BY created_at DESC,id DESC LIMIT $4`, staff, f.Status, after, f.Limit+1)
		if e != nil {
			return queryError("List", e)
		}
		page.Items, e = pgx.CollectRows(rows, pgx.RowToStructByPos[a.Notification])
		return queryError("List", e)
	})
	if len(page.Items) > int(f.Limit) {
		page.Items = page.Items[:f.Limit]
		page.NextCursor = next(page.Items[f.Limit-1].ID)
	}
	return page, err
}

func (s *Store) Count(ctx context.Context) (out a.UnreadCount, err error) {
	staff, err := s.Access.CurrentStaff(ctx)
	if errors.Is(err, access.ErrForbidden) { // no staff record here, so nothing is addressed to them
		return out, nil
	}
	if err != nil {
		return out, err
	}
	err = s.scoped(ctx, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, "SELECT count(*) FROM notification WHERE recipient_staff_id=$1 AND read_at IS NULL", staff).Scan(&out.Unread)
	})
	return out, err
}

func (s *Store) Read(ctx context.Context, id value.ID) (out a.Notification, err error) {
	staff, err := s.Access.CurrentStaff(ctx)
	if errors.Is(err, access.ErrForbidden) { // no staff record here, so nothing is addressed to them
		return out, a.ErrMissing
	}
	if err != nil {
		return out, err
	}
	err = s.scoped(ctx, func(tx pgx.Tx) error {
		rows, e := tx.Query(ctx, `UPDATE notification SET read_at=coalesce(read_at,$1),version=version+(read_at IS NULL)::int
  WHERE id=$2 AND recipient_staff_id=$3 RETURNING `+noticeColumns, s.Clock.Now(), id, staff)
		if e != nil {
			return queryError("Read", e)
		}
		out, e = pgx.CollectOneRow(rows, pgx.RowToStructByPos[a.Notification])
		if errors.Is(e, pgx.ErrNoRows) {
			return a.ErrMissing
		}
		return queryError("Read", e)
	})
	return out, err
}

func (s *Store) ReadAll(ctx context.Context, before time.Time) (out a.ReadAllResult, err error) {
	staff, err := s.Access.CurrentStaff(ctx)
	if errors.Is(err, access.ErrForbidden) { // no staff record here, so nothing is addressed to them
		return out, nil
	}
	if err != nil {
		return out, err
	}
	err = s.scoped(ctx, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `WITH changed AS (UPDATE notification SET read_at=$1,version=version+1 WHERE
  recipient_staff_id=$2 AND created_at<=$3 AND read_at IS NULL RETURNING id) SELECT count(*) FROM changed`,
			s.Clock.Now(), staff, before).Scan(&out.Updated)
	})
	return out, err
}

func (s *Store) Deliveries(ctx context.Context, f a.Filter) (page a.EmailDeliveryPage, err error) {
	after, err := cursor(f.Cursor)
	if err != nil {
		return page, err
	}
	err = s.scoped(ctx, func(tx pgx.Tx) error {
		rows, e := tx.Query(ctx, `SELECT `+deliveryColumns+` FROM email_delivery WHERE
  ($1='' OR status=$1) AND ($2='' OR template=$2) AND ($3='' OR recipient_staff_id=NULLIF($3,'')::uuid)
  AND ($4='' OR queued_at>=NULLIF($4,'')::timestamptz) AND ($5='' OR queued_at<NULLIF($5,'')::timestamptz)
  AND ($6::uuid IS NULL OR (queued_at,id)<(SELECT queued_at,id FROM email_delivery WHERE id=$6))
  ORDER BY queued_at DESC,id DESC LIMIT $7`, f.Status, f.Template, f.Staff, f.From, f.To, after, f.Limit+1)
		if e != nil {
			return queryError("Deliveries", e)
		}
		page.Items, e = pgx.CollectRows(rows, pgx.RowToStructByPos[a.EmailDelivery])
		return queryError("Deliveries", e)
	})
	if len(page.Items) > int(f.Limit) {
		page.Items = page.Items[:f.Limit]
		page.NextCursor = next(page.Items[f.Limit-1].ID)
	}
	return page, err
}
