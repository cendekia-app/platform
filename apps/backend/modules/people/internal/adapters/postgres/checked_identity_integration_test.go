//go:build integration

package postgres_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

func TestCheckedIdentityHeldUntilCommit(t *testing.T) {
	t.Parallel()
	a := newPeopleAPI(t, value.NewID(), true)
	child := a.createChild("A1")
	ctx := tenancy.With(t.Context(), tenancy.Scope{Unit: a.unit, Write: true})
	pool, err := db.OpenPool(ctx, a.d.AppURL, "people", 2)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	expected := strings.Repeat("0", 10)
	if err := db.InTenantTx(ctx, pool, "prepare checked identity", func(tx db.TenantTx) error {
		_, err := tx.Exec(ctx, `UPDATE people.student SET nisn=$2 WHERE id=$1`, child, expected)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	correct := func() error {
		return db.InTenantTx(ctx, pool, "lock pupil for correction", func(tx db.TenantTx) error {
			var id value.ID
			return tx.QueryRow(ctx, `SELECT id FROM people.student WHERE id=$1 FOR NO KEY UPDATE NOWAIT`, child).Scan(&id)
		})
	}
	if err := db.InTenantTx(ctx, pool, "hold match", func(tx db.TenantTx) error {
		match, err := people.MatchCheckedNISN(ctx, tx, child, expected)
		if err != nil {
			return err
		}
		if !match {
			t.Fatal("expected a checked match")
		}
		var blocked *pgconn.PgError
		if err := correct(); !errors.As(err, &blocked) || blocked.Code != "55P03" {
			t.Fatal("correction did not wait for the matching transaction")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := correct(); err != nil {
		t.Fatal(err)
	}
}
