package postgres

import (
	"context"
	"encoding/hex"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/integration/internal/domain"
)

const keyQuery = `SELECT id,unit_id,receiver,purpose,data,test,digest,tail,expires_on,asked_by,asked_staff,asked_at,
 approved_by,approved_staff,approved_at,ended_by,ended_staff,ended_at,last_used_on FROM integration.api_key `

func scanKey(row pgx.CollectableRow) (d.Key, error) {
	var k d.Key
	var digest []byte
	var approvedBy, approvedStaff, endedBy, endedStaff *value.ID
	var approvedAt, endedAt *time.Time
	err := row.Scan(&k.ID, &k.Unit, &k.Receiver, &k.Purpose, &k.Data, &k.Test, &digest, &k.Tail, &k.ExpiresOn, &k.Asked.Account, &k.Asked.Staff, &k.Asked.At,
		&approvedBy, &approvedStaff, &approvedAt, &endedBy, &endedStaff, &endedAt, &k.LastUsedOn)
	copy(k.Digest[:], digest)
	k.Approved, k.Ended = step(approvedBy, approvedStaff, approvedAt), step(endedBy, endedStaff, endedAt)
	return k, db.Doing("scan key", err)
}

func step(account, staff *value.ID, at *time.Time) *d.Step {
	if account == nil || at == nil {
		return nil
	}
	return &d.Step{Account: *account, Staff: staff, At: *at}
}

// stepArgs are the three columns of a step, null while it was not taken.
func stepArgs(s *d.Step) []any {
	if s == nil {
		return []any{nil, nil, nil}
	}
	return []any{s.Account, s.Staff, s.At}
}

func (s session) Keys(ctx context.Context) ([]d.Key, error) {
	return db.List(ctx, s.tx, "read keys", keyQuery+`WHERE unit_id=`+db.ReadableUnit+` ORDER BY asked_at DESC,id LIMIT 200`, nil, scanKey)
}

func (s session) Key(ctx context.Context, id value.ID) (d.Key, error) {
	return only(db.List(ctx, s.tx, "read key", keyQuery+`WHERE unit_id=tenancy.current_unit() AND id=$1 FOR UPDATE`, []any{id}, scanKey))
}

func (s session) AddKey(ctx context.Context, k d.Key, submission string) (*d.Key, error) {
	n, err := s.tx.Run(ctx, "add key", `INSERT INTO integration.api_key (id,receiver,purpose,data,test,digest,tail,expires_on,asked_by,asked_staff,asked_at,submission_key)
 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12) ON CONFLICT ON CONSTRAINT api_key_submission DO NOTHING`,
		k.ID, k.Receiver, k.Purpose, k.Data, k.Test, k.Digest[:], k.Tail, k.ExpiresOn, k.Asked.Account, k.Asked.Staff, k.Asked.At, submission)
	return earlier(n, err, func() (d.Key, error) {
		return only(db.List(ctx, s.tx, "read earlier key", keyQuery+`WHERE unit_id=tenancy.current_unit() AND submission_key=$1 FOR UPDATE`, []any{submission}, scanKey))
	})
}

func (s session) SaveKey(ctx context.Context, k d.Key) error {
	args := append([]any{k.ID, k.Digest[:], k.Tail}, stepArgs(k.Approved)...)
	_, err := s.tx.Run(ctx, "save key", `UPDATE integration.api_key SET digest=$2,tail=$3,approved_by=$4,approved_staff=$5,approved_at=$6,ended_by=$7,ended_staff=$8,ended_at=$9
 WHERE unit_id=tenancy.current_unit() AND id=$1`, append(args, stepArgs(k.Ended)...)...)
	return err
}

func (s session) Calls(ctx context.Context, key value.ID) ([]d.Call, error) {
	return db.List(ctx, s.tx, "read calls", `SELECT called_at,operation,status,milliseconds FROM integration.api_call
 WHERE unit_id=`+db.ReadableUnit+` AND key_id=$1 ORDER BY called_at DESC,id DESC LIMIT 100`, []any{key}, func(row pgx.CollectableRow) (d.Call, error) {
		var c d.Call
		err := row.Scan(&c.At, &c.Operation, &c.Status, &c.Milliseconds)
		return c, db.Doing("scan call", err)
	})
}

// Keyring reads a key as cendekia_integration, which sees the one with the digest and no other.
type Keyring struct{ Store }

const digestScope = `SELECT set_config('app.unit_id','',true),set_config('app.unit_ids','',true),set_config('app.foundation_id','',true),
 set_config('app.tenant_foundation_id','',true),set_config('app.integration_key',$1,true),set_config('role','cendekia_integration',true)`

func (r Keyring) Find(ctx context.Context, digest d.Digest) (d.Key, error) {
	var key d.Key
	err := pgx.BeginFunc(ctx, r.Pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, digestScope, hex.EncodeToString(digest[:])); err != nil {
			return db.Doing("scope key", err)
		}
		var err error
		key, err = only(db.List(ctx, db.TenantTx{Tx: tx}, "find key", keyQuery, nil, scanKey))
		return err
	})
	return key, db.Doing("key transaction", err)
}

func (r Keyring) Used(ctx context.Context, k d.Key, c d.Call, on value.Date) error {
	ctx = tenancy.With(ctx, tenancy.Scope{Subject: "integration:" + k.ID.String(), Unit: k.Unit, Write: true})
	return db.InTenantTx(ctx, r.Pool, "log call", func(tx db.TenantTx) error {
		if _, err := tx.Run(ctx, "log call", `INSERT INTO integration.api_call (id,key_id,called_at,operation,status,milliseconds) VALUES ($1,$2,$3,$4,$5,$6)`,
			value.NewID(), k.ID, c.At, c.Operation, c.Status, c.Milliseconds); err != nil {
			return err
		}
		_, err := tx.Run(ctx, "mark key used", `UPDATE integration.api_key SET last_used_on=$2 WHERE unit_id=tenancy.current_unit() AND id=$1 AND last_used_on IS DISTINCT FROM $2`, k.ID, on)
		return err
	})
}
