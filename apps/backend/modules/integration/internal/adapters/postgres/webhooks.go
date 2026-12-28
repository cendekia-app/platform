package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/integration/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/integration/internal/domain"
)

const webhookColumns = `id,address,events,is_on,failed,EXISTS (SELECT FROM integration.webhook_delivery v
 WHERE v.unit_id=webhook.unit_id AND v.webhook_id=webhook.id AND v.outcome='pending' AND v.attempts>0),created_at`

func webhookFields(w *d.Webhook) []any {
	return []any{&w.ID, &w.Address, &w.Events, &w.On, &w.Failed, &w.Retrying, &w.CreatedAt}
}

func scanWebhook(row pgx.CollectableRow) (d.Webhook, error) {
	var w d.Webhook
	err := row.Scan(webhookFields(&w)...)
	return w, db.Doing("scan webhook", err)
}

func (s session) Webhooks(ctx context.Context) ([]d.Webhook, error) {
	return db.List(ctx, s.tx, "read webhooks", `SELECT `+webhookColumns+` FROM integration.webhook WHERE unit_id=`+db.ReadableUnit+` ORDER BY created_at DESC,id`, nil, scanWebhook)
}

func (s session) Webhook(ctx context.Context, id value.ID) (d.Webhook, a.Sealed, error) {
	var w d.Webhook
	var sealed a.Sealed
	_, err := only(db.List(ctx, s.tx, "read webhook", `SELECT `+webhookColumns+`,secret_ciphertext,secret_key_version FROM integration.webhook WHERE unit_id=`+db.ReadableUnit+` AND id=$1`, []any{id},
		func(row pgx.CollectableRow) (bool, error) {
			return true, db.Doing("scan webhook", row.Scan(append(webhookFields(&w), &sealed.Text, &sealed.Version)...))
		}))
	return w, sealed, err
}

func (s session) AddWebhook(ctx context.Context, w d.Webhook, sealed a.Sealed, submission string) (*d.Webhook, error) {
	n, err := s.tx.Run(ctx, "add webhook", `INSERT INTO integration.webhook (id,address,events,secret_ciphertext,secret_key_version,created_at,submission_key)
 VALUES ($1,$2,$3,$4,$5,$6,$7) ON CONFLICT ON CONSTRAINT webhook_submission DO NOTHING`, w.ID, w.Address, w.Events, sealed.Text, sealed.Version, w.CreatedAt, submission)
	return earlier(n, err, func() (d.Webhook, error) {
		return only(db.List(ctx, s.tx, "read earlier webhook", `SELECT `+webhookColumns+` FROM integration.webhook WHERE unit_id=tenancy.current_unit() AND submission_key=$1`, []any{submission}, scanWebhook))
	})
}

func (s session) SaveWebhook(ctx context.Context, w d.Webhook) error {
	_, err := s.tx.Run(ctx, "save webhook", `UPDATE integration.webhook SET is_on=$2,failed=$3 WHERE unit_id=tenancy.current_unit() AND id=$1`, w.ID, w.On, w.Failed)
	return err
}

const deliveryColumns = `v.id,v.webhook_id,v.event_type,v.created_at,v.data,v.attempts,v.status,v.outcome,v.next_at`

func deliveryFields(x *d.Delivery) []any {
	return []any{&x.ID, &x.Webhook, &x.Type, &x.CreatedAt, &x.Data, &x.Attempts, &x.Status, &x.Outcome, &x.NextAt}
}

func (s session) Deliveries(ctx context.Context, webhook value.ID) ([]d.Delivery, error) {
	return db.List(ctx, s.tx, "read deliveries", `SELECT `+deliveryColumns+` FROM integration.webhook_delivery v
 WHERE v.unit_id=`+db.ReadableUnit+` AND v.webhook_id=$1 ORDER BY v.created_at DESC,v.id DESC LIMIT 50`, []any{webhook}, func(row pgx.CollectableRow) (d.Delivery, error) {
		var x d.Delivery
		return x, db.Doing("scan delivery", row.Scan(deliveryFields(&x)...))
	})
}

func (s session) AddDelivery(ctx context.Context, x d.Delivery) error {
	return addDelivery(ctx, s.tx, x)
}

func addDelivery(ctx context.Context, tx db.TenantTx, x d.Delivery) error {
	_, err := tx.Run(ctx, "add delivery", `INSERT INTO integration.webhook_delivery (id,webhook_id,event_type,created_at,data,next_at) VALUES ($1,$2,$3,$4,$5,$6)`,
		x.ID, x.Webhook, x.Type, x.CreatedAt, x.Data, x.NextAt)
	return err
}

// Outbox holds the messages of every school until they arrive.
type Outbox struct{ Store }

// Enqueue adds one delivery for each webhook of the school that chose the type, once per event.
func (o Outbox) Enqueue(ctx context.Context, handler string, e event.Event, x d.Delivery) error {
	return event.Once(ctx, o.Pool, handler, e, func(ctx context.Context, raw pgx.Tx) error {
		tx := db.TenantTx{Tx: raw}
		hooks, err := db.List(ctx, tx, "read listening webhooks", `SELECT `+webhookColumns+` FROM integration.webhook
 WHERE unit_id=tenancy.current_unit() AND is_on AND $1=ANY(events)`, []any{x.Type}, scanWebhook)
		if err != nil {
			return err
		}
		for _, w := range hooks {
			x.ID, x.Webhook = value.NewID(), w.ID
			if err := addDelivery(ctx, tx, x); err != nil {
				return err
			}
		}
		return nil
	})
}

func (o Outbox) Due(ctx context.Context, now time.Time, busy []value.ID, limit int) ([]a.Due, error) {
	rows, err := o.Pool.Query(ctx, `SELECT unit_id,webhook_id,id FROM integration.due_deliveries($1,$2,$3)`, now, busy, limit)
	if err != nil {
		return nil, db.Doing("find due deliveries", err)
	}
	due, err := pgx.CollectRows(rows, pgx.RowToStructByPos[a.Due])
	return due, db.Doing("find due deliveries", err)
}

func (o Outbox) Claim(ctx context.Context, due a.Due, now, until time.Time) (a.Parcel, error) {
	var p a.Parcel
	err := db.InTenantTx(ctx, o.Pool, "claim delivery", func(tx db.TenantTx) error {
		_, err := only(db.List(ctx, tx, "claim delivery", `UPDATE integration.webhook_delivery v SET next_at=$3 FROM integration.webhook w
 WHERE v.unit_id=tenancy.current_unit() AND v.id=$1 AND v.outcome='pending' AND v.next_at<=$2 AND (w.unit_id,w.id)=(v.unit_id,v.webhook_id) AND w.is_on
 RETURNING `+deliveryColumns+`,w.address,w.secret_ciphertext,w.secret_key_version`, []any{due.ID, now, until}, func(row pgx.CollectableRow) (bool, error) {
			return true, db.Doing("scan claimed delivery", row.Scan(append(deliveryFields(&p.Delivery), &p.Address, &p.Secret.Text, &p.Secret.Version)...))
		}))
		return err
	})
	return p, err
}

func (o Outbox) Settle(ctx context.Context, unit value.ID, x d.Delivery) error {
	ctx = tenancy.With(ctx, tenancy.Scope{Subject: "system:webhooks", Unit: unit, Write: true})
	return db.InTenantTx(ctx, o.Pool, "settle delivery", func(tx db.TenantTx) error {
		if _, err := tx.Run(ctx, "settle delivery", `UPDATE integration.webhook_delivery SET attempts=$2,status=$3,outcome=$4,next_at=$5 WHERE unit_id=tenancy.current_unit() AND id=$1`,
			x.ID, x.Attempts, x.Status, x.Outcome, x.NextAt); err != nil {
			return err
		}
		if x.Outcome != d.Undone || x.Type == d.WebhookTest {
			return nil
		}
		_, err := tx.Run(ctx, "stop webhook", `UPDATE integration.webhook SET is_on=false,failed=true WHERE unit_id=tenancy.current_unit() AND id=$1`, x.Webhook)
		return err
	})
}

func (o Outbox) Prune(ctx context.Context) error {
	_, err := o.Pool.Exec(ctx, `SELECT integration.prune()`)
	return db.Doing("prune integration records", err)
}
