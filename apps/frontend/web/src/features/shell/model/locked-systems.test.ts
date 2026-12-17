import { describe, expect, it } from "vitest";

import { systems } from "./catalogue";
import { lockedSystems } from "./locked-systems";

const finance = [{ module: "finance", state: "active" as const }];
const reasonOf = (locked: ReturnType<typeof lockedSystems>, key: string) =>
  locked.find((l) => l.key === key)?.reason;

describe("lockedSystems", () => {
  it.each([
    ["a system the unit bought nothing of", [], [], "savings", "unbought"],
    ["a bought system the person's roles open nothing in", finance, [], "savings", "role"],
    ["no system that opens", finance, [{ key: "savings" as const }], "savings", undefined],
    ["never the Layanan system", [], [], "account", undefined],
  ])("locks %s", (_, entitlements, open, key, want) => {
    expect(reasonOf(lockedSystems(entitlements, open, true), key)).toBe(want);
  });

  it.each([
    [true, "unbought"],
    [false, undefined],
  ])("shows Yayasan locked only at the foundation tier (%s)", (tier, want) => {
    expect(reasonOf(lockedSystems([], [], tier), "foundation")).toBe(want);
  });

  it("keeps every other system with modules of its own in the rail, in catalogue order", () => {
    const locked = lockedSystems([], [{ key: "savings" }], true);
    // Kesehatan holds only pages placed there from Persuratan, so it sells nothing of its own.
    const left = new Set(["savings", "account", "health"]);
    expect(locked.map((l) => l.key)).toEqual(systems.map((s) => s.key).filter((k) => !left.has(k)));
  });

  it("names the modules the unit bought, or every module when it bought none", () => {
    const bought = lockedSystems(finance, [], true).find((l) => l.key === "finance");
    const none = lockedSystems([], [], true).find((l) => l.key === "finance");
    expect(bought?.modules.length).toBeLessThan(none?.modules.length ?? 0);
    expect(bought?.modules.length).toBeGreaterThan(0);
  });

  it("never locks a system it has no module to name for, so no card opens empty", () => {
    for (const tier of [true, false])
      for (const entitlements of [[], finance])
        for (const lock of lockedSystems(entitlements, [], tier))
          expect(lock.modules.length).toBeGreaterThan(0);
  });
});
