import { describe, expect, it } from "vitest";

import { nextIntent, type SwitchContext, type SwitchIntent } from "./workspace-switch";

const route = "/finance/savings";
const tk = { id: "unit-tk", name: "TK Contoh" };
const sd = { id: "unit-sd", name: "SD Contoh" };
const smp = { id: "unit-smp", name: "SMP Contoh" };
const units = [tk, sd, smp];
const check: SwitchIntent = { route, unit: smp.id, phase: "check" };
const home: SwitchIntent = { ...check, phase: "home" };

const open: NonNullable<SwitchContext["data"]> = {
  entitlements: [{ module: "finance", state: "active" }],
  flags: [],
  access: {
    roles: ["treasurer"],
    readOnly: false,
    permissions: [{ key: "finance.deposit.create", relation: "all" }],
  },
};

const ready: SwitchContext = { data: open, isSuccess: true, fetchStatus: "idle" };
const destination = { unit: smp.id, units, context: ready };

describe("workspace switch intent", () => {
  it("requires an explicit intent and a listed destination in either phase", () => {
    expect(nextIntent(null, route, true, destination)).toBeNull();
    expect(nextIntent(check, route, true, { ...destination, units: undefined })).toBeNull();
    expect(nextIntent(home, route, true, { ...destination, units: [tk, sd] })).toBeNull();
  });

  it("cancels a check as soon as the origin route changes, even while the unit is pending", () => {
    expect(nextIntent(check, "/tasks", false, destination)).toBeNull();
  });

  it("keeps the intent for the newest unit while a previous unit is still in the URL", () => {
    expect(nextIntent(check, route, false, { ...destination, unit: sd.id })).toBe(check);
  });

  it.each([
    ["fetching, even with cached access", { ...ready, fetchStatus: "fetching" }],
    ["paused, even with cached access", { ...ready, fetchStatus: "paused" }],
    ["not successful", { ...ready, isSuccess: false }],
    ["without a navigation context", { ...ready, data: undefined }],
  ] as const)("waits while destination context is %s", (_, context) => {
    expect(nextIntent(check, route, true, { ...destination, context })).toBe(check);
  });

  it("clears a successful check when the destination can keep the route", () => {
    expect(nextIntent(check, route, true, destination)).toBeNull();
  });

  it("starts fallback only after the destination context settles and denies the route", () => {
    const context: SwitchContext = { ...ready, data: { ...open, entitlements: [] } };
    expect(nextIntent(check, route, false, { ...destination, context })).toBe(check);
    expect(nextIntent(check, route, true, { ...destination, context })).toEqual(home);
  });

  it("holds an initiated fallback through the redirect and the destination Beranda", () => {
    expect(nextIntent(home, route, false, { ...destination, unit: sd.id })).toBe(home);
    expect(nextIntent(home, "/", true, destination)).toBe(home);
  });

  it("cancels a fallback if the person lands elsewhere or at another unit's Beranda", () => {
    expect(nextIntent(home, "/tasks", true, destination)).toBeNull();
    expect(nextIntent(home, "/", false, { ...destination, unit: sd.id })).toBeNull();
  });
});
