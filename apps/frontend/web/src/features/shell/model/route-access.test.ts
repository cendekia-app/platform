import { describe, expect, it } from "vitest";

import type { UnitEntitlement } from "./entitlements";
import type { Access } from "./lenses";
import { isGatedRoute, routeAccess } from "./route-access";

const finance = (over: Partial<UnitEntitlement> = {}): UnitEntitlement => ({
  module: "finance",
  state: "active",
  ...over,
});
const depositor: Access = {
  roles: ["treasurer"],
  readOnly: false,
  permissions: [{ key: "finance.deposit.create", relation: "all" }],
};
const nobody: Access = { roles: [], readOnly: false, permissions: [] };
const context = (entitlements: UnitEntitlement[], access = depositor, enabled = true) => ({
  entitlements,
  flags: [{ key: "finance.teller_deposit", enabled }],
  access,
});

describe("routeAccess", () => {
  it.each([
    ["a listed page", "/finance/savings", context([finance()]), "open"],
    [
      "a lapsed module's page",
      "/finance/savings",
      context([finance({ state: "read_only" })]),
      "open",
    ],
    [
      "a module that is off",
      "/finance/savings",
      context([finance({ state: "not_active" })]),
      "module-not-active",
    ],
    ["a module the unit never had", "/finance/savings", context([]), "module-not-active"],
    [
      "a part the unit did not buy",
      "/finance/savings",
      context([finance({ parts: ["fees"] })]),
      "module-not-active",
    ],
    ["a page without a lens", "/finance/savings", context([finance()], nobody), "forbidden"],
    [
      "a flow not released",
      "/teller-desk/deposit",
      context([finance()], depositor, false),
      "not-found",
    ],
    ["a released flow", "/teller-desk/deposit", context([finance()]), "open"],
    ["Beranda, outside the catalogue", "/", context([], nobody), "open"],
    [
      "a topic dashboard whose module is bought",
      "/dashboards/savings",
      context([finance()]),
      "open",
    ],
    [
      "a topic dashboard whose module is off",
      "/dashboards/savings",
      context([finance({ state: "not_active" })]),
      "module-not-active",
    ],
    [
      "a topic dashboard the unit never bought",
      "/dashboards/library",
      context([]),
      "module-not-active",
    ],
    ["a shared Beranda page", "/tasks", context([], nobody), "open"],
  ] as const)("%s", (_, route, ctx, access) => {
    expect(routeAccess(route, ctx)).toBe(access);
  });
});

describe("isGatedRoute", () => {
  it("gates catalogue pages and topic dashboards, not the dashboard or shared pages", () => {
    expect(isGatedRoute("/finance/savings")).toBe(true);
    expect(isGatedRoute("/dashboards/savings")).toBe(true);
    expect(isGatedRoute("/help/questions/$questionId")).toBe(true);
    expect(isGatedRoute("/helper")).toBe(false);
    expect(isGatedRoute("/")).toBe(false);
    expect(isGatedRoute("/tasks")).toBe(false);
  });
});
