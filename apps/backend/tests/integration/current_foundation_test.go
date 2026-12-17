//go:build integration

package integration

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// TestCurrentFoundation proves tenancy.current_foundation() follows the
// request's scope: a tenant batch sets it from the scope, a read-only scope
// keeps it, a scope without a foundation leaves it null, and a console batch
// clears it. Null is what keeps foundation-scoped policies closed (spec 0032 T5).
func TestCurrentFoundation(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL)

	app, err := pgxpool.New(ctx, d.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Close)
	console, err := pgxpool.New(ctx, d.ConsoleURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(console.Close)

	// read queues the function after the scope and returns its value, "" for null.
	read := func(batch func(context.Context, db.Batcher, func(*pgx.Batch)) error, c context.Context, conn db.Batcher) string {
		t.Helper()
		var got *string
		if err := batch(c, conn, func(b *pgx.Batch) {
			b.Queue(`SELECT tenancy.current_foundation()::text`).QueryRow(func(r pgx.Row) error { return r.Scan(&got) })
		}); err != nil {
			t.Fatal(err)
		}
		if got == nil {
			return ""
		}
		return *got
	}

	foundation, unit := value.NewID(), value.NewID()
	for _, tc := range []struct {
		name  string
		scope tenancy.Scope
		want  string
	}{
		{"writing scope", tenancy.Scope{Subject: "operator", Unit: unit, Foundation: foundation, Write: true}, foundation.String()},
		{"read-only scope keeps its foundation", tenancy.Scope{Subject: "board", Unit: unit, Foundation: foundation}, foundation.String()},
		{"no foundation is null", tenancy.Scope{Subject: "operator", Unit: unit, Write: true}, ""},
	} {
		if got := read(db.InTenantBatch, tenancy.With(ctx, tc.scope), app); got != tc.want {
			t.Errorf("%s: current_foundation() = %q, want %q", tc.name, got, tc.want)
		}
	}

	// A console batch on a pooled connection that last served a foundation sees none.
	conn, err := console.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, `SELECT set_config('app.foundation_id', $1, false)`, foundation.String()); err != nil {
		t.Fatal(err)
	}
	if got := read(db.InConsoleBatch, tenancy.WithConsole(ctx), conn); got != "" {
		t.Errorf("console batch: current_foundation() = %q, want null", got)
	}
}
