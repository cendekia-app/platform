//go:build integration

package integration

import (
	"errors"
	"io/fs"
	"log/slog"
	"slices"
	"testing"
	"testing/fstest"

	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
)

// TestAccountScopes proves spec 0005 AC-013 and spec 0003 AC-014 against
// forced RLS, including the old subject writer during the migration.
func TestAccountScopes(t *testing.T) {
	t.Parallel()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, access.Module)
	var resolver tenancy.Resolver
	var foundations access.FoundationMemberships
	var mfa access.MFARequirements
	a := fx.New(app.Kernel(t.Context(), testConfig(d.AppURL), slog.New(slog.DiscardHandler)), access.Module, fx.Populate(&resolver, &foundations, &mfa))
	if err := a.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = a.Stop(t.Context()) })
	account, foundation := value.NewID(), value.NewID()
	ctx := tenancy.WithSubject(t.Context(), account.String())
	units := []value.ID{value.NewID(), value.NewID(), value.NewID()}
	for i, role := range []string{"principal", "foundation_board", "foundation_board"} {
		if _, err := d.Owner.Exec(ctx, `INSERT INTO access.membership(unit_id, account_id, foundation_id)
 VALUES ($1,$2,$3)`, units[i], account, foundation); err != nil {
			t.Fatal(err)
		}
		if _, err := d.Owner.Exec(ctx, `INSERT INTO access.membership_role(unit_id,subject,role) VALUES ($1,$2,$3)`, units[i], account.String(), role); err != nil {
			t.Fatal(err)
		}
		s, err := resolver.Resolve(ctx, account.String(), units[i])
		if err != nil || s.Write != (i == 0) || s.Foundation != foundation {
			t.Fatalf("scope %d = %+v, %v", i, s, err)
		}
	}
	got, err := foundations.FoundationUnits(ctx, account, foundation)
	if err != nil || !slices.Equal(got, units) {
		t.Fatalf("units = %v, %v", got, err)
	}
	if _, err = foundations.FoundationUnits(ctx, value.NewID(), foundation); !errors.Is(err, tenancy.ErrForbidden) {
		t.Fatalf("foreign account: %v", err)
	}
	if _, err = foundations.FoundationUnits(ctx, account, value.NewID()); !errors.Is(err, tenancy.ErrForbidden) {
		t.Fatalf("foreign foundation: %v", err)
	}
	checkMFA := func(want bool) {
		t.Helper()
		if required, err := mfa.RequiresMFA(ctx, account); err != nil || required != want {
			t.Fatalf("requires MFA = %v, %v, want %v", required, err, want)
		}
	}
	checkMFA(false)
	if _, err = d.Owner.Exec(ctx, `INSERT INTO access.membership_role(unit_id,account_id,role) VALUES ($1,$2,'treasurer')`, units[0], account); err != nil {
		t.Fatal(err)
	}
	checkMFA(true)
	if _, err = d.Owner.Exec(ctx, `UPDATE access.membership SET status='revoked',revoked_at=now() WHERE unit_id=$1`, units[0]); err != nil {
		t.Fatal(err)
	}
	checkMFA(false)
	if _, err = resolver.Resolve(tenancy.WithFresh(ctx), account.String(), units[0]); !errors.Is(err, tenancy.ErrForbidden) {
		t.Fatalf("revoked membership: %v", err)
	}
	got, err = foundations.FoundationUnits(ctx, account, foundation)
	if err != nil || !slices.Equal(got, units[1:]) {
		t.Fatalf("remaining units = %v, %v", got, err)
	}
}

// TestMembershipBackfill upgrades a populated schema without assigning an
// opaque legacy subject to an unrelated account.
func TestMembershipBackfill(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL)
	var all app.MigrationsIn
	a := fx.New(fx.NopLogger, access.Module, fx.Populate(&all))
	if err := a.Err(); err != nil {
		t.Fatal(err)
	}
	old := fstest.MapFS{}
	for _, name := range []string{"0001_membership.sql", "0002_membership_role.sql"} {
		data, err := fs.ReadFile(all.All[0].FS, name)
		if err != nil {
			t.Fatal(err)
		}
		old[name] = &fstest.MapFile{Data: data}
	}
	if err := db.Migrate(ctx, d.OwnerURL, access.Name, old); err != nil {
		t.Fatal(err)
	}
	unit, account := value.NewID(), value.NewID()
	if _, err := d.Owner.Exec(ctx, `INSERT INTO access.membership(unit_id,subject) VALUES ($1,$2),($1,'legacy')`, unit, account.String()); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Owner.Exec(ctx, `INSERT INTO access.membership_role(unit_id,subject,role)
 SELECT unit_id,subject,'principal' FROM access.membership`); err != nil {
		t.Fatal(err)
	}
	migrate(t, d.OwnerURL, access.Module)
	var linked, legacy int
	err := d.Owner.QueryRow(ctx, `SELECT count(*) FILTER (WHERE m.account_id=$1 AND r.account_id=$1),
 count(*) FILTER (WHERE m.subject='legacy' AND m.account_id IS NULL AND r.account_id IS NULL)
 FROM access.membership m JOIN access.membership_role r USING (unit_id, subject)`, account).Scan(&linked, &legacy)
	if err != nil || linked != 1 || legacy != 1 {
		t.Fatalf("linked=%d legacy=%d err=%v", linked, legacy, err)
	}
}
