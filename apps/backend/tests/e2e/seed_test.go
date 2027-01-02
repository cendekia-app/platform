//go:build e2e

package e2e

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func runJobRaw(t *testing.T, env []string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), filepath.Join(bin, "job"), args...)
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func assertNoOrgRows(t *testing.T, owner *pgxpool.Pool) {
	t.Helper()
	var n int
	if err := owner.QueryRow(t.Context(), `SELECT count(*) FROM org.foundation`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("expected 0 foundations written, got %d (%v)", n, err)
	}
}

func TestSeedRefusals(t *testing.T) {
	t.Parallel()

	t.Run("AC-018: APP_ENV unset refuses and writes nothing", func(t *testing.T) {
		t.Parallel()
		d := pg.NewDatabase(t)
		job(t, []string{"DATABASE_URL=" + d.OwnerURL}, "migrate")

		out, err := runJobRaw(t, []string{"DATABASE_URL=" + d.OwnerURL}, "seed")
		if err == nil {
			t.Fatalf("expected non-zero exit when APP_ENV is unset, got success: %s", out)
		}
		if !strings.Contains(out, "APP_ENV") {
			t.Errorf("expected output to name APP_ENV check, got: %s", out)
		}
		assertNoOrgRows(t, d.Owner)
	})

	t.Run("AC-015: APP_ENV=production refuses and writes nothing", func(t *testing.T) {
		t.Parallel()
		d := pg.NewDatabase(t)
		job(t, []string{"DATABASE_URL=" + d.OwnerURL}, "migrate")

		out, err := runJobRaw(t, []string{"APP_ENV=production", "DATABASE_URL=" + d.OwnerURL}, "seed")
		if err == nil {
			t.Fatalf("expected non-zero exit for APP_ENV=production, got success: %s", out)
		}
		if !strings.Contains(out, "production") || !strings.Contains(out, "APP_ENV") {
			t.Errorf("expected output to name APP_ENV=production refusal, got: %s", out)
		}
		assertNoOrgRows(t, d.Owner)
	})

	t.Run("AC-019: unmarked database with session override refuses and names COMMENT ON DATABASE", func(t *testing.T) {
		t.Parallel()
		d := pg.NewDatabase(t)
		job(t, []string{"DATABASE_URL=" + d.OwnerURL}, "migrate")

		overrideURL := d.OwnerURL + "&options=-c%20cendekia.environment%3Dlocal"
		out, err := runJobRaw(t, []string{"APP_ENV=local", "DATABASE_URL=" + overrideURL}, "seed")
		if err == nil {
			t.Fatalf("expected non-zero exit for unmarked database with session override, got success: %s", out)
		}
		if !strings.Contains(out, "COMMENT ON DATABASE") {
			t.Errorf("expected output to suggest owner's COMMENT ON DATABASE for non-Compose DB, got: %s", out)
		}
		if strings.Contains(out, "db:mark") {
			t.Errorf("non-Compose DB should not suggest pnpm db:mark, got: %s", out)
		}
		assertNoOrgRows(t, d.Owner)
	})

	t.Run("AC-019: production-marked database with session override refuses without suggesting mark", func(t *testing.T) {
		t.Parallel()
		d := pg.NewDatabase(t)
		job(t, []string{"DATABASE_URL=" + d.OwnerURL}, "migrate")
		if _, err := d.Owner.Exec(t.Context(), "COMMENT ON DATABASE "+pgx.Identifier{d.Name}.Sanitize()+" IS 'cendekia.environment=production'"); err != nil {
			t.Fatal(err)
		}

		overrideURL := d.OwnerURL + "&options=-c%20cendekia.environment%3Dlocal"
		out, err := runJobRaw(t, []string{"APP_ENV=local", "DATABASE_URL=" + overrideURL}, "seed")
		if err == nil {
			t.Fatalf("expected non-zero exit for production-marked DB, got success: %s", out)
		}
		if !strings.Contains(out, "production") || !strings.Contains(out, "intended database") {
			t.Errorf("expected output to name production marker mismatch and intended database, got: %s", out)
		}
		if strings.Contains(out, "db:mark") || strings.Contains(out, "COMMENT ON DATABASE") {
			t.Errorf("refusal for differing marker must never suggest marking, got: %s", out)
		}
		assertNoOrgRows(t, d.Owner)
	})
}

func TestSeedIdempotent(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	job(t, []string{"DATABASE_URL=" + d.OwnerURL}, "migrate")
	if _, err := d.Owner.Exec(ctx, "COMMENT ON DATABASE "+pgx.Identifier{d.Name}.Sanitize()+" IS 'cendekia.environment=local'"); err != nil {
		t.Fatal(err)
	}

	env := []string{"APP_ENV=local", "LOG_LEVEL=warn", "DATABASE_URL=" + d.OwnerURL}
	if out, err := runJobRaw(t, env, "seed"); err != nil {
		t.Fatalf("first seed failed: %v\n%s", err, out)
	}

	type counts struct {
		agreements, activations                                           int
		foundations, institutions, units, accounts, entries, idem, outbox int
		totalBalance                                                      int64
	}
	snapshot := func() counts {
		t.Helper()
		var c counts
		if err := d.Owner.QueryRow(ctx, `
			SELECT
				(SELECT count(*) FROM entitlement.agreement),
				(SELECT count(*) FROM entitlement.activation),
				(SELECT count(*) FROM org.foundation),
				(SELECT count(*) FROM org.institution),
				(SELECT count(*) FROM org.unit),
				(SELECT count(*) FROM finance.savings_account),
				(SELECT count(*) FROM finance.savings_entry),
				(SELECT count(*) FROM finance.idempotency),
				(SELECT count(*) FROM finance.outbox),
				(SELECT coalesce(sum(balance), 0) FROM finance.savings_account)`).
			Scan(&c.agreements, &c.activations, &c.foundations, &c.institutions, &c.units, &c.accounts, &c.entries, &c.idem, &c.outbox, &c.totalBalance); err != nil {
			t.Fatal(err)
		}
		return c
	}

	first := snapshot()
	if first.agreements != 3 || first.activations != 16 {
		t.Fatalf("unexpected entitlement counts: %+v", first)
	}
	const wantTotalBalance = 7570000 + 50080000 + 33780000 + 29985000 + 7685000 + 31775000 + 28345000
	if first.foundations != 3 || first.institutions != 3 || first.units != 8 {
		t.Fatalf("unexpected org counts after first seed: %+v", first)
	}
	if first.accounts != 2345 || first.totalBalance != wantTotalBalance {
		t.Fatalf("unexpected finance snapshot: %+v, want accounts=2345 totalBalance=%d", first, wantTotalBalance)
	}
	if first.entries == 0 || first.idem == 0 || first.outbox == 0 {
		t.Fatalf("expected non-zero ledger/idempotency/outbox rows: %+v", first)
	}

	if out, err := runJobRaw(t, env, "seed"); err != nil {
		t.Fatalf("second seed failed: %v\n%s", err, out)
	}
	var unit string
	if err := d.Owner.QueryRow(ctx, "SELECT id::text FROM org.unit ORDER BY id LIMIT 1").Scan(&unit); err != nil {
		t.Fatal(err)
	}
	if out, err := runJobRaw(t, env, "seed", "--entitlements", unit); err != nil {
		t.Fatalf("unit seed failed: %v %s", err, out)
	}
	second := snapshot()
	if second != first {
		t.Fatalf("second seed changed database state:\nfirst:  %+v\nsecond: %+v", first, second)
	}
}
