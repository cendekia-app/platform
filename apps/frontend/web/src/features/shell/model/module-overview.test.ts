import { describe, expect, it } from "vitest";

import { moduleOverview } from "./module-overview";

const standingOf = (rows: ReturnType<typeof moduleOverview>, key: string) =>
  rows.find((r) => r.key === key)?.standing;

describe("moduleOverview", () => {
  it.each([
    [
      "a system the unit bought",
      [{ module: "finance", state: "active" as const }],
      null,
      "savings",
      "active",
    ],
    ["a system the unit did not buy", [], null, "savings", "off"],
    ["the foundation's trial system", [], "learning" as const, "learning", "trial"],
    [
      "a read-only module, which the unit still sees",
      [{ module: "library", state: "read_only" as const }],
      null,
      "library",
      "active",
    ],
  ])("%s", (_, entitlements, trial, key, standing) => {
    expect(standingOf(moduleOverview(entitlements, trial), key)).toBe(standing);
  });

  it("lists every rail system once", () => {
    const keys = moduleOverview([], null).map((r) => r.key);
    expect(new Set(keys).size).toBe(keys.length);
  });
});
