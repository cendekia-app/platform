package postgres

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/domain"
)

// Only response types can be sealed. PIN requests contribute a keyed digest only.
type guardianResponse interface {
	application.Guardian | application.Link | application.PINReceipt
}

// guardianWrite reserves a unit's key before evaluating duplicates or redeeming a token.
// Edits use If-Match instead. Keep the UUID in response for the shared people key store.
func guardianWrite[T guardianResponse](ctx context.Context, s *StudentStore, key string, command any, out *T, write func(pgx.Tx, value.ID) (value.ID, error)) error {
	if key == "" {
		return s.inTx(ctx, func(tx pgx.Tx, unit value.ID) error { _, err := write(tx, unit); return err })
	}
	body, err := json.Marshal(command)
	if err != nil {
		return fmt.Errorf("guardian command: %w", err)
	}
	digest, err := s.Vault.Digest(fmt.Sprintf("guardian.request:%T:%q:%q:%s", command, subject(ctx), key, body))
	if err != nil {
		return err
	}
	return s.inTx(ctx, func(tx pgx.Tx, unit value.ID) error {
		purpose := "guardian.response:" + unit.String() + ":" + key
		if _, e := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, purpose); e != nil {
			return peopleError("reserve guardian key", e)
		}
		var saved, sealed []byte
		e := tx.QueryRow(ctx, `SELECT request_hash, guardian_response FROM people.idempotency
 WHERE key=$1 AND created_at>now()-interval '7 days'`, key).Scan(&saved, &sealed)
		if e == nil {
			if !bytes.Equal(saved, digest) {
				return domain.ErrIdempotencyKeyReused
			}
			return replayGuardian(ctx, tx, s.Vault, purpose, sealed, out)
		}
		if !errors.Is(e, pgx.ErrNoRows) {
			return peopleError("read guardian key", e)
		}
		id, e := write(tx, unit)
		if e != nil {
			return e
		}
		raw, e := json.Marshal(out)
		if e != nil {
			return fmt.Errorf("guardian response: %w", e)
		}
		sealed, e = s.Vault.encrypt(raw, []byte(purpose))
		if e != nil {
			return e
		}
		status := 201
		if _, ok := any(out).(*application.PINReceipt); ok {
			status = 200
		}
		tag, e := tx.Exec(ctx, `INSERT INTO people.idempotency (key,request_hash,status_code,response,guardian_response)
 VALUES($1,$2,$3,to_jsonb($4::uuid),$5)
 ON CONFLICT (unit_id,key) DO UPDATE SET request_hash=excluded.request_hash,status_code=excluded.status_code,
 response=excluded.response,guardian_response=excluded.guardian_response,created_at=now()
 WHERE idempotency.created_at<=now()-interval '7 days'`, key, digest, status, id, sealed)
		if e != nil {
			return peopleError("store guardian key", e)
		}
		if tag.RowsAffected() != 1 {
			return domain.ErrIdempotencyKeyReused
		}
		return nil
	})
}

// RLS plus the original active link must still permit the response in this unit.
func replayGuardian[T guardianResponse](ctx context.Context, tx pgx.Tx, v *Vault, purpose string, sealed []byte, out *T) error {
	raw, err := v.open(1, sealed, purpose)
	if err != nil {
		return err
	}
	var saved T
	if err = json.Unmarshal([]byte(raw), &saved); err != nil {
		return fmt.Errorf("decode guardian response: %w", err)
	}
	var guardian value.ID
	var link *value.ID
	switch r := any(&saved).(type) {
	case *application.Guardian:
		if len(r.Links) != 1 {
			return domain.ErrNotFound
		}
		guardian, link, r.Replayed = r.ID, &r.Links[0].ID, true
	case *application.Link:
		guardian, link, r.Replayed = r.Guardian, &r.ID, true
	case *application.PINReceipt:
		guardian, r.Replayed = r.Guardian, true
	}
	var visible bool
	err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM people.guardian_link WHERE guardian_id=$1 AND ended_at IS NULL AND ($2::uuid IS NULL OR id=$2))`, guardian, link).Scan(&visible)
	if err != nil {
		return peopleError("check guardian visibility", err)
	}
	if !visible {
		return domain.ErrNotFound
	}
	*out = saved
	return nil
}
