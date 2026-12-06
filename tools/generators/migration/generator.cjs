// pnpm new:migration <description> --module=<module> [--table=<table>]
// Adds the next goose migration to a module. With --table it writes a tenant table (unit_id filled from the
// request's scope, row-level security, the tenancy policy and the cendekia_app grant, ADR 0006) and its isolation
// test in tests/integration. A module's first migration also grants the schema and is wired into module.go.
const { formatFiles } = require("@nx/devkit");
const { API, findModule, nextNumber, slug } = require("../lib.cjs");

function tenantTable(schema, table, first) {
  return `-- +goose Up
CREATE TABLE ${table} (
    id         uuid PRIMARY KEY,
    unit_id    uuid NOT NULL DEFAULT tenancy.current_unit(),
    created_at timestamptz NOT NULL DEFAULT now()
);
-- Natural keys are unique per unit: UNIQUE (unit_id, <key>). Indexes lead with unit_id.
CREATE INDEX ${table}_unit_id_idx ON ${table} (unit_id);

ALTER TABLE ${table} ENABLE ROW LEVEL SECURITY;
ALTER TABLE ${table} FORCE ROW LEVEL SECURITY;
CREATE POLICY ${table}_tenant ON ${table}
    USING (unit_id = (SELECT tenancy.current_unit()) OR unit_id = ANY ((SELECT tenancy.readable_units())::uuid[]))
    WITH CHECK (unit_id = (SELECT tenancy.current_unit()));
${first ? `GRANT USAGE ON SCHEMA ${schema} TO cendekia_app;\n` : ""}GRANT SELECT, INSERT, UPDATE ON ${table} TO cendekia_app;

-- +goose Down
DROP TABLE ${table};
${first ? `REVOKE USAGE ON SCHEMA ${schema} FROM cendekia_app;\n` : ""}`;
}

const blank = (schema, first) => `-- +goose Up
-- Expand first: add columns as NULL or with a default, backfill in batches, and drop
-- old columns only in a later release (expand-contract).
${first ? `GRANT USAGE ON SCHEMA ${schema} TO cendekia_app;\n` : ""}
-- +goose Down
${first ? `REVOKE USAGE ON SCHEMA ${schema} FROM cendekia_app;\n` : ""}`;

function isolationTest(module, table) {
  const fn = table
    .split("_")
    .map((w) => w[0].toUpperCase() + w.slice(1))
    .join("");
  return `//go:build integration

package integration

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/${module}"
)

// Test${fn}Isolation proves another unit can neither read nor write ${module}.${table}.
func Test${fn}Isolation(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL, ${module}.Module)
	app, err := pgxpool.New(ctx, d.AppURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Close)
	unitA, unitB := value.NewID(), value.NewID()

	// asUnit runs stmt as the application role, writing to unit; it returns the
	// rows the unit then sees and the statement's error.
	asUnit := func(unit value.ID, stmt string, args ...any) (int, error) {
		t.Helper()
		tx, err := app.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback(ctx) }()
		if _, err := tx.Exec(ctx, \`SELECT set_config('app.unit_id', $1, true)\`, unit.String()); err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, stmt, args...); err != nil {
			return 0, err
		}
		var n int
		if err := tx.QueryRow(ctx, \`SELECT count(*) FROM ${module}.${table}\`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n, tx.Commit(ctx)
	}

	if n, err := asUnit(unitA, \`INSERT INTO ${module}.${table} (id) VALUES ($1)\`, value.NewID()); err != nil || n != 1 {
		t.Fatalf("unit A writing its own row: %d rows, %v", n, err)
	}
	if n, err := asUnit(unitB, \`SELECT 1\`); err != nil || n != 0 {
		t.Fatalf("unit B sees %d of unit A's rows (%v), want 0", n, err)
	}
	if _, err := asUnit(unitB, \`INSERT INTO ${module}.${table} (id, unit_id) VALUES ($1, $2)\`, value.NewID(), unitA); err == nil {
		t.Fatal("unit B wrote a row into unit A")
	}
}
`;
}

/** Wires a module's first migrations into its module.go, if module.go has the shape new:module writes. */
function wireMigrations(tree, dir) {
  const file = `${dir}/module.go`;
  let src = tree.read(file, "utf-8");
  if (src.includes("ProvideMigrations")) return true;
  const bare = /var Module = app\.Module\((app\.Manifest\{[^}]*\})\)/.exec(src)?.[0];
  if (!bare || !src.includes('import "github.com/')) return false;
  src = src
    .replace(
      /import "(github\.com\/[^"]+\/kernel\/app)"/,
      'import (\n\t"embed"\n\n\t"$1"\n)\n\n//go:embed migrations/*.sql\nvar migrations embed.FS',
    )
    .replace(bare, bare.replace(/\)$/, ",\n\tapp.ProvideMigrations(Name, migrations),\n)"));
  tree.write(file, src);
  return true;
}

/** @param {import("@nx/devkit").Tree} tree */
module.exports = async function migrationGenerator(tree, options) {
  const { description, module, table } = options;
  if (table && !/^[a-z][a-z0-9_]*$/.test(table))
    throw new Error("The table name must be lowercase snake_case.");
  const { dir } = findModule(tree, module);
  const migrations = `${dir}/migrations`;
  const number = nextNumber(tree, migrations);
  const first = number === "0001";
  const file = `${migrations}/${number}_${slug(description, "_")}.sql`;
  tree.write(file, table ? tenantTable(module, table, first) : blank(module, first));
  const wired = wireMigrations(tree, dir);
  const test = table && `${API}/tests/integration/${table}_isolation_test.go`;
  if (test && !tree.exists(test)) tree.write(test, isolationTest(module, table));
  await formatFiles(tree);
  return () => {
    console.log(`\nCreated ${file}${test ? ` and ${test}` : ""}.`);
    if (!wired)
      console.log(`  ! Add app.ProvideMigrations(Name, migrations) to ${dir}/module.go by hand.`);
    console.log(
      "Next: pnpm nx run backend:migrate, pnpm nx run backend:test-integration, then pnpm gen if sqlc reads it.",
    );
  };
};
