//go:build integration

package integration

import (
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

// TestTenancyPolicies checks the row-level security contract in SQL, as the
// application role: a transaction writes only its current unit, and reads its
// current unit plus the units listed in app.unit_ids (a foundation reading
// across its units). Without a unit it sees nothing.
func TestTenancyPolicies(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, org.Module, finance.Module)

	foundation, inst := value.NewID(), value.NewID()
	unitA, unitB, unitC := value.NewID(), value.NewID(), value.NewID()
	seed := &pgx.Batch{}
	seed.Queue(`INSERT INTO org.foundation (id, name) VALUES ($1, 'Yayasan Contoh')`, foundation)
	seed.Queue(`INSERT INTO org.institution (id, foundation_id, name) VALUES ($1, $2, 'Lembaga Contoh')`, inst, foundation)
	seed.Queue(`INSERT INTO org.unit (id, institution_id, name, level) VALUES ($1, $4, 'TK', 'tk'), ($2, $4, 'MI', 'mi'), ($3, $4, 'MTs', 'mts')`,
		unitA, unitB, unitC, inst)
	seed.Queue(`INSERT INTO finance.savings_account (id, unit_id, student_id)
		SELECT gen_random_uuid(), u, gen_random_uuid() FROM unnest($1::uuid[]) AS u`, []value.ID{unitA, unitB, unitC})
	if err := d.Owner.SendBatch(ctx, seed).Close(); err != nil {
		t.Fatal(err)
	}
	app, err := pgxpool.New(ctx, d.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Close)

	// as runs fn in a transaction scoped to unit, reading also readable.
	as := func(unit value.ID, readable string, fn func(pgx.Tx) error) error {
		return pgx.BeginFunc(ctx, app, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, `SELECT set_config('app.unit_id', $1, true), set_config('app.unit_ids', $2, true)`,
				unit.String(), readable); err != nil {
				return err
			}
			return fn(tx)
		})
	}
	count := func(tx pgx.Tx, table string) int {
		t.Helper()
		var n int
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM "+table).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	err = as(unitA, "", func(tx pgx.Tx) error {
		if got := count(tx, "finance.savings_account"); got != 1 {
			t.Errorf("unit A alone sees %d accounts, want 1", got)
		}
		if got := count(tx, "org.unit"); got != 1 {
			t.Errorf("unit A alone sees %d units, want 1", got)
		}
		if got := count(tx, "org.foundation"); got != 1 {
			t.Errorf("unit A sees %d foundations, want its own", got)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	err = as(unitA, unitB.String()+","+unitC.String(), func(tx pgx.Tx) error {
		if got := count(tx, "finance.savings_account"); got != 3 {
			t.Errorf("foundation reader sees %d accounts, want 3", got)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	writes := map[string]string{
		"insert into a readable unit": `INSERT INTO finance.savings_account (id, unit_id, student_id) VALUES (gen_random_uuid(), '` + unitB.String() + `', gen_random_uuid())`,
		"update a readable unit":      `UPDATE finance.savings_account SET balance = 1 WHERE unit_id = '` + unitB.String() + `'`,
		"move a row to another unit":  `UPDATE finance.savings_account SET unit_id = '` + unitB.String() + `' WHERE unit_id = '` + unitA.String() + `'`,
	}
	for name, stmt := range writes {
		err := as(unitA, unitB.String(), func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, stmt)
			return err
		})
		if err == nil {
			t.Errorf("%s: want a row-level security error", name)
		}
	}

	err = pgx.BeginFunc(ctx, app, func(tx pgx.Tx) error {
		if got := count(tx, "finance.savings_account"); got != 0 {
			t.Errorf("no unit set: sees %d accounts, want 0", got)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	err = as(unitA, "", func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE finance.savings_entry SET amount = 1`)
		return err
	})
	if err == nil {
		t.Error("savings_entry must be append-only for the application role")
	}
}
