//go:build integration

package integration

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/auth"
)

// TestSessionAccountIsolation checks the pre-tenant identity lookup and its
// transaction boundary as the application login (spec 0003 AC-015, AC-019).
func TestSessionAccountIsolation(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, auth.Module)
	one, two := value.NewID(), value.NewID()
	if _, err := d.Owner.Exec(ctx, `INSERT INTO auth.account(id,clerk_user_id,kind)
 VALUES ($1,'user_one','console'),($2,'user_two','console')`, one, two); err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(ctx, d.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	conn, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	for _, tc := range []struct {
		setting, key string
		want         value.ID
	}{
		{"auth.clerk_user", "user_one", one},
		{"app.subject", two.String(), two},
		{"auth.account_ids", one.String(), one},
	} {
		tx, err := conn.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, "SELECT set_config($1,$2,true)", tc.setting, tc.key); err != nil {
			t.Fatal(err)
		}
		var count int
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM auth.account").Scan(&count); err != nil || count != 1 {
			t.Fatalf("scope %s: count=%d err=%v", tc.setting, count, err)
		}
		var id value.ID
		if err := tx.QueryRow(ctx, "SELECT id FROM auth.account").Scan(&id); err != nil || id != tc.want {
			t.Fatalf("scope %s: wrong account, err=%v", tc.setting, err)
		}
		tag, err := tx.Exec(ctx, "UPDATE auth.account SET version=version+1")
		if err != nil || (tc.setting == "auth.account_ids" && tag.RowsAffected() != 1) || (tc.setting != "auth.account_ids" && tag.RowsAffected() != 0) {
			t.Fatalf("scope %s update %s: %v", tc.setting, tag, err)
		}
		if err := tx.Commit(ctx); err != nil {
			t.Fatal(err)
		}
		if err := conn.QueryRow(ctx, "SELECT count(*) FROM auth.account").Scan(&count); err != nil || count != 0 {
			t.Fatalf("scope leak: count=%d err=%v", count, err)
		}
	}
}
