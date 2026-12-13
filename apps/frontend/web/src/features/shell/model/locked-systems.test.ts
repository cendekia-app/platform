import { describe, expect, it } from "vitest";

import { systems } from "./catalogue";
import { lockedSystems } from "./locked-systems";

const reasonOf = (locked: ReturnType<typeof lockedSystems>, key: string) =>
  locked.find((l) => l.key === key)?.reason;

describe("lockedSystems", () => {
  it.each([
    ["a system the unit bought nothing of", [], [], [], "savings", "unbought"],
    [
      "a bought system the person's roles open nothing in",
      [{ module: "finance", state: "active" as const }],
      [],
      [],
      "savings",
      "role",
    ],
    [
      "a system the person may open whose pages are not built yet",
      [{ module: "finance", state: "active" as const }],
      [{ key: "savings" as const }],
      [],
      "savings",
      "soon",
    ],
    [
      "a system that opens",
      [{ module: "finance", state: "active" as const }],
      [{ key: "savings" as const }],
      [{ key: "savings" as const }],
      "savings",
      undefined,
    ],
  ])("locks %s", (_, entitlements, listed, open, key, want) => {
    expect(reasonOf(lockedSystems(entitlements, listed, open), key)).toBe(want);
  });

  it("keeps every other system in the rail, in catalogue order, with its module names", () => {
    const locked = lockedSystems([], [], [{ key: "savings" }]);
    expect(locked.map((l) => l.key)).toEqual(
      systems.map((s) => s.key).filter((k) => k !== "savings"),
    );
    expect(locked.find((l) => l.key === "savings")).toBeUndefined();
    expect(locked.find((l) => l.key === "finance")?.modules.length).toBeGreaterThan(0);
  });
});
