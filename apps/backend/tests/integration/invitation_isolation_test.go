//go:build integration

package integration

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/auth"
)

// TestInvitationIsolation checks AC-010 and AC-020 with forced row security.
func TestInvitationIsolation(t *testing.T) {
	t.Parallel()
	d := pg.NewDatabase(t)
	ctx := t.Context()
	migrate(t, d.OwnerURL, auth.Module)
	pool, err := pgxpool.New(ctx, d.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	first, second := value.NewID(), value.NewID()
	digest := sha256.Sum256([]byte("synthetic invitation"))
	id := value.NewID()
	scope := tenancy.With(ctx, tenancy.Scope{Unit: first, Write: true})
	if err := db.InTenantBatch(scope, pool, func(b *pgx.Batch) {
		b.Queue(`INSERT INTO auth.invitation(id,purpose,staff_id,email,roles,token_hash,expires_at,invited_by,create_key)
 VALUES ($1,'new_account',$2,'invite@example.test','{treasurer}',$3,now()+interval '168 hours',$4,'issue')`, id, value.NewID(), digest[:], value.NewID())
	}); err != nil {
		t.Fatal(err)
	}
	foreign := tenancy.With(ctx, tenancy.Scope{Unit: second, Write: true})
	if err := db.InTenantBatch(foreign, pool, func(b *pgx.Batch) {
		for _, q := range []string{`SELECT count(*) FROM auth.invitation`, `WITH revoked AS (UPDATE auth.invitation SET status='revoked' RETURNING id) SELECT count(*) FROM revoked`} {
			b.Queue(q).QueryRow(func(row pgx.Row) error {
				var n int
				if err := row.Scan(&n); err != nil {
					return err
				}
				if n != 0 {
					t.Error("foreign unit reached invitation")
				}
				return nil
			})
		}
	}); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		token string
		want  int
	}{{"", 0}, {"ab", 0}, {hex.EncodeToString(digest[:]), 1}} {
		err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, "SELECT set_config('auth.token_hash',$1,true)", tc.token); err != nil {
				return err
			}
			var n int
			if err := tx.QueryRow(ctx, "SELECT count(*) FROM auth.invitation WHERE id=$1", id).Scan(&n); err != nil {
				return err
			}
			if n != tc.want {
				t.Errorf("invitation count %d want %d", n, tc.want)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
