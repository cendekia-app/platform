import { describe, expect, it } from "vitest";

import { router } from "~/app/router";

import { sections } from "./catalogue";
import type { Access } from "./lenses";
import { navigationFor } from "./navigation";
import { keepRouted, systemOf } from "./routed-navigation";

/** Every module active and every page writable, so only the route tree decides what stays. */
const everything = navigationFor({
  entitlements: [...new Set(sections.flatMap((s) => (s.module ? [s.module] : [])))].map(
    (module) => ({ module, state: "active" as const }),
  ),
  flags: [{ key: "finance.teller_deposit", enabled: true }],
  access: {
    roles: ["operator"],
    readOnly: false,
    permissions: sections.flatMap((s) =>
      s.features.map((f) => ({ key: `${f.permission}.create`, relation: "all" as const })),
    ),
  } satisfies Access,
});
const routesOf = (nav: ReturnType<typeof keepRouted>) =>
  nav.flatMap((s) => s.groups.flatMap((g) => g.items.map((i) => i.route)));

describe("keepRouted", () => {
  it("keeps exactly the catalogue pages the generated route tree has", () => {
    const routes = new Set(Object.keys(router.routesByPath));
    const kept = routesOf(keepRouted(everything, routes));

    expect(kept.length).toBeGreaterThan(0);
    expect(kept.every((route) => routes.has(route))).toBe(true);
    const catalogued = new Set<string>(sections.flatMap((s) => s.features.map((f) => f.route)));
    expect(new Set(kept)).toEqual(new Set([...routes].filter((r) => catalogued.has(r))));
  });

  it.each([
    ["no route", [], []],
    ["one route", ["/finance/savings"], ["savings"]],
    ["routes in two systems", ["/finance/savings", "/people-data/students"], ["data", "savings"]],
  ])("drops the systems left empty with %s", (_, routes, systems) => {
    expect(keepRouted(everything, new Set(routes)).map((s) => s.key)).toEqual(systems);
  });

  it("drops a group left empty and keeps the rest of its system", () => {
    const [savings] = keepRouted(everything, new Set(["/finance/savings", "/savings/accounts"]));
    expect(savings?.groups.map((g) => g.items.map((i) => i.route))).toEqual([
      ["/finance/savings"],
      ["/savings/accounts"],
    ]);
  });
});

describe("systemOf", () => {
  const nav = keepRouted(everything, new Set(["/finance/savings", "/people-data/students"]));
  it.each([
    ["/finance/savings", "savings"],
    ["/people-data/students", "data"],
    ["/", undefined],
  ])("finds the system of %s", (route, system) => {
    expect(systemOf(nav, route)?.key).toBe(system);
  });
});
