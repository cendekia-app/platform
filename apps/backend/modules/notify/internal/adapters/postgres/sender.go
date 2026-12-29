package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	a "github.com/cendekia-app/platform/apps/backend/modules/notify/internal/application"
)

func (s *Store) Retry(ctx context.Context, id value.ID, key string) (out a.EmailDelivery, err error) {
	actor, err := s.Access.CurrentStaff(ctx)
	if err != nil {
		return out, err
	}
	now := s.Clock.Now()
	err = s.scoped(ctx, func(tx pgx.Tx) error {
		if _, e := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,0))", actor.String()); e != nil {
			return queryError("Retry", e)
		}
		if e := lockRetryParent(ctx, tx, id); e != nil {
			return e
		}
		rows, e := tx.Query(ctx, "SELECT "+deliveryColumns+" FROM email_delivery WHERE unit_id=(SELECT tenancy.current_unit()) AND retry_actor=$1 AND retry_key=$2", actor, key)
		if e != nil {
			return queryError("Retry", e)
		}
		out, e = pgx.CollectOneRow(rows, pgx.RowToStructByPos[a.EmailDelivery])
		if e == nil {
			if out.RetryOf == nil || *out.RetryOf != id {
				return a.ErrConflict
			}
			return nil
		}
		if !errors.Is(e, pgx.ErrNoRows) {
			return queryError("Retry", e)
		}
		var count int
		if e = tx.QueryRow(ctx, "SELECT count(*) FROM email_delivery WHERE unit_id=(SELECT tenancy.current_unit()) AND retry_actor=$1 AND queued_at>$2", actor, now.Add(-time.Minute)).Scan(&count); e != nil {
			return queryError("Retry", e)
		}
		if count >= 10 {
			return a.ErrLimit
		}
		rows, e = tx.Query(ctx, `INSERT INTO email_delivery(id,recipient_staff_id,address,address_hash,template,params,source_key,
   queued_at,status,next_attempt_at,retry_of,retry_actor,retry_key)
   SELECT $1,recipient_staff_id,address,address_hash,template,params,source_key,$2,'queued',$2,id,$3,$4
   FROM email_delivery WHERE id=$5 AND unit_id=(SELECT tenancy.current_unit())
   AND status='failed' AND address IS NOT NULL
   AND NOT EXISTS (SELECT 1 FROM email_delivery child
       WHERE child.unit_id=(SELECT tenancy.current_unit()) AND child.retry_of=$5
       AND child.status IN ('queued','rate_limited','sent','delivered'))
   RETURNING `+deliveryColumns,
			value.NewID(), now, actor, key, id)
		if e != nil {
			return queryError("Retry", e)
		}
		out, e = pgx.CollectOneRow(rows, pgx.RowToStructByPos[a.EmailDelivery])
		if errors.Is(e, pgx.ErrNoRows) {
			return a.ErrConflict
		}
		if e != nil {
			return queryError("Retry", e)
		}
		if e = s.Audit.Record(ctx, tx, audit.Entry{Action: "notify.delivery.retry", TargetType: "notify.delivery", TargetID: out.ID}); e != nil {
			return e
		}
		return queued(ctx, tx, out.ID, now)
	})
	return out, err
}

// Serialize different operators on the parent before checking for a live child.
func lockRetryParent(ctx context.Context, tx pgx.Tx, id value.ID) error {
	var parent value.ID
	err := tx.QueryRow(ctx, `SELECT id FROM email_delivery
 WHERE id=$1 AND unit_id=(SELECT tenancy.current_unit()) FOR UPDATE`, id).Scan(&parent)
	if errors.Is(err, pgx.ErrNoRows) {
		return a.ErrMissing
	}
	return queryError("Retry", err)
}

type delivery struct {
	id              value.ID
	address         string
	link            string
	hash            []byte
	template        a.Template
	params, secrets map[string]string
	attempts        int
	retry           bool
	at              time.Time
}

func (s *Store) SendDue(ctx context.Context, id value.ID) error {
	return s.scoped(ctx, func(tx pgx.Tx) error { return s.send(ctx, tx, id) })
}

func (s *Store) send(ctx context.Context, tx pgx.Tx, id value.ID) error {
	if s.Sender == nil {
		return nil
	}
	now := s.Clock.Now()
	var d delivery
	err := tx.QueryRow(ctx, `SELECT id,address,address_hash,template,params,secret_params,attempts,queued_at,retry_of IS NOT NULL FROM email_delivery
  WHERE id=$1 AND status IN ('queued','rate_limited') AND next_attempt_at<=$2 FOR UPDATE SKIP LOCKED`, id, now).
		Scan(&d.id, &d.address, &d.hash, &d.template, &d.params, &d.secrets, &d.attempts, &d.at, &d.retry)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return queryError("send", err)
	}
	var suppressed bool
	if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT FROM email_suppression WHERE address_hash=$1 AND (until IS NULL OR until>$2))`, d.hash, now).Scan(&suppressed); err != nil {
		return queryError("send", err)
	}
	if suppressed {
		return finish(ctx, tx, id, "suppressed", "suppressed", now)
	}
	if d.template == a.Invitation || d.template == a.SignInReset {
		// A retry must never reuse an erased one-time link.
		link, err := s.openLink(ctx, d)
		if err != nil || link == "" || !now.Before(d.at.Add(7*24*time.Hour)) {
			return finish(ctx, tx, id, "failed", "link_expired", now)
		}
		d.link = link
	}
	if d.usesBudget() {
		allowed, e := d.budget(ctx, tx, now)
		if e != nil || !allowed {
			return e
		}
	}
	return s.attempt(ctx, tx, d, now)
}

func finish(ctx context.Context, tx pgx.Tx, id value.ID, status, code string, now time.Time) error {
	_, err := tx.Exec(ctx, `UPDATE email_delivery SET status=$2,error_code=$3,final_at=$4,secret_params=NULL,
 next_attempt_at=NULL,version=version+1 WHERE id=$1`, id, status, code, now)
	return queryError("finish", err)
}

func (d *delivery) budget(ctx context.Context, tx pgx.Tx, now time.Time) (bool, error) {
	// Serialise the address budget, including overlapping template batches.
	var locked bool
	if err := tx.QueryRow(ctx, "SELECT pg_try_advisory_xact_lock(hashtextextended(encode($1::bytea,'hex'),0))", d.hash).Scan(&locked); err != nil || !locked {
		return false, queryError("budget", err)
	}
	var capped bool
	if err := tx.QueryRow(ctx, `SELECT count(*)>=30 OR count(*) FILTER (WHERE sent_at>$2)>=10
 FROM email_delivery WHERE address_hash=$1 AND sent_at>$3`, d.hash, now.Add(-time.Hour), now.Add(-24*time.Hour)).Scan(&capped); err != nil {
		return false, queryError("budget", err)
	}
	if capped {
		_, err := tx.Exec(ctx, `UPDATE email_delivery SET status='rate_limited',next_attempt_at=$2,version=version+1 WHERE id=$1`, d.id, now.Add(time.Minute))
		return false, queryError("budget", err)
	}
	if d.template == a.WeeklyReportReady || d.attempts > 0 || d.retry {
		return true, nil
	}
	// Only the oldest eligible item may collect a batch, regardless of relay order.
	var earlier bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT FROM email_delivery WHERE address_hash=$1 AND template=$2
 AND status IN ('queued','rate_limited') AND attempts=0 AND retry_of IS NULL AND (queued_at,id)<($3,$4))`, d.hash, d.template, d.at, d.id).Scan(&earlier); err != nil || earlier {
		return false, queryError("batch order", err)
	}
	err := tx.QueryRow(ctx, `WITH grouped AS (UPDATE email_delivery SET status='coalesced',coalesced_into=$1,final_at=$2,version=version+1
 WHERE address_hash=$3 AND template=$4 AND id<>$1 AND status IN ('queued','rate_limited') AND attempts=0
 AND retry_of IS NULL AND queued_at>=$5 AND queued_at<$6 RETURNING params->>'requestKind' AS kind),
 kinds AS (SELECT kind FROM grouped UNION SELECT params->>'requestKind' FROM email_delivery WHERE id=$1)
 UPDATE email_delivery SET params=params || jsonb_build_object('count',(1+(SELECT count(*) FROM grouped))::text)
 || jsonb_strip_nulls(jsonb_build_object('requestKind',(SELECT string_agg(kind, ', ' ORDER BY kind) FROM kinds)))
 WHERE id=$1 RETURNING params`, d.id, now, d.hash, d.template, d.at, d.at.Add(15*time.Minute)).Scan(&d.params)
	return true, queryError("budget", err)
}

func (s *Store) attempt(ctx context.Context, tx pgx.Tx, d delivery, now time.Time) error {
	c := a.Compose(d.template, d.params)
	scope, _ := tenancy.From(ctx)
	link := d.link
	if link == "" {
		if s.BaseURL == "" {
			return errors.New("missing school web origin")
		}
		link = s.BaseURL + c.Path + "?unit=" + scope.Unit.String()
	}
	if d.template == a.SignInMoved {
		link = "" // the reader may no longer be the one who signs in
	}
	text := c.Body + "\n" + link + "\nEmail ini dikirim otomatis oleh Cendekia. Jangan membalas email ini."
	provider, err := s.Sender.Send(ctx, a.Email{UnitID: scope.Unit, DeliveryID: d.id, Address: d.address, Subject: c.Title, Text: text})
	d.attempts++
	if err == nil {
		_, err = tx.Exec(ctx, `UPDATE email_delivery SET status='sent',attempts=$2,sent_at=$3,provider_message_id=$4,
   secret_params=NULL,next_attempt_at=NULL,error_code=NULL,version=version+1 WHERE id=$1`, d.id, d.attempts, now, provider)
		return queryError("attempt", err)
	}
	delay := a.RetryDelay(d.attempts)
	if errors.Is(err, a.ErrTemporary) && delay > 0 {
		_, err = tx.Exec(ctx, `UPDATE email_delivery SET status='queued',attempts=$2,next_attempt_at=$3,error_code='temporary',version=version+1 WHERE id=$1`, d.id, d.attempts, now.Add(delay))
		return queryError("attempt", err)
	}
	code := "permanent"
	if errors.Is(err, a.ErrTemporary) {
		code = "temporary"
	}
	if _, err = tx.Exec(ctx, "UPDATE email_delivery SET attempts=$2 WHERE id=$1", d.id, d.attempts); err != nil {
		return queryError("attempt", err)
	}
	return finish(ctx, tx, d.id, "failed", code, now)
}

func (d delivery) usesBudget() bool {
	return d.template == a.ApprovalRequested || d.template == a.VerificationPending || d.template == a.WeeklyReportReady
}
