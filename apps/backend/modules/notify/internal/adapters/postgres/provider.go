package postgres

import (
	"context"
	"errors"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/notify/internal/application"
)

var invalidSignature, unknownDelivery atomic.Uint64

func (s *Store) Receive(ctx context.Context, body []byte, signature string) error {
	if s.Sender == nil {
		return a.ErrSignature
	}
	batch, err := s.Sender.ParseEvents(body, signature)
	if err != nil {
		invalidSignature.Add(1)
		return a.ErrSignature
	}
	for _, ev := range batch {
		if ev.UnitID == (value.ID{}) || ev.MessageID == "" {
			continue
		}
		scoped := tenancy.With(ctx, tenancy.Scope{Subject: "notify:provider", Unit: ev.UnitID, Write: true})
		if err = s.scoped(scoped, func(tx pgx.Tx) error { return s.receiveOne(scoped, tx, ev) }); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) receiveOne(ctx context.Context, tx pgx.Tx, ev a.ProviderEvent) error {
	status := map[string]string{"hard_bounce": "bounced", "soft_bounce": "bounced", "delivered": "delivered", "complaint": "complained"}[ev.Kind]
	if status == "" {
		return nil
	}
	now := s.Clock.Now()
	var hash []byte
	var staff *value.ID
	err := tx.QueryRow(ctx, `UPDATE email_delivery SET status=$3,final_at=$4,error_code=NULLIF($5,'delivered'),
 secret_params=NULL,version=version+1 WHERE id=$1 AND provider_message_id=$2 AND status='sent'
 RETURNING address_hash,recipient_staff_id`, ev.DeliveryID, ev.MessageID, status, now, ev.Kind).Scan(&hash, &staff)
	if errors.Is(err, pgx.ErrNoRows) {
		unknownDelivery.Add(1)
		return nil
	}
	if err != nil || status == "delivered" {
		return queryError("receiveOne", err)
	}
	var until *time.Time
	if ev.Kind == "soft_bounce" {
		if _, err = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended(encode($1::bytea,'hex'),0))", hash); err != nil {
			return queryError("receiveOne", err)
		}
		var n int
		if err = tx.QueryRow(ctx, `SELECT count(*) FROM email_delivery WHERE address_hash=$1 AND error_code='soft_bounce' AND final_at>$2`, hash, now.Add(-72*time.Hour)).Scan(&n); err != nil || n < 3 {
			return queryError("receiveOne", err)
		}
		expires := now.Add(72 * time.Hour)
		until = &expires
	}
	_, err = tx.Exec(ctx, `INSERT INTO email_suppression(address_hash,reason,until,created_at) VALUES($1,$2,$3,$4)
 ON CONFLICT(unit_id,address_hash) DO UPDATE SET reason=excluded.reason,until=excluded.until,created_at=excluded.created_at
 WHERE email_suppression.until IS NOT NULL`, hash, ev.Kind, until, now)
	if err != nil || until != nil || staff == nil {
		return queryError("receiveOne", err)
	}
	e, err := event.New("notify.email_bounced", ev.UnitID, now, map[string]any{"unit_id": ev.UnitID, "staff_id": *staff, "kind": ev.Kind, "occurred_at": now})
	if err != nil {
		return err
	}
	return event.Publish(ctx, tx, "notify", e)
}
