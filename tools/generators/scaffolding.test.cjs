// Tests for the Cendekia generators: node --test tools/generators/scaffolding.test.cjs
const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const { test } = require("node:test");
const { createTreeWithEmptyWorkspace } = require("@nx/devkit/testing");

const root = path.resolve(__dirname, "../..");
const API = "apps/backend";

const GO = "github.com/cendekia-app/platform/apps/backend";
const CATALOG = `// Package modules lists every module the backend loads.
package modules

import (
\t"go.uber.org/fx"

\t"${GO}/kernel/app"
\t"${GO}/modules/finance"
\t"${GO}/modules/org"
)

// Catalog is every module, platform and foundation first.
var Catalog = []app.Unit{
\torg.Module,
\tfinance.Module,
}

// All loads every module in the catalog.
var All = fx.Options(func() []fx.Option {
\topts := make([]fx.Option, len(Catalog))
\tfor i, u := range Catalog {
\t\topts[i] = u
\t}
\treturn opts
}()...)
`;

/** A workspace tree seeded with the real files the generators read. */
function workspace() {
  const tree = createTreeWithEmptyWorkspace();
  for (const f of [
    `${API}/modules/finance/module.go`,
    `${API}/modules/org/module.go`,
    `${API}/modules/finance/migrations/0001_init.sql`,
    "packages/i18n/project.inlang/settings.json",
    "docs/adrs/README.md",
    "docs/adrs/template.md",
    "docs/adrs/0001-record-architecture-decisions.md",
    "docs/specs/README.md",
    "docs/specs/template.md",
    "docs/runbooks/README.md",
    "docs/runbooks/template.md",
  ]) {
    tree.write(f, fs.readFileSync(path.join(root, f), "utf-8"));
  }
  // A fixed catalog, so the tests do not change as real modules are added.
  tree.write(`${API}/modules/catalog.go`, CATALOG);
  return tree;
}

const run = async (gen, tree, opts) => (await require(gen)(tree, opts))?.();
const quiet = (fn) => async () => {
  const log = console.log;
  console.log = () => {};
  try {
    await fn();
  } finally {
    console.log = log;
  }
};

test(
  "module: writes only module.go with its manifest, says what it owns, and registers it in the catalog",
  quiet(async () => {
    const tree = workspace();
    await run("./module/generator.cjs", tree, {
      name: "attendance",
      description: "owns daily attendance records and their corrections",
    });
    assert.deepEqual(tree.children(`${API}/modules/attendance`), ["module.go"]);
    const mod = tree.read(`${API}/modules/attendance/module.go`, "utf-8");
    assert.match(
      mod,
      /^\/\/ Package attendance owns daily attendance records and their corrections\.\n/,
    );
    assert.match(mod, /app\.Manifest\{Name: Name, Kind: app\.Daily\}/);
    const catalog = tree.read(`${API}/modules/catalog.go`, "utf-8");
    assert.match(
      catalog,
      /"github\.com\/cendekia-app\/platform\/apps\/backend\/modules\/attendance"/,
    );
    assert.match(catalog, /\tfinance\.Module,\n\tattendance\.Module,\n\}/);
    await assert.rejects(
      run("./module/generator.cjs", tree, { name: "grading" }),
      /Say what the module owns/,
    );
  }),
);

test(
  "module: platform and foundation modules are registered before daily modules",
  quiet(async () => {
    const tree = workspace();
    await run("./module/generator.cjs", tree, {
      name: "sample",
      kind: "foundation",
      description: "owns a sample for this test",
    });
    assert.match(
      tree.read(`${API}/modules/catalog.go`, "utf-8"),
      /\tsample\.Module,\n\tfinance\.Module,/,
    );
    await assert.rejects(
      run("./module/generator.cjs", tree, {
        name: "other",
        kind: "free",
        description: "owns nothing yet",
      }),
      /--kind must be one of/,
    );
  }),
);

test(
  "module: the description becomes a wrapped, unescaped package comment",
  quiet(async () => {
    const tree = workspace();
    await run("./module/generator.cjs", tree, {
      name: "boarding",
      kind: "pack",
      description:
        "owns boarding life: dormitories and rooms, caretakers, leave permits, prayer attendance and the health post's records",
    });
    const boarding = tree.read(`${API}/modules/boarding/module.go`, "utf-8");
    assert.ok(boarding.includes("post's records."), "descriptions are not HTML-escaped");
    for (const l of boarding.split("\n")) assert.ok(l.length <= 120, `line over 120 columns: ${l}`);
  }),
);

test("module: rejects names that are not one safe lowercase word, and duplicates", async () => {
  const tree = workspace();
  await assert.rejects(
    run("./module/generator.cjs", tree, {
      name: "Student-Affairs",
      description: "owns student affairs",
    }),
    /one lowercase word/,
  );
  await assert.rejects(
    run("./module/generator.cjs", tree, { name: "http", description: "owns nothing at all" }),
    /clashes/,
  );
  await assert.rejects(
    run("./module/generator.cjs", tree, { name: "org", description: "owns the organisation tree" }),
    /already exists/,
  );
});

test(
  "resource: adds every layer with the module's import path",
  quiet(async () => {
    const tree = workspace();
    await run("./resource/generator.cjs", tree, {
      name: "collective-withdrawal",
      module: "finance",
    });
    const internal = `${API}/modules/finance/internal`;
    const uc = tree.read(`${internal}/application/collective_withdrawal.go`, "utf-8");
    assert.match(uc, /type CollectiveWithdrawalRepository interface/);
    assert.match(uc, /backend\/modules\/finance\/internal\/domain"/);
    assert.ok(tree.exists(`${internal}/domain/collective_withdrawal.go`));
    assert.ok(tree.exists(`${internal}/application/collective_withdrawal_test.go`));
    assert.match(
      tree.read(`${internal}/adapters/http/collective_withdrawal.go`, "utf-8"),
      /Path: "\/collective-withdrawals\/\{id\}"/,
    );
    await assert.rejects(
      run("./resource/generator.cjs", tree, { name: "x", module: "nope" }),
      /not found/,
    );
  }),
);

test(
  "migration: numbers after the last file; --table writes RLS, policy and grant",
  quiet(async () => {
    const tree = workspace();
    await run("./migration/generator.cjs", tree, {
      description: "Add withdrawal",
      module: "finance",
      table: "withdrawal",
    });
    const sql = tree.read(`${API}/modules/finance/migrations/0002_add_withdrawal.sql`, "utf-8");
    for (const s of [
      "-- +goose Up",
      "FORCE ROW LEVEL SECURITY",
      "CREATE POLICY withdrawal_tenant",
      "TO cendekia_app",
      "-- +goose Down",
    ]) {
      assert.ok(sql.includes(s), s);
    }
    assert.ok(sql.includes("unit_id    uuid NOT NULL DEFAULT tenancy.current_unit()"));
    assert.ok(!sql.includes("GRANT USAGE"), "only a module's first migration grants the schema");
    assert.match(
      tree.read(`${API}/tests/integration/withdrawal_isolation_test.go`, "utf-8"),
      /func TestWithdrawalIsolation\(t \*testing\.T\)[\s\S]*migrate\(t, d\.OwnerURL, finance\.Module\)/,
    );
    await run("./migration/generator.cjs", tree, { description: "backfill", module: "finance" });
    assert.ok(tree.exists(`${API}/modules/finance/migrations/0003_backfill.sql`));
  }),
);

test(
  "migration: a new module's first table grants its schema and is wired into module.go",
  quiet(async () => {
    const tree = workspace();
    await run("./module/generator.cjs", tree, {
      name: "attendance",
      description: "owns attendance",
    });
    await run("./migration/generator.cjs", tree, {
      description: "init",
      module: "attendance",
      table: "attendance_record",
    });
    const sql = tree.read(`${API}/modules/attendance/migrations/0001_init.sql`, "utf-8");
    assert.ok(sql.includes("GRANT USAGE ON SCHEMA attendance TO cendekia_app;"));
    const mod = tree.read(`${API}/modules/attendance/module.go`, "utf-8");
    assert.match(mod, /\/\/go:embed migrations\/\*\.sql\nvar migrations embed\.FS/);
    assert.match(
      mod,
      /app\.Module\(app\.Manifest\{Name: Name, Kind: app\.Daily\},\n\tapp\.ProvideMigrations\(Name, migrations\),\n\)/,
    );
  }),
);

test(
  "adapter and feature: an adapter client; a feature with its first screen, route and copy",
  quiet(async () => {
    const tree = workspace();
    await run("./adapter/generator.cjs", tree, { name: "xendit", system: "Xendit" });
    assert.match(
      tree.read(`${API}/adapters/xendit/client.go`, "utf-8"),
      /^\/\/ Package xendit integrates with Xendit/,
    );
    await run("./feature/generator.cjs", tree, {
      name: "student-affairs",
      route: "/affairs/cases",
      title: "Kesiswaan",
      description: "Catatan kesiswaan murid.",
    });
    const web = "apps/frontend/web";
    assert.match(
      tree.read(`${web}/src/features/student-affairs/index.ts`, "utf-8"),
      /export \{ StudentAffairsPage \} from ["']\.\/components\/student-affairs-page["']/,
    );
    assert.match(
      tree.read(`${web}/src/features/student-affairs/components/student-affairs-page.tsx`, "utf-8"),
      /m\.student_affairs_title\(\)/,
    );
    assert.match(
      tree.read(`${web}/src/app/routes/affairs/cases.tsx`, "utf-8"),
      /createFileRoute\(["']\/affairs\/cases["']\)/,
    );
    const locales = "packages/i18n/src/locales";
    assert.equal(
      JSON.parse(tree.read(`${locales}/id/student-affairs.json`, "utf-8")).student_affairs_title,
      "Kesiswaan",
    );
    assert.deepEqual(
      Object.keys(JSON.parse(tree.read(`${locales}/en/student-affairs.json`, "utf-8"))),
      ["$schema"],
    );
    assert.ok(
      JSON.parse(tree.read("packages/i18n/project.inlang/settings.json", "utf-8"))[
        "plugin.inlang.messageFormat"
      ].pathPattern.includes("./src/locales/{locale}/student-affairs.json"),
    );
  }),
);

test(
  "adr, spec and runbook: next number, filled header, index row",
  quiet(async () => {
    const tree = workspace();
    await run("./doc/adr.cjs", tree, { title: "Use Valkey for sessions" });
    const adrs = tree
      .children("docs/adrs")
      .filter((f) => /^\d{4}-/.test(f))
      .toSorted();
    const adr = adrs.at(-1);
    assert.match(adr, /-use-valkey-for-sessions\.md$/);
    assert.match(
      tree.read(`docs/adrs/${adr}`, "utf-8"),
      /^# \d{4}\. Use Valkey for sessions\n[\s\S]*- Status: Proposed/,
    );
    assert.ok(tree.read("docs/adrs/README.md", "utf-8").includes(`(${adr})`));

    await run("./doc/spec.cjs", tree, { title: "Student fees" });
    assert.match(
      tree.read("docs/specs/0001-student-fees.md", "utf-8"),
      /^# 0001\. Student fees\n[\s\S]*^Status: Draft$/m,
    );
    assert.ok(
      tree.read("docs/specs/README.md", "utf-8").includes("[Student fees](0001-student-fees.md)"),
    );

    await run("./doc/runbook.cjs", tree, { title: "Restore from backup" });
    assert.match(
      tree.read("docs/runbooks/restore-from-backup.md", "utf-8"),
      /^# Restore from backup/,
    );
    assert.ok(tree.read("docs/runbooks/README.md", "utf-8").includes("(restore-from-backup.md)"));
  }),
);
