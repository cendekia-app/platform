import { describe, expect, it } from "vitest";

import { sections } from "~/features/shell/model/catalogue";

import { scenario } from "./scenario";
import { accessOf, createDemoShell, entitlementsOf } from "./shell";
import { createDemoStore } from "./store";

const unit = (modules: Record<string, string[]>) => ({
  id: "u",
  key: "sd",
  name: "SD Contoh",
  level: "sd" as const,
  modules,
});

describe("entitlementsOf", () => {
  it.each([
    ["a module without parts", [{ core: [] }], [{ module: "core", state: "active" }]],
    [
      "the parts one unit bought",
      [{ finance: ["fees"] }],
      [{ module: "finance", state: "active", parts: ["fees"] }],
    ],
    [
      "the parts any unit bought",
      [{ finance: ["fees"] }, { finance: ["savings"] }],
      [{ module: "finance", state: "active", parts: ["fees", "savings"] }],
    ],
    ["no module without units", [], []],
  ])("lists %s", (_, modules, rows) => {
    expect(entitlementsOf(modules.map(unit))).toEqual(rows);
  });
});

describe("createDemoShell", () => {
  const store = createDemoStore(scenario.tenants[0]!);
  const shell = createDemoShell(store);

  it("offers the foundation and every unit to its administrator", async () => {
    const workspace = await shell.getWorkspace();
    expect(workspace.foundation).toBe(scenario.tenants[0]!.foundation);
    expect(workspace.units.map((u) => u.name)).toEqual(
      scenario.tenants[0]!.units.map((u) => u.name),
    );
    expect(workspace.acrossUnits).toBe(true);
  });

  it("adds the foundation's own Yayasan module to the overview only", async () => {
    const overview = (await shell.getContext(null)).entitlements.map((e) => e.module);
    const [tk] = store.read().units;
    const unitModules = (await shell.getContext(tk!.id)).entitlements.map((e) => e.module);
    expect(overview).toContain("consolidation");
    expect(unitModules).not.toContain("consolidation");
  });

  it("answers one unit's own modules", async () => {
    const [tk] = store.read().units;
    const { entitlements } = await shell.getContext(tk!.id);
    expect(entitlements.map((e) => e.module)).toEqual(Object.keys(tk!.modules));
  });
});

const resources = (unitId: string | null) =>
  new Set(accessOf(unitId).permissions.map((p) => p.key.replace(/\.create$/, "")));
const permissionOf = (id: string) => sections.find((s) => s.id === id)!.features[0]!.permission;

describe("accessOf", () => {
  it("opens the foundation's own pages and its people at the foundation tier, not a unit's daily work", () => {
    const tier = resources(null);
    expect(tier.has(permissionOf("foundation-org"))).toBe(true);
    expect(tier.has(permissionOf("people-data"))).toBe(true);
    expect(tier.has(permissionOf("billing"))).toBe(false);
  });

  it("opens every page a unit runs inside one unit, and never the foundation's", () => {
    const unitPages = resources("u");
    expect(unitPages.has(permissionOf("billing"))).toBe(true);
    expect(unitPages.has(permissionOf("foundation-org"))).toBe(false);
  });

  it("lets the superadmin read and act on the custody desk and the savings tasks inside a unit", () => {
    const keys = accessOf("u").permissions.map((p) => p.key);
    expect(keys).toEqual(
      expect.arrayContaining([
        "finance.custody.read",
        "finance.task.read",
        "finance.handover.create",
        "finance.cash_transfer.create",
        "finance.shortage.settle",
        "finance.bank_account.create",
      ]),
    );
  });

  it("is a superadmin's in every scope", () => {
    expect(accessOf(null).roles).toEqual(["superadmin"]);
  });
});
