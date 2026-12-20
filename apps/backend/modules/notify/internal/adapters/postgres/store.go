package postgres

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	a "github.com/cendekia-app/platform/apps/backend/modules/notify/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

type Store struct {
	Pool      *pgxpool.Pool
	Clock     value.Clock
	Access    access.Service
	People    people.Service
	Audit     audit.Service
	Sender    a.EmailSender
	DigestKey []byte
	BaseURL   string
}

func (s *Store) scoped(ctx context.Context, fn func(pgx.Tx) error) error {
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		return fn(tx)
	})
}

func (s *Store) Enqueue(ctx context.Context, tx pgx.Tx, m a.Message) error {
	c, err := a.Render(m)
	if err != nil {
		return err
	}
	for _, r := range m.To {
		if err := s.enqueueOne(ctx, tx, m, r, c); err != nil {
			return fmt.Errorf("enqueue notification: %w", err)
		}
	}
	return nil
}

func (s *Store) enqueueOne(ctx context.Context, tx pgx.Tx, m a.Message, r a.Recipient, c a.Content) error {
	now := s.Clock.Now()
	var staff *value.ID
	if r.StaffID != (value.ID{}) {
		staff = &r.StaffID
		tag, err := tx.Exec(ctx, `INSERT INTO notify.notification
  (id,recipient_staff_id,template,title,body,link_path,source_key,created_at)
  VALUES ($1,$2,$3,$4,$5,NULLIF($6,''),$7,$8) ON CONFLICT DO NOTHING`,
			value.NewID(), staff, m.Template, c.Title, c.Body, c.Path, m.SourceKey, now)
		if err != nil || tag.RowsAffected() == 0 {
			return err
		}
		if !c.Mail {
			return nil
		}
		info, err := s.People.Staff(ctx, *staff, value.DayOf(now))
		if err != nil {
			return err
		}
		r.Address = info.Email
	}
	if len(s.DigestKey) == 0 {
		return errors.New("notify digest unavailable")
	}
	address := strings.ToLower(strings.TrimSpace(r.Address))
	digest := s.addressDigest(address, r.StaffID)
	id := value.NewID()
	secrets, err := s.sealLink(ctx, id, m)
	if err != nil {
		return fmt.Errorf("seal delivery link: %w", err)
	}
	due := now
	if m.Template == a.VerificationPending || m.Template == a.ApprovalRequested {
		due = now.Add(15 * time.Minute)
	}
	var status string
	err = tx.QueryRow(ctx, `WITH state AS (SELECT CASE WHEN $3::text='' THEN 'no_address'
 WHEN EXISTS(SELECT FROM notify.email_suppression WHERE address_hash=$4 AND (until IS NULL OR until>$8)) THEN 'suppressed'
 ELSE 'queued' END AS status)
 INSERT INTO notify.email_delivery(id,recipient_staff_id,address,address_hash,template,params,source_key,queued_at,
 status,next_attempt_at,secret_params,final_at)
 SELECT $1,$2,NULLIF($3,''),$4,$5,$6,$7,$8,status,$9,CASE WHEN status='queued' THEN $10::jsonb END,
 CASE WHEN status!='queued' THEN $8::timestamptz END FROM state ON CONFLICT DO NOTHING RETURNING status`,
		id, staff, address, digest, m.Template, m.Params, m.SourceKey, now, due, secrets).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil || status != "queued" {
		return err
	}
	return queued(ctx, tx, id, now)
}

func queued(ctx context.Context, tx pgx.Tx, id value.ID, at time.Time) error {
	scope, _ := tenancy.From(ctx)
	e, err := event.New("notify.email_queued", scope.Unit, at, map[string]value.ID{"delivery_id": id, "unit_id": scope.Unit})
	if err != nil {
		return err
	}
	return event.Publish(ctx, tx, "notify", e)
}

func queryError(operation string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("notify %s: %w", operation, err)
}

func (s *Store) addressDigest(address string, staff value.ID) []byte {
	mac := hmac.New(sha256.New, s.DigestKey)
	_, _ = mac.Write([]byte("notify/address/v1:" + address))
	if address == "" {
		_, _ = mac.Write(staff[:])
	}
	return mac.Sum(nil)
}

func (s *Store) EraseSuppression(ctx context.Context, address string) error {
	address = strings.ToLower(strings.TrimSpace(address))
	scope, ok := tenancy.From(ctx)
	if !ok || !scope.Write || len(s.DigestKey) == 0 || address == "" {
		return errors.New("cannot erase suppression")
	}
	return s.scoped(ctx, func(tx pgx.Tx) error {
		digest := s.addressDigest(address, value.ID{})
		if _, err := tx.Exec(ctx, "DELETE FROM notify.email_delivery WHERE unit_id=tenancy.current_unit() AND address_hash=$1", digest); err != nil {
			return queryError("erase delivery", err)
		}
		_, err := tx.Exec(ctx, "DELETE FROM notify.email_suppression WHERE unit_id=tenancy.current_unit() AND address_hash=$1", digest)
		return queryError("erase suppression", err)
	})
}
