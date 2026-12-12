import { describe, expect, it } from "vitest";

import { scenario } from "./scenario";
import { createDemoShell, entitlementsOf } from "./shell";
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

  it("answers one unit's own modules", async () => {
    const [tk] = store.read().units;
    const { entitlements } = await shell.getContext(tk!.id);
    expect(entitlements.map((e) => e.module)).toEqual(Object.keys(tk!.modules));
  });
});
