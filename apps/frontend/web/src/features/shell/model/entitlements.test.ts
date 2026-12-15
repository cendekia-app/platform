import { describe, expect, it } from "vitest";

import { isEntitled, keepEntitled, moduleState, type UnitEntitlement } from "./entitlements";

const unit: UnitEntitlement[] = [
  { module: "core", state: "active" },
  { module: "finance", state: "active", parts: ["fees"] },
  { module: "attendance", state: "read_only" },
];

describe("moduleState", () => {
  it.each([
    ["the platform, which has no key", { module: null }, "active"],
    ["an active module", { module: "core" as const }, "active"],
    ["a lapsed module", { module: "attendance" as const }, "read_only"],
    ["a module the unit has no row for", { module: "library" as const }, "not_active"],
    ["a part the unit bought", { module: "finance" as const, part: "fees" }, "active"],
    ["a part the unit did not buy", { module: "finance" as const, part: "savings" }, "not_active"],
    [
      "a part of a module that lists no parts",
      { module: "attendance" as const, part: "kiosk" },
      "read_only",
    ],
  ])("reads %s", (_, ref, state) => {
    expect(moduleState(unit, ref)).toBe(state);
  });

  it("keeps a lapsed module visible and hides one that is not active", () => {
    expect(isEntitled(unit, { module: "attendance" })).toBe(true);
    expect(isEntitled([{ module: "finance", state: "not_active" }], { module: "finance" })).toBe(
      false,
    );
  });
});

describe("keepEntitled", () => {
  const blocks = [
    { id: "attendance-today", module: "attendance" as const },
    { id: "savings-balance", module: "finance" as const, part: "savings" },
    { id: "fees-receivables", module: "finance" as const, part: "fees" },
    { id: "pending-tasks", module: null },
  ];

  it("AC-006: drops every finance block and cross-module link when finance is not active", () => {
    const withoutFinance: UnitEntitlement[] = [
      { module: "core", state: "active" },
      { module: "attendance", state: "active" },
      { module: "finance", state: "not_active" },
    ];
    expect(keepEntitled(blocks, withoutFinance).map((b) => b.id)).toEqual([
      "attendance-today",
      "pending-tasks",
    ]);
  });

  it("keeps the order and drops only the parts the unit did not buy", () => {
    expect(keepEntitled(blocks, unit).map((b) => b.id)).toEqual([
      "attendance-today",
      "fees-receivables",
      "pending-tasks",
    ]);
  });
});
